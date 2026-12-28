// Package access описывает проверку права на редактирование и просьбу его выдать.
package access

import "context"

// OwnerEmail — аккаунт, от имени которого бот пишет в таблицы.
const OwnerEmail = "chenballbey890@gmail.com"

// Checker читает, есть ли право на редактирование. Содержимое таблицы не меняет.
type Checker interface {
	CanEdit(ctx context.Context, spreadsheetID string) (bool, error)
}

// GrantMessage — просьба выдать доступ. Уходит, пока права на редактирование нет.
func GrantMessage() string {
	return "Дайте доступ к таблице для " + OwnerEmail + ".\n" +
		"Откройте таблицу, нажмите «Настройки доступа», добавьте этот адрес с ролью «Редактор».\n" +
		"После этого пришлите адрес страницы."
}
