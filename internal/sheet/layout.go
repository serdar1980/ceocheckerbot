// Package sheet собирает строки листа и записывает их в книгу.
package sheet

import "github.com/serdar1980/ceocheckerbot/internal/page"

// Rows строит раскладку одного листа: запись страницы сверху, ниже картинки.
func Rows(snap *page.Snapshot) [][]string {
	rows := [][]string{
		{"url", "title", "description"},
		{snap.URL, snap.Title, snap.Description},
		{},
		{"role", "src", "alt", "title"},
	}
	for _, img := range snap.Images {
		rows = append(rows, []string{img.Role, img.Src, img.Alt, img.Title})
	}
	return rows
}
