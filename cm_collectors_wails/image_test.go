package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestImageDataURL(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	got, err := imageDataURL(&buf)
	if err != nil || got != want {
		t.Fatalf("图片数据不一致: %q, %v", got, err)
	}
	for _, input := range []string{"", "not an image", "<html>"} {
		if data, err := imageDataURL(strings.NewReader(input)); err == nil || data != "" {
			t.Fatalf("意外接受非图片内容: %q", input)
		}
	}
}
