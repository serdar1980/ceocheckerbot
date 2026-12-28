package store

import (
	"context"
	"testing"
)

func TestMemoryPutGet(t *testing.T) {
	ctx := context.Background()
	s := NewMemory()
	if err := s.Put(ctx, 42, "https://docs.google.com/spreadsheets/d/abc/edit"); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Get(ctx, 42)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("связка должна читаться")
	}
	if got.SpreadsheetURL != "https://docs.google.com/spreadsheets/d/abc/edit" {
		t.Fatalf("ссылка: %q", got.SpreadsheetURL)
	}
	if s.GetCalls() != 1 {
		t.Fatalf("чтений Get: %d", s.GetCalls())
	}
}
