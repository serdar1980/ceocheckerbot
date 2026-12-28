package browser

import (
	"strings"
	"testing"
)

func TestRequestSelectorsIncludeEditAccess(t *testing.T) {
	joined := strings.Join(RequestButtonSelectors(), "\n")
	for _, needle := range []string{
		"Request edit access",
		"Запросить права на редактирование",
		"Request access",
		"Запросить доступ",
	} {
		if !strings.Contains(joined, needle) {
			t.Errorf("в селекторах нет %q", needle)
		}
	}
	if strings.Contains("Request edit access", "Request access") {
		t.Fatal("проверка сломана: Request edit access не должна считаться совпадением с Request access")
	}
}

func TestSendPromptVisible(t *testing.T) {
	if !sendPromptVisible("Please Send request to the owner") {
		t.Fatal("диалог с Send request должен считаться открытым")
	}
	if !sendPromptVisible("Нажмите Отправить запрос") {
		t.Fatal("диалог с Отправить запрос должен считаться открытым")
	}
	if sendPromptVisible("You need access") {
		t.Fatal("страница без кнопки отправки не должна требовать второй клик")
	}
}
