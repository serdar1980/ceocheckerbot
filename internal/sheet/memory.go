package sheet

import (
	"context"
	"fmt"
	"sync"
)

// Memory — подмена книги для тестов. Сеть не используется.
type Memory struct {
	mu     sync.Mutex
	sheets map[string]map[string][][]string
	writes int
}

func NewMemory() *Memory {
	return &Memory{sheets: make(map[string]map[string][][]string)}
}

func (m *Memory) ReplaceSheet(_ context.Context, spreadsheetID, sheetName string, rows [][]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writes++
	book, ok := m.sheets[spreadsheetID]
	if !ok {
		book = make(map[string][][]string)
		m.sheets[spreadsheetID] = book
	}
	copied := make([][]string, len(rows))
	for i, row := range rows {
		copied[i] = append([]string(nil), row...)
	}
	book[sheetName] = copied
	return nil
}

func (m *Memory) RowCount(_ context.Context, spreadsheetID, sheetName string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	book, ok := m.sheets[spreadsheetID]
	if !ok {
		return 0, fmt.Errorf("книги %s нет", spreadsheetID)
	}
	rows, ok := book[sheetName]
	if !ok {
		return 0, fmt.Errorf("листа %s нет", sheetName)
	}
	return len(rows), nil
}

func (m *Memory) WriteCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.writes
}

func (m *Memory) SheetRows(spreadsheetID, sheetName string) [][]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sheets[spreadsheetID][sheetName]
}

func (m *Memory) HasSheet(spreadsheetID, sheetName string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.sheets[spreadsheetID][sheetName]
	return ok
}
