package main

import (
	"cm_collectors_video_caller/tool"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const sample = "\ufeffWEBVTT\r\n\r\n00:00:00.000 --> 00:00:01.000\r\n测试字幕\r\n"

func testCache(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "测试 空格")
	t.Setenv("LocalAppData", root)
	t.Setenv("XDG_CACHE_HOME", root)
	dir, err := subtitleDir()
	if err != nil || !strings.HasPrefix(dir, root) {
		t.Fatal(dir, err)
	}
	return dir
}

func TestProtocol(t *testing.T) {
	for _, mode := range []string{"mp4", "m3u8"} {
		for _, scheme := range []string{"http://", "https://", "http//", "https//"} {
			raw := "cmcollectorsvideoplay://" + scheme + "example.test:8443/api/video/" + mode + "/ep_1/%23%25%3F." + mode + "?playCloud=true&mediaKey=a%2Bb&extra=private"
			u, err := parseVideo(raw)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimRight(scheme, ":/") + "://example.test:8443/api/video/subtitle/ep_1?auto=true&mediaKey=a%2Bb"
			if subtitleURL(u) != want || !strings.Contains(u.String(), "%23%25%3F") {
				t.Fatal(u, subtitleURL(u))
			}
		}
	}
	for _, raw := range []string{"", "cmcollectorsvideoplay://", "cmcollectorsvideoplay://file:///test", "cmcollectorsvideoplay://http://a@b/test", "http://example.test"} {
		if _, err := parseVideo(raw); err == nil {
			t.Fatal(raw)
		}
	}
	for _, path := range []string{"/api/video/m3u8/stream/ep/0/1/a.ts", "/other/mp4/id/v.mp4", "/api/video/mp4/../a", "/api/video/mp4/a%2Fb/v.mp4", "/api/video/mp4/id/v.mp4?tvKey=x&"} {
		u, err := parseVideo("cmcollectorsvideoplay://https://example.test" + path + "?playCloud=true")
		if err != nil || subtitleURL(u) != "" {
			t.Fatal(path, err)
		}
	}
}

func TestLegacyWindowsRegistration(t *testing.T) {
	const raw = "cmcollectorsvideoplay://https://example.test/api/video/mp4/ep/v.mp4?playCloud=true&mediaKey=abc"
	u, err := parseVideo("\"" + raw + "\"")
	if err != nil || u.String() != strings.TrimPrefix(raw, "cmcollectorsvideoplay://") ||
		subtitleURL(u) != "https://example.test/api/video/subtitle/ep?auto=true&mediaKey=abc" {
		t.Fatal(u, err)
	}
	for _, malformed := range []string{"\"" + raw, raw + "\"", "\"" + raw + "\" \"other\""} {
		if _, err := parseVideo(malformed); err == nil {
			t.Fatal("accepted invalid quotes")
		}
	}
}

func TestCallerAdapters(t *testing.T) {
	dir := testCache(t)
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.RequestURI() != "/api/video/subtitle/ep?auto=true" {
			t.Errorf("wrong request %s", r.URL)
		}
		fmt.Fprint(w, sample)
	}))
	defer srv.Close()
	u, _ := parseVideo("cmcollectorsvideoplay://" + srv.URL + "/api/video/mp4/ep/v.mp4?playCloud=true")
	var last string
	for _, player := range []string{"PotPlayerMini64.exe", "PotPlayerMini.exe", "mpv.exe", "mpv", "vlc", "VLC.exe"} {
		calls := 0
		err := play(u, player, tool.SubtitleConfig{}, func(path string, args ...string) error {
			calls++
			if path != player || len(args) != 2 {
				t.Fatal(path, args)
			}
			sub := strings.TrimPrefix(args[0], "--sub-file=")
			if strings.HasPrefix(player, "Pot") {
				sub = strings.TrimPrefix(args[1], "/sub=")
				if args[0] != u.String() {
					t.Fatal(args)
				}
			} else if args[1] != u.String() {
				t.Fatal(args)
			}
			data, err := os.ReadFile(sub)
			if err != nil || string(data) != sample || filepath.Dir(sub) != dir || sub == last {
				t.Fatal(sub, err)
			}
			last = sub
			return nil
		})
		if err != nil || calls != 1 {
			t.Fatal(err, calls)
		}
	}
	off := false
	for _, player := range []string{"not-mpv.exe", "mpv"} {
		cfg := tool.SubtitleConfig{}
		if player == "mpv" {
			cfg.Enabled = &off
		}
		err := play(u, player, cfg, func(_ string, args ...string) error {
			if !reflect.DeepEqual(args, []string{u.String()}) {
				t.Fatal(args)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if requests.Load() != 6 {
		t.Fatal(requests.Load())
	}
}

func TestSubtitleFailures(t *testing.T) {
	dir := testCache(t)
	for _, code := range []int{200, 302, 401, 403, 404, 413, 422, 500, 503} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if code == 302 {
					w.Header().Set("Location", "/untrusted")
				}
				w.WriteHeader(code)
				fmt.Fprint(w, "<html>error</html>")
			}))
			defer srv.Close()
			u, _ := parseVideo("cmcollectorsvideoplay://" + srv.URL + "/api/video/m3u8/ep/v.m3u8?playCloud=true&mediaKey=private")
			calls := 0
			err := play(u, "mpv", tool.SubtitleConfig{}, func(_ string, args ...string) error {
				calls++
				if !reflect.DeepEqual(args, []string{u.String()}) {
					t.Fatal(args)
				}
				return nil
			})
			if err != nil || calls != 1 || requests.Load() != 1 {
				t.Fatal(err, calls, requests.Load())
			}
		})
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal(files)
	}
}

func TestBudgetAndCleanup(t *testing.T) {
	dir := testCache(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			<-r.Context().Done()
			return
		}
		if r.URL.Path == "/large" {
			w.Header().Set("Content-Length", fmt.Sprint(maxSubtitleBytes+1))
			return
		}
		fmt.Fprint(w, sample)
	}))
	defer srv.Close()
	start := time.Now()
	if prepareSubtitle(srv.URL+"/slow", 60*time.Millisecond) != "" || time.Since(start) > time.Second {
		t.Fatal("timeout not respected")
	}
	if _, err := downloadSubtitle(context.Background(), srv.URL+"/large", dir); err == nil {
		t.Fatal("accepted oversized response")
	}
	u, _ := parseVideo("cmcollectorsvideoplay://" + srv.URL + "/api/video/mp4/ep/v.mp4?playCloud=true")
	err := play(u, "mpv", tool.SubtitleConfig{}, func(_ string, args ...string) error { return errors.New("unavailable") })
	files, _ := os.ReadDir(dir)
	if err == nil || len(files) > 0 {
		t.Fatal("failed launch retained temp file")
	}
	for _, name := range []string{"cm-sub-123.vtt", "other.vtt", "cm-sub-123.srt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cleanSubtitles(dir, time.Now().Add(25*time.Hour))
	files, _ = os.ReadDir(dir)
	if len(files) != 2 || files[0].Name() != "cm-sub-123.srt" || files[1].Name() != "other.vtt" {
		t.Fatal(files)
	}
}

func TestCueValidation(t *testing.T) {
	const timing = "00:01.000 --> 00:02.000"
	for _, block := range []string{
		"NOTE sample\n" + timing + "\ncomment",
		timing + "\n   \n",
		"00:05.000 --> 00:02.000\n倒序",
		"00:01.000 --> 00:01.000\n零时长",
	} {
		if validVTT([]byte("WEBVTT\n\n" + block)) {
			t.Errorf("accepted %q", block)
		}
	}
	for _, block := range []string{
		"NOTE sample\n\n1\n" + timing + " align:start\n字幕",
		"00:59.000 --> 01:00:00.000\n字幕",
		"00:03.000 --> 00:02.000\n坏\n\n" + timing + "\n好",
	} {
		if !validVTT([]byte("WEBVTT\n\n" + block)) {
			t.Errorf("rejected %q", block)
		}
	}
}
