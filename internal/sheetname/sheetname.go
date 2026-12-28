// Package sheetname проверяет имя листа, которое прислал пользователь.
package sheetname

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	minLen = 1
	maxLen = 99
)

// forbidden — знаки, которые спецификация запрещает в имени листа.
const forbidden = `:\/?*[]`

// Validate принимает имя как есть: символы не выкидываются, префикс не добавляется.
func Validate(name string) error {
	n := utf8.RuneCountInString(name)
	if n < minLen || n > maxLen {
		return fmt.Errorf("имя листа должно быть от %d до %d знаков, сейчас %d", minLen, maxLen, n)
	}
	if strings.ContainsAny(name, forbidden) {
		return fmt.Errorf("имя листа содержит запрещённый знак")
	}
	return nil
}
