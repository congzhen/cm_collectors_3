package main

import (
	"cm_collectors_video_caller/tool"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var cloudPath = regexp.MustCompile("^/api/video/(mp4|m3u8)/([A-Za-z0-9_-]{1,64})/[^/]+$")

func parseVideo(raw string) (*url.URL, error) {
	// 旧版 Windows 注册脚本可能把一对引号作为参数内容传入。
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	if strings.ContainsRune(raw, '"') {
		return nil, fmt.Errorf("无效的云播地址")
	}
	const prefix = "cmcollectorsvideoplay://"
	if !strings.HasPrefix(raw, prefix) {
		return nil, fmt.Errorf("无效的云播协议")
	}
	raw = strings.TrimPrefix(raw, prefix)
	for _, scheme := range []string{"http", "https"} {
		if strings.HasPrefix(raw, scheme+"//") {
			raw = scheme + ":" + raw[len(scheme):]
		}
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Fragment != "" || strings.ContainsAny(u.Path, "\\\r\n\x00") {
		return nil, fmt.Errorf("无效的云播地址")
	}
	return u, nil
}

func subtitleURL(video *url.URL) string {
	parts := cloudPath.FindStringSubmatch(video.EscapedPath())
	q, err := url.ParseQuery(video.RawQuery)
	if parts == nil || parts[2] == "stream" || err != nil || q.Get("playCloud") != "true" || q.Has("tvKey") || len(q["mediaKey"]) > 1 {
		return ""
	}
	params := url.Values{"auto": {"true"}}
	if q.Has("mediaKey") {
		if q.Get("mediaKey") == "" {
			return ""
		}
		params.Set("mediaKey", q.Get("mediaKey"))
	}
	return (&url.URL{Scheme: video.Scheme, Host: video.Host, Path: "/api/video/subtitle/" + parts[2], RawQuery: params.Encode()}).String()
}

func playerKind(player string) string {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(player)), ".exe")
	switch name {
	case "mpv", "vlc":
		return name
	case "potplayermini", "potplayermini64", "potplayer", "potplayer64":
		return "potplayer"
	}
	return ""
}

func playerArgs(kind, video, sub string) []string {
	if sub != "" {
		switch kind {
		case "potplayer":
			return []string{video, "/sub=" + sub}
		case "mpv", "vlc":
			return []string{"--sub-file=" + sub, video}
		}
	}
	return []string{video}
}

func play(video *url.URL, player string, cfg tool.SubtitleConfig, start func(string, ...string) error) error {
	kind := playerKind(player)
	var file string
	if kind != "" && (cfg.Enabled == nil || *cfg.Enabled) {
		if address := subtitleURL(video); address != "" {
			timeout := cfg.TimeoutMS
			if timeout <= 0 || timeout > 10000 {
				timeout = 1500
			}
			file = prepareSubtitle(address, time.Duration(timeout)*time.Millisecond)
		}
	}
	if err := start(player, playerArgs(kind, video.String(), file)...); err != nil {
		if file != "" {
			os.Remove(file)
		}
		return fmt.Errorf("播放器启动失败")
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		return
	}
	video, err := parseVideo(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	config, _ := tool.ReadConfig(filepath.Join(filepath.Dir(exe), "config.json"))
	player := config.PlayerPath
	if info, statErr := os.Stat(player); statErr != nil || info.IsDir() {
		player, err = tool.GetDefaultMediaPlayer()
		if err != nil {
			fmt.Println("无法获取默认播放器")
			return
		}
	}
	err = play(video, player, config.Subtitle, func(path string, args ...string) error {
		return exec.Command(path, args...).Start()
	})
	if err != nil {
		fmt.Println(err)
	}
}
