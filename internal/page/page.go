// Package page снимает SEO-поля и картинки со HTML страницы.
package page

import (
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

const imageRole = "image"

// Image — одна картинка страницы после отбора.
type Image struct {
	Role  string
	Src   string
	Alt   string
	Title string
}

// Snapshot — поля страницы для записи на лист.
type Snapshot struct {
	URL         string
	Title       string
	Description string
	Images      []Image
}

// ConflictError — повтор абсолютного src с разными alt или title.
type ConflictError struct {
	Src string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("повторы адреса картинки %s расходятся в alt или title", e.Src)
}

// Parse разбирает HTML. base — адрес страницы, от него считаются относительные src.
func Parse(base *url.URL, htmlSrc string) (*Snapshot, error) {
	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		return nil, fmt.Errorf("разбор HTML: %w", err)
	}

	snap := &Snapshot{URL: strings.TrimSpace(base.String())}
	var images []rawImage
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "title" && snap.Title == "" {
				snap.Title = strings.TrimSpace(textContent(n))
			}
			if n.Data == "meta" && attr(n, "name") == "description" && snap.Description == "" {
				snap.Description = strings.TrimSpace(attr(n, "content"))
			}
			if n.Data == "img" {
				images = append(images, rawImage{
					src:   attr(n, "src"),
					alt:   attr(n, "alt"),
					title: attr(n, "title"),
				})
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	seen := make(map[string]Image)
	order := make([]string, 0)
	for _, raw := range images {
		if skipSrc(raw.src) {
			continue
		}
		abs, err := absoluteURL(base, raw.src)
		if err != nil {
			return nil, err
		}
		if skipSrc(abs) {
			continue
		}
		img := Image{
			Role:  imageRole,
			Src:   abs,
			Alt:   strings.TrimSpace(raw.alt),
			Title: strings.TrimSpace(raw.title),
		}
		prev, ok := seen[abs]
		if !ok {
			seen[abs] = img
			order = append(order, abs)
			continue
		}
		if prev.Alt != img.Alt || prev.Title != img.Title {
			return nil, &ConflictError{Src: abs}
		}
	}

	snap.Images = make([]Image, 0, len(order))
	for _, src := range order {
		snap.Images = append(snap.Images, seen[src])
	}
	return snap, nil
}

type rawImage struct {
	src, alt, title string
}

// skipSrc отсеивает то, что не описывается в листе: пустые и встроенные адреса,
// svg, логотипы и счётчик. Регистр адреса не важен.
func skipSrc(src string) bool {
	s := strings.ToLower(strings.TrimSpace(src))
	return s == "" || strings.HasPrefix(s, "data:") || strings.Contains(s, ".svg") ||
		strings.Contains(s, "logo") || strings.Contains(s, "mc.yandex.ru")
}

func absoluteURL(base *url.URL, src string) (string, error) {
	ref, err := url.Parse(strings.TrimSpace(src))
	if err != nil {
		return "", fmt.Errorf("адрес картинки %q: %w", src, err)
	}
	return base.ResolveReference(ref).String(), nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}
