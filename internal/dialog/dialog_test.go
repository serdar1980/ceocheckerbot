package dialog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/serdar1980/ceocheckerbot/internal/access"
	"github.com/serdar1980/ceocheckerbot/internal/page"
	"github.com/serdar1980/ceocheckerbot/internal/sheet"
	"github.com/serdar1980/ceocheckerbot/internal/store"
)

const (
	userID   int64 = 1001
	bookID         = "bookABC"
	sheetURL       = "https://docs.google.com/spreadsheets/d/bookABC/edit?usp=sharing"
	pageA          = "https://www.example.test/a"
	pageB          = "https://www.example.test/b"
	sheetA         = "www.example.test-a"
	sheetB         = "www.example.test-b"
)

type fixture struct {
	dialog *Dialog
	store  *store.Memory
	book   *sheet.Memory
	pages  *countingFetcher
	access *access.StaticChecker
}

// countingFetcher считает загрузки страниц поверх фикстур.
type countingFetcher struct {
	page.MapFetcher
	calls int
}

func (f *countingFetcher) Fetch(ctx context.Context, pageURL string) (*page.Snapshot, error) {
	f.calls++
	return f.MapFetcher.Fetch(ctx, pageURL)
}

func newFixture(allow bool) *fixture {
	f := &fixture{
		store:  store.NewMemory(),
		book:   sheet.NewMemory(),
		access: &access.StaticChecker{Allow: allow},
		pages: &countingFetcher{MapFetcher: page.MapFetcher{Pages: map[string]*page.Snapshot{
			pageA: {
				URL: pageA, Title: "A", Description: "da",
				Images: []page.Image{
					{Role: "image", Src: "https://www.example.test/a1.jpg", Alt: "a"},
					{Role: "image", Src: "https://www.example.test/a2.jpg"},
				},
			},
			pageB: {
				URL: pageB, Title: "B",
				Images: []page.Image{{Role: "image", Src: "https://www.example.test/b.jpg"}},
			},
		}}},
	}
	f.dialog = New(f.store, f.access, f.pages, f.book)
	return f
}

func (f *fixture) send(t *testing.T, text string) string {
	t.Helper()
	reply, err := f.dialog.Handle(context.Background(), userID, text)
	if err != nil {
		t.Fatalf("сообщение %q: %v", text, err)
	}
	return reply
}

func (f *fixture) rows(t *testing.T, name string) int {
	t.Helper()
	n, err := f.book.RowCount(context.Background(), bookID, name)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestK1SpreadsheetWithoutAccessAsksToGrant(t *testing.T) {
	f := newFixture(false)
	if reply := f.send(t, sheetURL); reply != access.GrantMessage() {
		t.Fatalf("на ссылку без права бот должен просить доступ: %q", reply)
	}
	got, ok, err := f.store.Get(context.Background(), userID)
	if err != nil || !ok || got.SpreadsheetURL != sheetURL {
		t.Fatalf("связка должна сохраниться до выдачи доступа: %+v ok=%v err=%v", got, ok, err)
	}
	if f.book.WriteCalls() != 0 {
		t.Fatalf("без права записей %d, ожидалось 0", f.book.WriteCalls())
	}
}

func TestSpreadsheetWithAccessAsksForPage(t *testing.T) {
	f := newFixture(true)
	reply := f.send(t, sheetURL)
	if !strings.Contains(reply, "Таблица доступна") || strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("при выданном праве просить доступ не нужно: %q", reply)
	}
}

func TestK2PageWithoutAccessAsksToGrant(t *testing.T) {
	f := newFixture(false)
	f.send(t, sheetURL)
	if reply := f.send(t, pageA); reply != access.GrantMessage() {
		t.Fatalf("на адрес страницы без права бот должен просить доступ: %q", reply)
	}
	if f.pages.calls != 0 || f.book.WriteCalls() != 0 {
		t.Fatalf("без права загрузок %d, записей %d, ожидалось 0 и 0", f.pages.calls, f.book.WriteCalls())
	}

	f.access.Allow = true
	if reply := f.send(t, pageA); !strings.Contains(reply, "Адрес сохранён") {
		t.Fatalf("после выдачи доступа адрес должен записаться без новой ссылки: %q", reply)
	}
}

func TestK4K7PageWrittenAtOnce(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)
	reply := f.send(t, pageA)
	want := "Адрес сохранён: " + pageA + "\nЛист: " + sheetA +
		"\ntitle: есть\ndescription: есть\nКартинок: 2, без alt: 1"
	if reply != want {
		t.Fatalf("ответ %q, ожидался %q", reply, want)
	}
	if f.book.WriteCalls() != 1 || !f.book.HasSheet(bookID, sheetA) {
		t.Fatalf("на 1 адрес записей %d, лист %s: %v", f.book.WriteCalls(), sheetA, f.book.HasSheet(bookID, sheetA))
	}

	if reply := f.send(t, pageB); !strings.Contains(reply, "description: нет") {
		t.Fatalf("пустой description должен быть назван: %q", reply)
	}
}

func TestK8SheetsAreIsolated(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)
	f.send(t, pageA)
	countA := f.rows(t, sheetA)
	f.send(t, pageB)
	if got := f.rows(t, sheetA); got != countA {
		t.Fatalf("строк листа A было %d, стало %d", countA, got)
	}
	countB := f.rows(t, sheetB)

	f.pages.Pages[pageA] = &page.Snapshot{URL: pageA, Title: "A2"}
	f.send(t, pageA)
	if got := f.rows(t, sheetB); got != countB {
		t.Fatalf("строк листа B было %d, стало %d", countB, got)
	}
	if got := f.book.SheetRows(bookID, sheetA); len(got) != 4 || got[1][1] != "A2" {
		t.Fatalf("повторный адрес должен заменить свой лист: %+v", got)
	}
}

func TestK9BindingReadOnceAfterRestart(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)

	f.store.ResetGetCalls()
	f.dialog = New(f.store, f.access, f.pages, f.book)
	if reply := f.send(t, pageA); !strings.Contains(reply, "Адрес сохранён") {
		t.Fatalf("после перезапуска бот должен знать таблицу: %q", reply)
	}
	if f.store.GetCalls() != 1 {
		t.Fatalf("после перезапуска связка читалась %d раз, ожидался 1", f.store.GetCalls())
	}
}

func TestLongURLFitsTelegramMessage(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)
	long := pageA + "?q=" + strings.Repeat("x", 5000)
	f.pages.Pages[long] = &page.Snapshot{URL: long}
	reply := f.send(t, long)
	if n := len([]rune(reply)); n > 4096 || !strings.Contains(reply, "Адрес сохранён") {
		t.Fatalf("ответ из %d знаков: %.200q", n, reply)
	}
}

func TestSpreadsheetIDFromMultiAccountLink(t *testing.T) {
	id, ok := SpreadsheetID("https://docs.google.com/spreadsheets/u/1/d/OTHER/edit#gid=0")
	if !ok || id != "OTHER" {
		t.Fatalf("id %q, ok=%v", id, ok)
	}
}

func TestK5ForbiddenAddressWritesNothing(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)
	f.pages.Err = fmt.Errorf("загрузка страницы: %w", page.ErrForbiddenAddress)
	if reply := f.send(t, "http://postgres:5432/"); !strings.Contains(reply, "только сайты в интернете") {
		t.Fatalf("ответ %q", reply)
	}
	if f.book.WriteCalls() != 0 {
		t.Fatalf("на запрещённый адрес записей %d, ожидалось 0", f.book.WriteCalls())
	}
}

func TestConflictWritesNothing(t *testing.T) {
	f := newFixture(true)
	f.send(t, sheetURL)
	f.pages.Err = &page.ConflictError{Src: "https://www.example.test/same.jpg"}
	if reply := f.send(t, pageA); !strings.Contains(reply, "не записана") {
		t.Fatalf("ответ %q", reply)
	}
	if f.book.WriteCalls() != 0 {
		t.Fatalf("при расхождении повторов записей %d, ожидалось 0", f.book.WriteCalls())
	}
}

func TestCheckerErrorIsNotGrantRequest(t *testing.T) {
	f := newFixture(false)
	f.access.Err = errors.New("sheets 500")
	reply, err := f.dialog.Handle(context.Background(), userID, sheetURL)
	if err == nil || strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("сбой проверки не должен выглядеть просьбой о доступе: ответ %q, ошибка %v", reply, err)
	}
}

func TestOtherTextAsksForNextStep(t *testing.T) {
	f := newFixture(true)
	for _, text := range []string{"привет", pageA} {
		if reply := f.send(t, text); !strings.Contains(reply, "Google-таблицу") {
			t.Errorf("без таблицы на %q ответ %q", text, reply)
		}
	}
	f.send(t, sheetURL)
	if reply := f.send(t, "www.example.test"); !strings.Contains(reply, "http://") {
		t.Errorf("адрес без схемы: ответ %q", reply)
	}
}
