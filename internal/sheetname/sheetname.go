// Package sheetname собирает имя листа из адреса страницы.
package sheetname

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxLen = 99
	// cutLen — сколько знаков остаётся от длинного имени перед хвостом из хеша.
	cutLen = 90
	// hashLen — длина хвоста, по которому различаются длинные адреса.
	hashLen = 8
)

// forbidden — знаки, которые нельзя использовать в имени листа.
const forbidden = `:\/?*[]`

// FromURL возвращает имя листа: хост, путь без `/` на конце и строка запроса.
// Запрещённые и управляющие знаки заменяются на `-`.
func FromURL(u *url.URL) string {
	path := u.Path
	if !utf8.ValidString(path) {
		path = u.EscapedPath() // не UTF-8: байты остаются в виде %XX, иначе имена совпадут
	}
	full := strings.ToLower(u.Host) + strings.TrimRight(path, "/")
	if u.RawQuery != "" {
		query, err := url.QueryUnescape(u.RawQuery)
		if err != nil || !utf8.ValidString(query) {
			query = u.RawQuery
		}
		full += "?" + query
	}

	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(forbidden, r) || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, full)
	if utf8.RuneCountInString(name) <= maxLen {
		return name
	}
	sum := sha256.Sum256([]byte(full))
	return string([]rune(name)[:cutLen]) + "-" + hex.EncodeToString(sum[:])[:hashLen]
}
