package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareIndependentPagePadding(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cache := func(name string, pages []string, shade uint8) {
		t.Helper()
		write(name, []byte(name))
		dir := ComputeSha256(name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		img := image.NewGray(image.Rect(0, 0, 1, 1))
		img.SetGray(0, 0, color.Gray{Y: shade})
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		for _, page := range pages {
			write(filepath.Join(dir, "png_gen-"+page+".png"), buf.Bytes())
		}
	}
	cache("a.pdf", []string{"1", "2"}, 0)
	cache("b.pdf", []string{"01"}, 255)
	Compare("a.pdf", "b.pdf")
	if _, err := os.Stat("generated/image-1.png"); err != nil {
		t.Fatal(err)
	}
	Compare("b.pdf", "a.pdf")
}
