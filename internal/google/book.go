package google

import (
	"context"
	"fmt"

	"google.golang.org/api/sheets/v4"
)

// Book пишет листы через Sheets API.
type Book struct {
	clients *Clients
	writes  int
}

func NewBook(clients *Clients) *Book {
	return &Book{clients: clients}
}

func (b *Book) WriteCalls() int {
	return b.writes
}

func (b *Book) RowCount(ctx context.Context, spreadsheetID, sheetName string) (int, error) {
	resp, err := b.clients.Sheets.Spreadsheets.Values.Get(spreadsheetID, quoteSheet(sheetName)).Context(ctx).Do()
	if err != nil {
		return 0, fmt.Errorf("чтение листа: %w", err)
	}
	return len(resp.Values), nil
}

func (b *Book) ReplaceSheet(ctx context.Context, spreadsheetID, sheetName string, rows [][]string) error {
	b.writes++
	if err := b.ensureSheet(ctx, spreadsheetID, sheetName); err != nil {
		return err
	}
	clearRange := quoteSheet(sheetName)
	if _, err := b.clients.Sheets.Spreadsheets.Values.Clear(spreadsheetID, clearRange, &sheets.ClearValuesRequest{}).Context(ctx).Do(); err != nil {
		return fmt.Errorf("очистка листа: %w", err)
	}
	values := make([][]interface{}, len(rows))
	for i, row := range rows {
		line := make([]interface{}, len(row))
		for j, cell := range row {
			line[j] = cell
		}
		values[i] = line
	}
	_, err := b.clients.Sheets.Spreadsheets.Values.Update(spreadsheetID, quoteSheet(sheetName)+"!A1", &sheets.ValueRange{
		Values: values,
	}).ValueInputOption("RAW").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("запись листа: %w", err)
	}
	return nil
}

func (b *Book) ensureSheet(ctx context.Context, spreadsheetID, sheetName string) error {
	ss, err := b.clients.Sheets.Spreadsheets.Get(spreadsheetID).Fields("sheets.properties").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("открытие таблицы: %w", err)
	}
	for _, sh := range ss.Sheets {
		if sh.Properties != nil && sh.Properties.Title == sheetName {
			return nil
		}
	}
	_, err = b.clients.Sheets.Spreadsheets.BatchUpdate(spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{{
			AddSheet: &sheets.AddSheetRequest{
				Properties: &sheets.SheetProperties{Title: sheetName},
			},
		}},
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("создание листа: %w", err)
	}
	return nil
}

func quoteSheet(name string) string {
	return "'" + escapeSheet(name) + "'"
}

func escapeSheet(name string) string {
	out := make([]rune, 0, len(name))
	for _, r := range name {
		if r == '\'' {
			out = append(out, '\'', '\'')
			continue
		}
		out = append(out, r)
	}
	return string(out)
}
