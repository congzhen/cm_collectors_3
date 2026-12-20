package main

import (
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// 只读取用户在本次对话框中选中的文件，不接受网页传入的路径。
func (a *App) OpenImageDialog() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "选择图片",
		Filters: []runtime.FileFilter{{DisplayName: "图片", Pattern: "*.jpg;*.jpeg;*.png;*.webp;*.gif;*.bmp;*.ico;*.avif"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return imageDataURL(file)
}

func imageDataURL(reader io.Reader) (string, error) {
	// 限制跨 WebView 传递的 Base64 消息大小。
	const maxBytes = 32 << 20
	data, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBytes {
		return "", errors.New("图片超过 32 MB，请缩小后再选择或直接拖入")
	}
	kind := http.DetectContentType(data)
	switch kind {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "image/bmp", "image/x-icon":
	default:
		if len(data) < 12 || string(data[4:12]) != "ftypavif" {
			return "", errors.New("无法识别图片格式")
		}
		kind = "image/avif"
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
