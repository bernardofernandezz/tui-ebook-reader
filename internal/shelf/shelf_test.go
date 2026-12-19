package shelf

import (
	"archive/zip"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeComic(t *testing.T, path string, pages int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for i := range pages {
		w, _ := zw.Create(string(rune('a'+i)) + ".png")
		img := image.NewRGBA(image.Rect(0, 0, 600, 900))
		img.Set(0, 0, color.White)
		png.Encode(w, img)
	}
	zw.Close()
	f.Close()
}

func TestLoadCachesAndInvalidates(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "Minha HQ.cbz")
	writeComic(t, path, 3)

	item, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !item.Comic || item.Title != "Minha HQ" || item.Pages != 3 {
		t.Fatalf("item = %+v", item)
	}
	if b := item.Cover.Bounds(); b.Dx() != thumbWidth || b.Dy() != 360 {
		t.Fatalf("miniatura com %v, quer %d×360", b, thumbWidth)
	}

	// com o arquivo corrompido mas tamanho e data iguais, o cache responde
	info, _ := os.Stat(path)
	junk := make([]byte, info.Size())
	os.WriteFile(path, junk, 0o644)
	os.Chtimes(path, info.ModTime(), info.ModTime())
	if cachedItem, err := Load(path); err != nil || cachedItem.Pages != 3 || cachedItem.Cover == nil {
		t.Fatalf("deveria vir do cache: %+v, %v", cachedItem, err)
	}

	// arquivo alterado invalida o cache
	writeComic(t, path, 5)
	os.Chtimes(path, time.Now().Add(time.Hour), time.Now().Add(time.Hour))
	if fresh, err := Load(path); err != nil || fresh.Pages != 5 {
		t.Fatalf("cache deveria ter sido invalidado: %+v, %v", fresh, err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nada.cbz")); err == nil {
		t.Fatal("arquivo inexistente deveria dar erro")
	}
}

func TestFallbackTitle(t *testing.T) {
	if got := FallbackTitle("/x/The Spirit 001.cbz"); got != "The Spirit 001" {
		t.Fatalf("FallbackTitle = %q", got)
	}
}
