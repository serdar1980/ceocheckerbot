package dialog

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/serdar1980/ceocheckerbot/internal/access"
	"github.com/serdar1980/ceocheckerbot/internal/page"
	"github.com/serdar1980/ceocheckerbot/internal/sheet"
	"github.com/serdar1980/ceocheckerbot/internal/store"
)

const (
	userID       int64 = 1001
	sheetURL           = "https://docs.google.com/spreadsheets/d/bookABC/edit"
	pageURL            = "https://www.example.test/vse-poleznaya-informaciya"
	exampleSheet       = "vse-poleznaya-informaciya"
)

func TestK1InvalidNameDoesNotCreateSheet(t *testing.T) {
	d, book, _, _ := newAllowedDialog(t)
	ctx := context.Background()
	if _, err := d.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}

	reply, err := d.Handle(ctx, userID, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "другое имя") {
		t.Fatalf("пустое имя: ответ %q", reply)
	}
	if book.HasSheet("bookABC", "") {
		t.Fatal("К1: пустое имя не должно создавать лист")
	}

	reply, err = d.Handle(ctx, userID, strings.Repeat("n", 100))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "другое имя") {
		t.Fatalf("имя из 100 знаков: ответ %q", reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("К1: при отказе запись вызывалась %d раз", book.WriteCalls())
	}

	if _, err := d.Handle(ctx, userID, "a"); err != nil {
		t.Fatal(err)
	}
	if !book.HasSheet("bookABC", "a") {
		t.Fatal("К1: имя из 1 знака должно создать лист")
	}

	d99, book99, _, _ := newAllowedDialog(t)
	if _, err := d99.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := d99.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}
	name99 := strings.Repeat("n", 99)
	reply, err = d99.Handle(ctx, userID, name99)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Лист записан." {
		t.Fatalf("К1: имя из 99 знаков должно приниматься: %q", reply)
	}
	if !book99.HasSheet("bookABC", name99) {
		t.Fatal("К1: имя из 99 знаков должно создать лист")
	}
}

func TestK1SheetNameKeepsEdgeSpaces(t *testing.T) {
	ctx := context.Background()

	dSpace, bookSpace, _, _ := newAllowedDialog(t)
	if _, err := dSpace.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := dSpace.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}
	reply, err := dSpace.Handle(ctx, userID, " ")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Лист записан." {
		t.Fatalf("имя из одного пробела должно приниматься: %q", reply)
	}
	if !bookSpace.HasSheet("bookABC", " ") {
		t.Fatal("лист должен получить имя из одного пробела без обрезки")
	}

	dLong, bookLong, _, _ := newAllowedDialog(t)
	if _, err := dLong.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := dLong.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}
	name100 := strings.Repeat("n", 99) + " "
	reply, err = dLong.Handle(ctx, userID, name100)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "другое имя") {
		t.Fatalf("имя из 99 знаков и краевого пробела должно отклоняться: %q", reply)
	}
	if bookLong.HasSheet("bookABC", name100) || bookLong.HasSheet("bookABC", strings.Repeat("n", 99)) {
		t.Fatal("после отказа лист не должен создаваться")
	}
	if bookLong.WriteCalls() != 0 {
		t.Fatalf("при отказе WriteCalls = %d, ожидалось 0", bookLong.WriteCalls())
	}
}

func TestK2ForbiddenNameDoesNotCreateSheet(t *testing.T) {
	marks := []string{":", `\`, "/", "?", "*", "[", "]"}
	rejected := 0
	for _, mark := range marks {
		d, book, _, _ := newAllowedDialog(t)
		ctx := context.Background()
		if _, err := d.Handle(ctx, userID, sheetURL); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Handle(ctx, userID, pageURL); err != nil {
			t.Fatal(err)
		}
		name := "bad" + mark + "name"
		reply, err := d.Handle(ctx, userID, name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(reply, "другое имя") {
			t.Errorf("знак %q: ответ %q", mark, reply)
			continue
		}
		if book.HasSheet("bookABC", name) || book.WriteCalls() != 0 {
			t.Errorf("знак %q: лист не должен создаваться", mark)
			continue
		}
		rejected++
	}
	if rejected != 7 {
		t.Fatalf("К2: ожидалось 7 отказов, получено %d", rejected)
	}
}

func TestK3ExampleSheetName(t *testing.T) {
	d, book, _, _ := newAllowedDialog(t)
	ctx := context.Background()
	if _, err := d.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}
	reply, err := d.Handle(ctx, userID, exampleSheet)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Лист записан." {
		t.Fatalf("ответ: %q", reply)
	}
	if !book.HasSheet("bookABC", exampleSheet) {
		t.Fatal("К3: лист должен получить присланное имя без префикса")
	}
	if book.HasSheet("bookABC", "seo-"+exampleSheet) {
		t.Fatal("К3: префикс к имени не добавляется")
	}
}

func TestK4K5ViaDialog(t *testing.T) {
	d, book, pages, _ := newAllowedDialog(t)
	pages.Pages["https://www.example.test/b"] = &page.Snapshot{
		URL: "https://www.example.test/b", Title: "B", Description: "db",
		Images: []page.Image{{Role: "image", Src: "https://www.example.test/b.jpg"}},
	}
	ctx := context.Background()
	if _, err := d.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	writePage(t, d, pageURL, "list-a")
	countA, err := book.RowCount(ctx, "bookABC", "list-a")
	if err != nil {
		t.Fatal(err)
	}
	writePage(t, d, "https://www.example.test/b", "list-b")
	countA2, err := book.RowCount(ctx, "bookABC", "list-a")
	if err != nil {
		t.Fatal(err)
	}
	if countA2 != countA {
		t.Fatalf("К4: строк листа A было %d, стало %d", countA, countA2)
	}
	countB, err := book.RowCount(ctx, "bookABC", "list-b")
	if err != nil {
		t.Fatal(err)
	}

	pages.Pages[pageURL] = &page.Snapshot{
		URL: pageURL, Title: "A2", Description: "da2",
		Images: []page.Image{
			{Role: "image", Src: "https://www.example.test/a1.jpg"},
			{Role: "image", Src: "https://www.example.test/a2.jpg"},
		},
	}
	writePage(t, d, pageURL, "list-a")
	countB2, err := book.RowCount(ctx, "bookABC", "list-b")
	if err != nil {
		t.Fatal(err)
	}
	if countB2 != countB {
		t.Fatalf("К5: строк листа B было %d, стало %d", countB, countB2)
	}
}

func TestK6NoWriteWithoutAccess(t *testing.T) {
	st := store.NewMemory()
	book := sheet.NewMemory()
	req := &access.CountingRequester{}
	d := New(st, &access.Service{
		Checker:   &access.StaticChecker{Allow: false},
		Requester: req,
	}, fixturePages(), book)

	ctx := context.Background()
	reply, err := d.Handle(ctx, userID, sheetURL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("К6: ответ должен просить подтвердить доступ для %s: %q", access.OwnerEmail, reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("К6: запись вызывалась %d раз, ожидалось 0", book.WriteCalls())
	}

	reply, err = d.Handle(ctx, userID, pageURL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("К6: без доступа адрес страницы не должен вести к записи: %q", reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("К6: после адреса страницы запись вызывалась %d раз", book.WriteCalls())
	}
}

func TestK6BrowserErrorStillAsksConfirm(t *testing.T) {
	st := store.NewMemory()
	book := sheet.NewMemory()
	req := &access.CountingRequester{Err: errors.New("кнопка не найдена")}
	d := New(st, &access.Service{
		Checker:   &access.StaticChecker{Allow: false},
		Requester: req,
	}, fixturePages(), book)

	ctx := context.Background()
	reply, err := d.Handle(ctx, userID, sheetURL)
	if err != nil {
		t.Fatalf("К6: ошибка браузера не должна уходить общей ошибкой диалога: %v", err)
	}
	if !strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("К6: ответ должен просить подтвердить доступ для %s: %q", access.OwnerEmail, reply)
	}
	if strings.Contains(reply, "Не удалось обработать сообщение") {
		t.Fatalf("К6: штатный текст подменён общей ошибкой: %q", reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("К6: запись вызывалась %d раз, ожидалось 0", book.WriteCalls())
	}
}

func TestCheckerErrorIsNotConfirmAccess(t *testing.T) {
	st := store.NewMemory()
	book := sheet.NewMemory()
	d := New(st, &access.Service{
		Checker:   &access.StaticChecker{Err: errors.New("drive 500")},
		Requester: &access.CountingRequester{},
	}, fixturePages(), book)

	reply, err := d.Handle(context.Background(), userID, sheetURL)
	if err == nil {
		t.Fatalf("ошибка Drive должна вернуться вызывающему, ответ %q", reply)
	}
	if strings.Contains(reply, access.OwnerEmail) {
		t.Fatalf("ошибка Drive не должна маскироваться под подтверждение доступа: %q", reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("при ошибке Drive запись вызывалась %d раз", book.WriteCalls())
	}
}

func TestK7ConflictWritesZeroRows(t *testing.T) {
	d, book, pages, _ := newAllowedDialog(t)
	pages.Err = &page.ConflictError{Src: "https://www.example.test/same.jpg"}
	ctx := context.Background()
	if _, err := d.Handle(ctx, userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Handle(ctx, userID, pageURL); err != nil {
		t.Fatal(err)
	}
	reply, err := d.Handle(ctx, userID, exampleSheet)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "не записана") {
		t.Fatalf("К7: ответ %q", reply)
	}
	if book.WriteCalls() != 0 {
		t.Fatalf("К7: в подмену таблицы ушло записей %d, ожидалось 0", book.WriteCalls())
	}
}

func TestK8NoAccessRequestWhenAllowed(t *testing.T) {
	d, _, _, req := newAllowedDialog(t)
	if _, err := d.Handle(context.Background(), userID, sheetURL); err != nil {
		t.Fatal(err)
	}
	if req.Calls() != 0 {
		t.Fatalf("К8: запрос доступа выполнялся %d раз, ожидалось 0", req.Calls())
	}
}

func TestK9BindingReadOnceAfterRestart(t *testing.T) {
	st := store.NewMemory()
	book := sheet.NewMemory()
	req := &access.CountingRequester{}
	acc := &access.Service{Checker: &access.StaticChecker{Allow: true}, Requester: req}
	pages := fixturePages()

	first := New(st, acc, pages, book)
	if _, err := first.Handle(context.Background(), userID, sheetURL); err != nil {
		t.Fatal(err)
	}

	st.ResetGetCalls()
	restarted := New(st, acc, pages, book)
	reply, err := restarted.Handle(context.Background(), userID, pageURL)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Пришлите имя листа." {
		t.Fatalf("после перезапуска бот должен знать таблицу: %q", reply)
	}
	if st.GetCalls() != 1 {
		t.Fatalf("К9: после перезапуска связка читалась %d раз, ожидался 1", st.GetCalls())
	}
	got, ok, err := st.Get(context.Background(), userID)
	if err != nil || !ok {
		t.Fatalf("связка должна сохраниться: ok=%v err=%v", ok, err)
	}
	if got.SpreadsheetURL != sheetURL {
		t.Fatalf("сохранённая ссылка %q", got.SpreadsheetURL)
	}
}

func newAllowedDialog(t *testing.T) (*Dialog, *sheet.Memory, *page.MapFetcher, *access.CountingRequester) {
	t.Helper()
	st := store.NewMemory()
	book := sheet.NewMemory()
	req := &access.CountingRequester{}
	pages := fixturePages()
	d := New(st, &access.Service{
		Checker:   &access.StaticChecker{Allow: true},
		Requester: req,
	}, pages, book)
	return d, book, pages, req
}

func fixturePages() *page.MapFetcher {
	return &page.MapFetcher{Pages: map[string]*page.Snapshot{
		pageURL: {
			URL: pageURL, Title: "A", Description: "da",
			Images: []page.Image{{Role: "image", Src: "https://www.example.test/a.jpg", Alt: "a", Title: "t"}},
		},
	}}
}

func writePage(t *testing.T, d *Dialog, url, name string) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Handle(ctx, userID, url); err != nil {
		t.Fatal(err)
	}
	reply, err := d.Handle(ctx, userID, name)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "Лист записан." {
		t.Fatalf("запись %s: %q", name, reply)
	}
}
