package utils

import (
	"errors"
	"path/filepath"
	"strings"
)

// MediaPath keeps image requests inside the authorized resource directory,
// including after resolving symlinks and Windows drive/UNC paths.
func MediaPath(base, relative string) (string, error) {
	relative = strings.ReplaceAll(relative, "\\", "/")
	if filepath.IsAbs(relative) || strings.Contains(relative, ":") {
		return "", errors.New("图片路径无效")
	}
	root, err := filepath.EvalSymlinks(base)
	if err != nil {
		return "", err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", err
	}
	target, err := filepath.EvalSymlinks(filepath.Join(root, relative))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", errors.New("图片路径超出资源目录")
	}
	return target, nil
}
