package sheetname

import (
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestK5NameFromURL(t *testing.T) {
	cases := map[string]string{
		"http://www.sportage-club.com/":                             "www.sportage-club.com",
		"http://www.sportage-club.com":                              "www.sportage-club.com",
		"http://WWW.Sportage-Club.com/#top":                         "www.sportage-club.com",
		"https://www.artroveron.ru/vse-poleznaya-informaciya":       "www.artroveron.ru-vse-poleznaya-informaciya",
		"https://example.test/a/b/":                                 "example.test-a-b",
		"https://example.test:8080/a?id=1&x=2":                      "example.test-8080-a-id=1&x=2",
		"https://example.test/%D1%81%D1%82%D0%B0%D1%82%D1%8C%D1%8F": "example.test-статья",
	}
	cases["https://example.test/%EA%E8%FF?q=%F1"] = "example.test-%EA%E8%FF-q=%F1"
	for raw, want := range cases {
		if got := FromURL(mustParse(t, raw)); got != want {
			t.Errorf("%s: имя %q, ожидалось %q", raw, got, want)
		}
	}
}

func TestK5ForbiddenRunesReplaced(t *testing.T) {
	marks := []string{":", `\`, "/", "?", "*", "[", "]"}
	replaced := 0
	for _, mark := range marks {
		raw := "https://example.test/a" + url.PathEscape(mark) + "b"
		if got := FromURL(mustParse(t, raw)); got != "example.test-a-b" {
			t.Errorf("знак %q: имя %q", mark, got)
			continue
		}
		replaced++
	}
	if replaced != 7 {
		t.Fatalf("ожидалось 7 замен, получено %d", replaced)
	}
}

func TestK5LongNames(t *testing.T) {
	base := "https://example.test/"
	exact := FromURL(mustParse(t, base+strings.Repeat("n", 99-len("example.test-"))))
	if utf8.RuneCountInString(exact) != 99 || !strings.HasSuffix(exact, "nnn") {
		t.Fatalf("имя из 99 знаков не должно сокращаться: %q", exact)
	}

	long := base + strings.Repeat("ж", 200)
	first := FromURL(mustParse(t, long+"1"))
	second := FromURL(mustParse(t, long+"2"))
	for _, name := range []string{first, second} {
		if n := utf8.RuneCountInString(name); n != 99 {
			t.Errorf("длина сокращённого имени %d, ожидалось 99", n)
		}
	}
	if first == second {
		t.Fatalf("разные длинные адреса получили одно имя %q", first)
	}
}

func mustParse(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
