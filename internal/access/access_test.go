package access

import (
	"strings"
	"testing"
)

func TestK1GrantMessage(t *testing.T) {
	msg := GrantMessage()
	for _, needle := range []string{"chenballbey890@gmail.com", "Редактор", "адрес страницы"} {
		if !strings.Contains(msg, needle) {
			t.Errorf("в просьбе выдать доступ нет %q: %q", needle, msg)
		}
	}
}
