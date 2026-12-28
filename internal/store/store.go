// Package store хранит связку id Telegram и ссылки на таблицу.
package store

import "context"

// Binding — сохранённая ссылка пользователя на Google-таблицу.
type Binding struct {
	TelegramID     int64
	SpreadsheetURL string
}

// Store переживает перезапуск процесса. Реализация в памяти — только для тестов.
type Store interface {
	Put(ctx context.Context, telegramID int64, spreadsheetURL string) error
	Get(ctx context.Context, telegramID int64) (Binding, bool, error)
	GetCalls() int
}
