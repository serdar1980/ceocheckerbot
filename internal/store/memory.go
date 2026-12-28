package store

import (
	"context"
	"sync"
)

// Memory — подмена хранилища. Считает чтения Get.
type Memory struct {
	mu       sync.Mutex
	data     map[int64]string
	getCalls int
}

func NewMemory() *Memory {
	return &Memory{data: make(map[int64]string)}
}

func (m *Memory) Put(_ context.Context, telegramID int64, spreadsheetURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[telegramID] = spreadsheetURL
	return nil
}

func (m *Memory) Get(_ context.Context, telegramID int64) (Binding, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getCalls++
	url, ok := m.data[telegramID]
	if !ok {
		return Binding{}, false, nil
	}
	return Binding{TelegramID: telegramID, SpreadsheetURL: url}, true, nil
}

func (m *Memory) GetCalls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getCalls
}

func (m *Memory) ResetGetCalls() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getCalls = 0
}
