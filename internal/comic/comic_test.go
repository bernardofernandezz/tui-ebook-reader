package comic

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeZip(t *testing.T, name string, files map[string][]byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), name)
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return file
}

func TestOpenOrdersPagesAndSkipsJunk(t *testing.T) {
	page := pngBytes(t, 2, 3)
	file := writeZip(t, "Minha HQ.cbz", map[string][]byte{
		"hq/p10.png":         page,
		"hq/p2.png":          page,
		"hq/p1.png":          page,
		"hq/notas.txt":       []byte("x"),
		"hq/.p0.png":         page,
		"__MACOSX/hq/p1.png": page,
	})

	c, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if want := []string{"hq/p1.png", "hq/p2.png", "hq/p10.png"}; !slices.Equal(c.Pages, want) {
		t.Fatalf("páginas = %v, quer %v", c.Pages, want)
	}
	if c.Title != "Minha HQ" {
		t.Fatalf("título = %q", c.Title)
	}

	img, err := c.Page(2)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 2 || b.Dy() != 3 {
		t.Fatalf("página com tamanho %v", b)
	}
	if _, err := c.Page(3); err == nil {
		t.Fatal("página inexistente deveria dar erro")
	}
}

func TestOpenDetectsFormatByContent(t *testing.T) {
	file := writeZip(t, "na-verdade-zip.cbr", map[string][]byte{"1.png": pngBytes(t, 1, 1)})
	c, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()

	bogus := filepath.Join(t.TempDir(), "x.cbz")
	os.WriteFile(bogus, []byte("não sou um arquivo compactado"), 0o644)
	if _, err := Open(bogus); err == nil {
		t.Fatal("arquivo inválido deveria dar erro")
	}
}

func TestOpenWithoutPages(t *testing.T) {
	file := writeZip(t, "vazia.cbz", map[string][]byte{"leia.txt": []byte("x")})
	if _, err := Open(file); err == nil {
		t.Fatal("hq sem imagens deveria dar erro")
	}
}

func TestComicInfo(t *testing.T) {
	file := writeZip(t, "arquivo.cbz", map[string][]byte{
		"001.png": pngBytes(t, 1, 1),
		"ComicInfo.xml": []byte(`<?xml version="1.0"?>
<ComicInfo><Series>The Spirit</Series><Number>3</Number><Writer>Will Eisner</Writer></ComicInfo>`),
	})
	c, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if c.Title != "The Spirit #3" || c.Writer != "Will Eisner" {
		t.Fatalf("metadados: %q / %q", c.Title, c.Writer)
	}
}

func TestIsComic(t *testing.T) {
	for name, want := range map[string]bool{"a.cbz": true, "B.CBR": true, "c.epub": false, "d": false} {
		if got := IsComic(name); got != want {
			t.Errorf("IsComic(%q) = %v", name, got)
		}
	}
}
