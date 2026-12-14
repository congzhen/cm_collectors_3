package processors

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

func TestFindLocalizedSubtitleFileCaseInsensitiveExtension(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "Episode01.mkv")
	subtitlePath := filepath.Join(dir, "Episode01.ZH.SRT")

	if err := os.WriteFile(videoPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(subtitlePath, []byte("1\n00:00:00,000 --> 00:00:01,000\n字幕\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	gotPath, gotContentType, err := (VideoSubtitle{}).findLocalizedSubtitleFile(videoPath, "zh", "")
	if err != nil {
		t.Fatalf("findLocalizedSubtitleFile() error = %v", err)
	}
	if gotPath != subtitlePath {
		t.Fatalf("findLocalizedSubtitleFile() path = %q, want %q", gotPath, subtitlePath)
	}
	if gotContentType != "text/plain; charset=utf-8" {
		t.Fatalf("findLocalizedSubtitleFile() content type = %q", gotContentType)
	}
}

func TestFindLocalizedSubtitleFilePreservesLanguagePriority(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "Episode02.mp4")
	defaultSubtitlePath := filepath.Join(dir, "Episode02.srt")
	localizedSubtitlePath := filepath.Join(dir, "Episode02.en.vtt")

	for path, content := range map[string][]byte{
		videoPath:             nil,
		defaultSubtitlePath:   []byte("default"),
		localizedSubtitlePath: []byte("WEBVTT"),
	} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	gotPath, gotContentType, err := (VideoSubtitle{}).findLocalizedSubtitleFile(videoPath, "en", "")
	if err != nil {
		t.Fatalf("findLocalizedSubtitleFile() error = %v", err)
	}
	if gotPath != localizedSubtitlePath {
		t.Fatalf("findLocalizedSubtitleFile() path = %q, want %q", gotPath, localizedSubtitlePath)
	}
	if gotContentType != "text/vtt; charset=utf-8" {
		t.Fatalf("findLocalizedSubtitleFile() content type = %q", gotContentType)
	}
}

func TestCloudSubtitlePriority(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "电影.mp4")
	for _, name := range []string{"电影2.srt", "电影.en.srt", "电影.chs&eng.srt.bak"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := findSubtitleFile(video, cloudSubtitleLanguages, ""); err == nil {
		t.Fatal("matched unrelated subtitle")
	}
	for _, suffix := range []string{"cht&eng.srt", "繁体中文.vtt", "chs&eng.ass", "ZH.srt", "CHS.SSA", "zh-CN.ass", "vtt", "ass", "SRT"} {
		want := filepath.Join(dir, "电影."+suffix)
		if err := os.WriteFile(want, nil, 0600); err != nil {
			t.Fatal(err)
		}
		got, _, err := findSubtitleFile(video, cloudSubtitleLanguages, "")
		if err != nil || got != want {
			t.Fatalf("%s: %s %v", want, got, err)
		}
		if suffix == "zh-CN.ass" {
			if _, _, err := (VideoSubtitle{}).findLocalizedSubtitleFile(video, "", ""); err == nil {
				t.Fatal("implicit web matching changed")
			}
		}
	}
}

func TestCloudSubtitleConversion(t *testing.T) {
	const ass = "[Script Info]\nScriptType: v4.00+\n[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\nDialogue: 0,0:00:01.00,0:00:03.50,Default,,0,0,0,,中文测试\n"
	for ext, body := range map[string]string{
		"SRT": "1\r\n00:00:01,000 --> 00:00:03,500\r\n中文测试\r\n\r\n",
		"ass": ass, "ssa": strings.Replace(ass, "v4.00+", "v4.00", 1),
	} {
		t.Run(ext, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "样片.chs."+ext)
			if err := os.WriteFile(p, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			if err := serveCloudSubtitle(c, p); err != nil {
				t.Fatal(err)
			}
			data := strings.TrimPrefix(w.Body.String(), "\ufeff")
			if !strings.HasPrefix(data, "WEBVTT") || !strings.Contains(data, "00:00:01.000 --> 00:00:03.500") || !strings.Contains(data, "中文测试") {
				t.Fatalf("unexpected output %q", data)
			}
		})
	}
}

func TestCloudLegacyChineseEncoding(t *testing.T) {
	for name, enc := range map[string]encoding.Encoding{
		"GBK":     simplifiedchinese.GBK,
		"UTF16LE": unicode.UTF16(unicode.LittleEndian, unicode.UseBOM),
		"UTF16BE": unicode.UTF16(unicode.BigEndian, unicode.UseBOM),
	} {
		t.Run(name, func(t *testing.T) {
			body, err := enc.NewEncoder().Bytes([]byte("1\r\n00:00:01,000 --> 00:00:03,500\r\n中文测试\r\n\r\n"))
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(t.TempDir(), "样片.chs.srt")
			if err := os.WriteFile(p, body, 0600); err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			if err := serveCloudSubtitle(c, p); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(w.Body.String(), "中文测试") {
				t.Fatalf("bad text %q", w.Body.String())
			}
		})
	}
}

func TestSubtitleCaseCollision(t *testing.T) {
	dir := fstest.MapFS{"Film.zh.srt": {}, "film.ZH.SRT": {}}
	entries, err := dir.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for video, want := range map[string]string{"Film": "Film.zh.srt", "film": "film.ZH.SRT", "FILM": "Film.zh.srt"} {
		if got := indexSubtitleFiles(entries, video)["film.zh.srt"]; got != want {
			t.Errorf("%s got %q, want %q", video, got, want)
		}
	}
}

func TestCloudLegacyVTT(t *testing.T) {
	const body = "WEBVTT\n\n00:00:01.000 --> 00:00:03.500\n中文测试\n"
	data, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "样片.VTT")
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	if err := serveCloudSubtitle(c, p); err != nil {
		t.Fatal(err)
	}
	if w.Body.String() != body || w.Header().Get("Content-Type") != "text/vtt; charset=utf-8" {
		t.Fatal(w.Body.String(), w.Header())
	}
}

func TestCloudInvalidSubtitle(t *testing.T) {
	for name, body := range map[string]string{
		"empty.srt":  "",
		"broken.srt": "not a subtitle",
		"broken.ass": "[Script Info]\nPlayResX: private-content\n",
		"broken.ssa": "[Events]\nDialogue: private-content\n",
	} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(p, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			if err := serveCloudSubtitle(c, p); err != nil {
				t.Fatal(err)
			}
			if w.Code != 422 || w.Body.Len() != 0 || !c.IsAborted() {
				t.Fatalf("status %d, body length %d", w.Code, w.Body.Len())
			}
		})
	}
}
