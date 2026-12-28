package browser

import "strings"

// RequestButtonSelectors — кнопки запроса доступа и запроса права на редактирование.
// «Request edit access» не содержит подстроку «Request access», поэтому оба текста нужны явно.
func RequestButtonSelectors() []string {
	return []string{
		`//button[contains(., "Request edit access")]`,
		`//button[contains(., "Запросить права на редактирование")]`,
		`//div[@role="button" and contains(., "Request edit access")]`,
		`//div[@role="button" and contains(., "Запросить права на редактирование")]`,
		`//button[contains(., "Request access")]`,
		`//button[contains(., "Запросить доступ")]`,
		`//div[@role="button" and contains(., "Request access")]`,
		`//div[@role="button" and contains(., "Запросить доступ")]`,
		`//*[@id="request-access-button"]`,
	}
}

// SendButtonSelectors — кнопки отправки уже открытого диалога запроса.
func SendButtonSelectors() []string {
	return []string{
		`//button[contains(., "Send request")]`,
		`//button[contains(., "Отправить запрос")]`,
		`//div[@role="button" and contains(., "Send request")]`,
		`//div[@role="button" and contains(., "Отправить запрос")]`,
		`//button[contains(., "Send")]`,
		`//div[@role="button" and contains(., "Отправить")]`,
	}
}

func sendPromptVisible(pageText string) bool {
	return strings.Contains(pageText, "Send request") || strings.Contains(pageText, "Отправить запрос")
}
