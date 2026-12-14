package processors

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/asticode/go-astisub"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

type VideoSubtitle struct{}

// GetVideoSubtitle 获取指定语言的字幕文件
func (t VideoSubtitle) GetVideoSubtitle(c *gin.Context, dramaSeriesId string) error {
	// 获取视频文件路径
	videoSrc, err := ResourcesDramaSeries{}.GetSrc(dramaSeriesId)
	if err != nil {
		return err
	}

	// 获取查询参数
	lang := c.Query("lang")     // 如: zh, en, jp 等
	format := c.Query("format") // 如: srt, vtt, ass 等

	// 查找字幕文件
	var subtitleSrc string
	auto := c.Query("auto") == "true" && lang == "" && format == ""
	if auto {
		subtitleSrc, _, err = findSubtitleFile(videoSrc, cloudSubtitleLanguages, "")
	} else {
		subtitleSrc, _, err = t.findLocalizedSubtitleFile(videoSrc, lang, format)
	}
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Subtitle file not found"})
		return nil
	}

	// 检查字幕文件是否存在
	info, err := os.Stat(subtitleSrc)
	if err != nil || (auto && !info.Mode().IsRegular()) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Subtitle file not found"})
		return nil
	}
	if auto {
		if info.Size() > maxCloudSubtitleBytes {
			c.AbortWithStatus(http.StatusRequestEntityTooLarge)
			return nil
		}
		return serveCloudSubtitle(c, subtitleSrc)
	}
	// 如果请求转换为 WebVTT 或文件本身就是 WebVTT
	if strings.EqualFold(filepath.Ext(subtitleSrc), ".vtt") {
		c.Header("Content-Type", "text/vtt; charset=utf-8")
		c.File(subtitleSrc)
		return nil
	} else {
		err = t.convertToVTT(c, subtitleSrc)
		if err != nil {
			return fmt.Errorf("convert subtitle to WebVTT: %w", err)
		}
		return nil
	}
}

const maxCloudSubtitleBytes = 20 << 20

// 云播只读一次源文件，先识别 BOM 和 UTF-8，再尝试兼容 GBK 的 GB18030。
// 普通网页请求继续使用原有字幕读取逻辑。
func serveCloudSubtitle(c *gin.Context, path string) error {
	const limit = maxCloudSubtitleBytes
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		c.AbortWithStatus(http.StatusRequestEntityTooLarge)
		return nil
	}

	var enc encoding.Encoding
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}), bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		enc = unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM)
	case !utf8.Valid(data):
		enc = simplifiedchinese.GB18030
	}
	if enc != nil {
		data, err = io.ReadAll(io.LimitReader(enc.NewDecoder().Reader(bytes.NewReader(data)), limit+1))
		if len(data) > limit {
			c.AbortWithStatus(http.StatusRequestEntityTooLarge)
			return nil
		}
		if err != nil || bytes.Contains(data, []byte("\ufffd")) {
			c.AbortWithStatus(http.StatusUnprocessableEntity)
			return nil
		}
	}
	var sub *astisub.Subtitles
	switch strings.ToLower(filepath.Ext(path)) {
	case ".vtt":
		c.Data(http.StatusOK, "text/vtt; charset=utf-8", data)
		return nil
	case ".srt":
		sub, err = astisub.ReadFromSRT(bytes.NewReader(data))
	case ".ass", ".ssa":
		sub, err = astisub.ReadFromSSA(bytes.NewReader(data))
	default:
		return fmt.Errorf("unsupported cloud subtitle")
	}
	// 解析错误中可能含有原文件内容，损坏的外挂字幕不进入服务器异常日志。
	if err != nil || sub == nil || len(sub.Items) == 0 {
		c.AbortWithStatus(http.StatusUnprocessableEntity)
		return nil
	}
	return writeSubtitleVTT(c, sub)
}

func (t VideoSubtitle) convertToVTT(c *gin.Context, subtitlePath string) error {
	// 自动检测并读取字幕文件
	sub, err := astisub.OpenFile(subtitlePath)
	if err != nil {
		// 如果直接读取失败，尝试处理编码问题
		sub, err = t.openSubtitleWithEncodingFix(subtitlePath)
		if err != nil {
			return fmt.Errorf("failed to open subtitle file: %v", err)
		}
	}

	return writeSubtitleVTT(c, sub)
}

func writeSubtitleVTT(c *gin.Context, sub *astisub.Subtitles) error {
	// 检查是否成功读取到字幕项
	if sub == nil || len(sub.Items) == 0 {
		return fmt.Errorf("no subtitles to write")
	}

	// 设置 Content-Type
	c.Header("Content-Type", "text/vtt; charset=utf-8")
	if sub.Metadata == nil {
		sub.Metadata = &astisub.Metadata{}
	}

	// 写入 WebVTT 格式
	return sub.WriteToWebVTT(c.Writer)
}

// openSubtitleWithEncodingFix 尝试修复编码问题后打开字幕文件
func (t VideoSubtitle) openSubtitleWithEncodingFix(subtitlePath string) (*astisub.Subtitles, error) {
	// 获取文件扩展名
	ext := strings.ToLower(filepath.Ext(subtitlePath))

	// 首先尝试检测文件编码
	file, err := os.Open(subtitlePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// 读取文件前几个字节用于编码检测
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return nil, err
	}

	// 检测编码
	contentType := http.DetectContentType(buffer[:n])
	_, detectedCharset, _ := charset.DetermineEncoding(buffer[:n], contentType)

	// 重新打开文件进行完整读取
	file, err = os.Open(subtitlePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// 如果检测到非UTF-8编码，进行转换
	if detectedCharset != "" && strings.ToLower(detectedCharset) != "utf-8" {
		// 使用 charset 包正确创建解码器
		reader, err := charset.NewReaderLabel(detectedCharset, file)
		if err != nil {
			// 如果转换失败，尝试直接打开
			return astisub.OpenFile(subtitlePath)
		}
		// 根据文件扩展名选择正确的读取方法
		switch ext {
		case ".srt":
			return astisub.ReadFromSRT(reader)
		case ".ass", ".ssa":
			return astisub.ReadFromSSA(reader)
		case ".vtt":
			return astisub.ReadFromWebVTT(reader)
		default:
			// 尝试自动检测
			return astisub.ReadFromSRT(reader)
		}
	}

	// 如果是UTF-8编码，直接打开
	return astisub.OpenFile(subtitlePath)
}

// 云播先匹配同名文件，再按语言优先级查找。所有候选共用一次目录读取。
var cloudSubtitleLanguages = []string{
	"", "zh-cn", "zh-hans", "chs", "简体中文", "简体",
	"zh", "chi", "zho", "中文", "chs&eng", "chs.eng", "zh-en", "中英双语",
	"zh-tw", "zh-hant", "cht", "繁体中文", "繁体", "cht&eng", "cht.eng",
}

func (VideoSubtitle) findLocalizedSubtitleFile(videoSrc, lang, format string) (string, string, error) {
	languages := []string{""}
	if lang != "" {
		languages = []string{lang, ""}
	}
	return findSubtitleFile(videoSrc, languages, format)
}

func findSubtitleFile(videoSrc string, languages []string, format string) (string, string, error) {
	dir := filepath.Dir(videoSrc)
	baseName := strings.TrimSuffix(filepath.Base(videoSrc), filepath.Ext(videoSrc))
	formats := []string{"srt", "ass", "ssa", "vtt"}
	if format != "" {
		formats = []string{format}
	}
	var candidates []string
	for _, lang := range languages {
		stem := baseName
		if lang != "" {
			stem += "." + lang
		}
		for _, ext := range formats {
			candidates = append(candidates, stem+"."+ext)
		}
	}
	// 支持的Content-Type映射
	contentTypes := map[string]string{
		".srt": "text/plain; charset=utf-8",
		".ass": "text/plain; charset=utf-8",
		".ssa": "text/plain; charset=utf-8",
		".vtt": "text/vtt; charset=utf-8",
		".sub": "text/plain; charset=utf-8",
		".idx": "text/plain; charset=utf-8",
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", fmt.Errorf("read subtitle directory: %w", err)
	}

	filesByLowerName := indexSubtitleFiles(entries, baseName)

	for _, candidate := range candidates {
		actualName, exists := filesByLowerName[strings.ToLower(candidate)]
		if exists {
			fullPath := filepath.Join(dir, actualName)
			ext := strings.ToLower(filepath.Ext(fullPath))
			contentType := contentTypes[ext]
			if contentType == "" {
				contentType = "text/plain; charset=utf-8"
			}
			return fullPath, contentType, nil
		}
	}

	return "", "", fmt.Errorf("no subtitle file found")
}

// 部分文件系统允许同目录存在仅大小写不同的字幕。优先匹配视频原名，
// 语言和扩展名仍不区分大小写，没有精确匹配时沿用目录排序。
func indexSubtitleFiles(entries []os.DirEntry, baseName string) map[string]string {
	files := make(map[string]string, len(entries))
	prefix := baseName + "."
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		key := strings.ToLower(name)
		prev, exists := files[key]
		if !exists || (!strings.HasPrefix(prev, prefix) && strings.HasPrefix(name, prefix)) {
			files[key] = name
		}
	}
	return files
}
