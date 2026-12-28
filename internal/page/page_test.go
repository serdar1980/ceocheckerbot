package page

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseImages(t *testing.T) {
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
	if len(snap.Images) != 3 {
		t.Fatalf("ожидалось 3 картинки, получено %d: %+v", len(snap.Images), snap.Images)
	}
	if snap.Images[0].Src != "https://www.example.test/outside.jpg" {
		t.Fatalf("картинка вне collection__item должна попасть в лист: %+v", snap.Images[0])
	}
	snap.Images = snap.Images[1:]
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

func TestK6SportageClubImages(t *testing.T) {
	base, err := url.Parse("http://www.sportage-club.com/")
	if err != nil {
		t.Fatal(err)
	}
	htmlSrc := readFixture(t, "sportage.html")
	if n := strings.Count(htmlSrc, "<img"); n != 13 {
		t.Fatalf("в фикстуре %d img, ожидалось 13", n)
	}
	snap, err := Parse(base, htmlSrc)
	if err != nil {
		t.Fatal(err)
	}
	withoutAlt := 0
	for _, img := range snap.Images {
		if img.Alt == "" {
			withoutAlt++
		}
	}
	if len(snap.Images) != 9 || withoutAlt != 3 {
		t.Fatalf("картинок %d, без alt %d, ожидалось 9 и 3: %+v", len(snap.Images), withoutAlt, snap.Images)
	}
	if snap.Title != "Sportage Club" || !strings.HasPrefix(snap.Description, "Kia Sportage Club.") {
		t.Fatalf("title %q, description %q", snap.Title, snap.Description)
	}
}

func TestBrokenSrcDoesNotStopPage(t *testing.T) {
	base, err := url.Parse("https://logoped.test/")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := Parse(base, `<html><head><meta name="Description" content="d"></head><body>
<img src="/ok.jpg"><img src="/skidka-50%.jpg"><img src="/a%20b.jpg"><img src="http://[bad"></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://logoped.test/ok.jpg", "https://logoped.test/skidka-50%25.jpg", "https://logoped.test/a%20b.jpg", "http://[bad"}
	if len(snap.Images) != len(want) {
		t.Fatalf("картинок %d, ожидалось %d: %+v", len(snap.Images), len(want), snap.Images)
	}
	for i, src := range want {
		if snap.Images[i].Src != src {
			t.Errorf("картинка %d: %q, ожидалось %q", i, snap.Images[i].Src, src)
		}
	}
	if snap.Description != "d" {
		t.Errorf("регистр name у meta не важен, description %q", snap.Description)
	}
}

func TestSkipSrc(t *testing.T) {
	for _, src := range []string{"", "data:image/gif;base64,AAAA", "/a.SVG", "/images/LogoSC.png", "https://mc.yandex.ru/watch/1"} {
		if !skipSrc(src) {
			t.Errorf("%q не должен попасть в лист", src)
		}
	}
	if skipSrc("/images/kias.jpg") {
		t.Error("обычная картинка отсеяна")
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
