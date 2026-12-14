package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
	"unicode/utf8"
)

const maxSubtitleBytes = 20 << 20

const timestamp = "((?:[0-9]{2,}:)?[0-5][0-9]:[0-5][0-9]\\.[0-9]{3})"

var cueTime = regexp.MustCompile("^[ \t]*" + timestamp + "[ \t]+-->[ \t]+" + timestamp + "(?:[ \t]|$)")
var subtitleName = regexp.MustCompile(`^cm-sub-[0-9]+\.vtt$`)

// 时间格式已由 cueTime 检查。去掉可选的小时字段后，分秒和毫秒都是定宽的。
func cueBefore(start, end []byte) bool {
	hours := func(t []byte) []byte {
		if len(t) == len("00:00.000") {
			return nil
		}
		return bytes.TrimLeft(t[:len(t)-len(":00:00.000")], "0")
	}
	a, b := hours(start), hours(end)
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	if cmp := bytes.Compare(a, b); cmp != 0 {
		return cmp < 0
	}
	return bytes.Compare(start[len(start)-9:], end[len(end)-9:]) < 0
}

func validVTT(data []byte) bool {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return false
	}
	if bytes.IndexByte(data, '\r') >= 0 {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		data = bytes.ReplaceAll(data, []byte("\r"), []byte("\n"))
	}
	header, _, _ := bytes.Cut(data, []byte("\n"))
	if string(header) != "WEBVTT" && !bytes.HasPrefix(header, []byte("WEBVTT ")) && !bytes.HasPrefix(header, []byte("WEBVTT\t")) {
		return false
	}
	// 按空行分块，跳过头部、注释和样式。允许坏片段之后仍有可用字幕。
	_, body, _ := bytes.Cut(data, []byte("\n\n"))
	for block := range bytes.SplitSeq(body, []byte("\n\n")) {
		first, rest, _ := bytes.Cut(bytes.TrimLeft(block, "\n"), []byte("\n"))
		if bytes.Equal(first, []byte("NOTE")) || bytes.HasPrefix(first, []byte("NOTE ")) ||
			bytes.HasPrefix(first, []byte("NOTE\t")) || string(first) == "STYLE" || string(first) == "REGION" {
			continue
		}
		if !bytes.Contains(first, []byte("-->")) { // 可选的字幕编号
			first, rest, _ = bytes.Cut(rest, []byte("\n"))
		}
		match := cueTime.FindSubmatch(first)
		if match != nil && cueBefore(match[1], match[2]) && len(bytes.TrimSpace(rest)) > 0 {
			return true
		}
	}
	return false
}

// 使用用户私有目录，避免 Linux 多个系统用户共享同一临时目录。
func subtitleDir() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "cm-collectors", "cloud-subtitles")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("字幕目录不可用")
	}
	return dir, nil
}

func cleanSubtitles(dir string, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	removed := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !subtitleName.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() && now.Sub(info.ModTime()) > 24*time.Hour {
			if os.Remove(filepath.Join(dir, entry.Name())) == nil {
				removed++
			}
			if removed >= 64 {
				return
			}
		}
	}
}

func downloadSubtitle(ctx context.Context, address, dir string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", fmt.Errorf("地址错误")
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxSubtitleBytes {
		return "", fmt.Errorf("字幕过大")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSubtitleBytes+1))
	if err != nil || len(data) > maxSubtitleBytes || !validVTT(data) {
		return "", fmt.Errorf("字幕无效或超限")
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	f, err := os.CreateTemp(dir, "cm-sub-*.vtt")
	if err != nil {
		return "", fmt.Errorf("创建字幕失败")
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil || ctx.Err() != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("写入字幕失败或超时")
	}
	return f.Name(), nil
}

// 限制整个准备过程。即使文件系统阻塞，视频也可独立启动。
func prepareSubtitle(address string, budget time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	ready := make(chan string)
	go func() {
		dir, err := subtitleDir()
		var path string
		if err == nil {
			cleanSubtitles(dir, time.Now())
			path, err = downloadSubtitle(ctx, address, dir)
		}
		if err != nil {
			fmt.Println("跳过外挂字幕")
		}
		select {
		case ready <- path:
		case <-ctx.Done():
			if path != "" {
				os.Remove(path)
			}
		}
	}()
	select {
	case path := <-ready:
		return path
	case <-ctx.Done():
		return ""
	}
}
