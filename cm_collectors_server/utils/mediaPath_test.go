package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMediaPathRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "public")
	os.Mkdir(base, 0700)
	os.WriteFile(filepath.Join(base, "cover.jpg"), []byte("image"), 0600)
	os.WriteFile(filepath.Join(root, "private.jpg"), []byte("secret"), 0600)
	if _, err := MediaPath(base, "cover.jpg"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../private.jpg", "..\\private.jpg", filepath.Join(root, "private.jpg"), "C:/private.jpg"} {
		if _, err := MediaPath(base, name); err == nil {
			t.Fatal("escaped authorized directory", name)
		}
	}
}
