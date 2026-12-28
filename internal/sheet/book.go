package sheet

import "context"

// Book — книга пользователя. Запись одного имени не трогает остальные листы.
type Book interface {
	ReplaceSheet(ctx context.Context, spreadsheetID, sheetName string, rows [][]string) error
	RowCount(ctx context.Context, spreadsheetID, sheetName string) (int, error)
	WriteCalls() int
}
