package sheet

import (
	"context"
	"testing"

	"github.com/serdar1980/ceocheckerbot/internal/page"
)

func TestK4K5SheetIsolation(t *testing.T) {
	ctx := context.Background()
	book := NewMemory()
	id := "book-1"

	rowsA := Rows(&page.Snapshot{
		URL: "https://example.test/a", Title: "A", Description: "da",
		Images: []page.Image{{Role: "image", Src: "https://example.test/a.jpg", Alt: "a", Title: "a"}},
	})
	rowsB := Rows(&page.Snapshot{
		URL: "https://example.test/b", Title: "B", Description: "db",
		Images: []page.Image{
			{Role: "image", Src: "https://example.test/b1.jpg"},
			{Role: "image", Src: "https://example.test/b2.jpg"},
		},
	})

	if err := book.ReplaceSheet(ctx, id, "list-a", rowsA); err != nil {
		t.Fatal(err)
	}
	countA, err := book.RowCount(ctx, id, "list-a")
	if err != nil {
		t.Fatal(err)
	}

	if err := book.ReplaceSheet(ctx, id, "list-b", rowsB); err != nil {
		t.Fatal(err)
	}
	countAAfterB, err := book.RowCount(ctx, id, "list-a")
	if err != nil {
		t.Fatal(err)
	}
	if countAAfterB != countA {
		t.Fatalf("К4: после записи листа B число строк листа A изменилось: было %d, стало %d", countA, countAAfterB)
	}

	countB, err := book.RowCount(ctx, id, "list-b")
	if err != nil {
		t.Fatal(err)
	}

	rowsA2 := Rows(&page.Snapshot{
		URL: "https://example.test/a", Title: "A2", Description: "da2",
		Images: []page.Image{
			{Role: "image", Src: "https://example.test/a1.jpg"},
			{Role: "image", Src: "https://example.test/a2.jpg"},
			{Role: "image", Src: "https://example.test/a3.jpg"},
		},
	})
	if err := book.ReplaceSheet(ctx, id, "list-a", rowsA2); err != nil {
		t.Fatal(err)
	}
	countBAfterRewrite, err := book.RowCount(ctx, id, "list-b")
	if err != nil {
		t.Fatal(err)
	}
	if countBAfterRewrite != countB {
		t.Fatalf("К5: повторная запись A изменила число строк листа B: было %d, стало %d", countB, countBAfterRewrite)
	}
	gotA := book.SheetRows(id, "list-a")
	if len(gotA) != len(rowsA2) {
		t.Fatalf("К5: лист A должен замениться целиком, строк %d, ожидалось %d", len(gotA), len(rowsA2))
	}
	if gotA[1][1] != "A2" {
		t.Fatalf("К5: лист A не заменён новым содержимым: %+v", gotA)
	}
}
