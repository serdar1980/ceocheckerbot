package page

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCollectionImages(t *testing.T) {
	base, err := url.Parse("https://www.example.test/vse-poleznaya-informaciya")
	if err != nil {
		t.Fatal(err)
	}
	htmlSrc := readFixture(t, "collection.html")
	snap, err := Parse(base, htmlSrc)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Title != "Как сохранить здоровье суставов" {
		t.Fatalf("title: %q", snap.Title)
	}
	if snap.Description != "Читайте статьи о здоровье суставов." {
		t.Fatalf("description: %q", snap.Description)
	}
	if snap.URL != "https://www.example.test/vse-poleznaya-informaciya" {
		t.Fatalf("url: %q", snap.URL)
	}
	if len(snap.Images) != 2 {
		t.Fatalf("ожидалось 2 картинки, получено %d: %+v", len(snap.Images), snap.Images)
	}
	if snap.Images[0].Role != "image" || snap.Images[1].Role != "image" {
		t.Fatalf("role записанных картинок должен быть image: %+v", snap.Images)
	}
	if snap.Images[0].Src != "https://www.example.test/thumb/a.jpg" {
		t.Fatalf("абсолютный src: %q", snap.Images[0].Src)
	}
	if snap.Images[0].Alt != "Здоровые суставы" || snap.Images[0].Title != "Подвижность" {
		t.Fatalf("поля первой картинки: %+v", snap.Images[0])
	}
	if snap.Images[1].Alt != "" || snap.Images[1].Title != "" {
		t.Fatalf("пустые alt и title должны сохраниться пустыми: %+v", snap.Images[1])
	}
}

func TestK7ConflictingDuplicateSrc(t *testing.T) {
	base, err := url.Parse("https://www.example.test/page")
	if err != nil {
		t.Fatal(err)
	}
	htmlSrc := readFixture(t, "conflict.html")
	_, err = Parse(base, htmlSrc)
	if err == nil {
		t.Fatal("повтор src с разными alt или title должен дать отказ")
	}
	if _, ok := err.(*ConflictError); !ok {
		t.Fatalf("ожидался ConflictError, получено %T: %v", err, err)
	}
}

func TestSameSrcSameAltKeptOnce(t *testing.T) {
	base, err := url.Parse("https://www.example.test/page")
	if err != nil {
		t.Fatal(err)
	}
	htmlSrc := `
<html><head><title>T</title></head><body>
<div class="collection__item"><img src="/same.jpg" alt="a" title="t"></div>
<div class="collection__item"><img src="https://www.example.test/same.jpg" alt="a" title="t"></div>
</body></html>`
	snap, err := Parse(base, htmlSrc)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Images) != 1 {
		t.Fatalf("один абсолютный src — одна строка, получено %d", len(snap.Images))
	}
}

func TestSkipOutsideCollection(t *testing.T) {
	base, _ := url.Parse("https://www.example.test/page")
	htmlSrc := `<html><body><img src="/outside.jpg" alt="x" title="y"></body></html>`
	snap, err := Parse(base, htmlSrc)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Images) != 0 {
		t.Fatalf("картинка вне collection__item не должна попасть в лист: %+v", snap.Images)
	}
}

func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFixtureHasSkipMarkers(t *testing.T) {
	htmlSrc := readFixture(t, "collection.html")
	for _, needle := range []string{"logo", "mc.yandex.ru", ".svg", "collection__item"} {
		if !strings.Contains(htmlSrc, needle) {
			t.Fatalf("фикстура должна содержать %q", needle)
		}
	}
}
