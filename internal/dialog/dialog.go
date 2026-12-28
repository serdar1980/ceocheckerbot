// Package dialog ведёт сценарий Telegram: ссылка на таблицу, адрес страницы, имя листа.
package dialog

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/serdar1980/ceocheckerbot/internal/access"
	"github.com/serdar1980/ceocheckerbot/internal/page"
	"github.com/serdar1980/ceocheckerbot/internal/sheet"
	"github.com/serdar1980/ceocheckerbot/internal/sheetname"
	"github.com/serdar1980/ceocheckerbot/internal/store"
)

var spreadsheetIDRe = regexp.MustCompile(`(?i)docs\.google\.com/spreadsheets/d/([a-zA-Z0-9-_]+)`)

// Dialog обрабатывает одно входящее сообщение. Состояние шага живёт в процессе.
// Связка id Telegram и ссылки читается из хранилища.
type Dialog struct {
	Store  store.Store
	Access *access.Service
	Pages  page.Fetcher
	Book   sheet.Book

	pendingPage map[int64]string
}

func New(st store.Store, acc *access.Service, pages page.Fetcher, book sheet.Book) *Dialog {
	return &Dialog{
		Store:       st,
		Access:      acc,
		Pages:       pages,
		Book:        book,
		pendingPage: make(map[int64]string),
	}
}

// Handle возвращает ответ пользователю. На одно сообщение связка читается из хранилища один раз.
func (d *Dialog) Handle(ctx context.Context, telegramID int64, text string) (string, error) {
	binding, hasBinding, err := d.Store.Get(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("чтение связки: %w", err)
	}

	trimmed := strings.TrimSpace(text)
	if id, raw, ok := parseSpreadsheet(trimmed); ok {
		if err := d.Store.Put(ctx, telegramID, raw); err != nil {
			return "", fmt.Errorf("сохранение связки: %w", err)
		}
		delete(d.pendingPage, telegramID)
		return d.afterSpreadsheet(ctx, id, raw)
	}

	if pageURL, ok := d.pendingPage[telegramID]; ok {
		return d.finishWrite(ctx, telegramID, binding, hasBinding, pageURL, text)
	}

	if isPageURL(trimmed) {
		if !hasBinding {
			return "Сначала пришлите ссылку на Google-таблицу.", nil
		}
		id, _, ok := parseSpreadsheet(binding.SpreadsheetURL)
		if !ok {
			return "Сохранённая ссылка на таблицу не разбирается. Пришлите ссылку ещё раз.", nil
		}
		allowed, reply, err := d.ensureAccess(ctx, id, binding.SpreadsheetURL)
		if err != nil {
			return "", err
		}
		if !allowed {
			return reply, nil
		}
		d.pendingPage[telegramID] = trimmed
		return "Пришлите имя листа.", nil
	}

	if !hasBinding {
		return "Пришлите ссылку на Google-таблицу.", nil
	}
	return "Пришлите адрес страницы.", nil
}

func (d *Dialog) afterSpreadsheet(ctx context.Context, spreadsheetID, spreadsheetURL string) (string, error) {
	allowed, reply, err := d.ensureAccess(ctx, spreadsheetID, spreadsheetURL)
	if err != nil {
		return "", err
	}
	if !allowed {
		return reply, nil
	}
	return "Таблица доступна. Пришлите адрес страницы.", nil
}

func (d *Dialog) ensureAccess(ctx context.Context, spreadsheetID, spreadsheetURL string) (bool, string, error) {
	allowed, err := d.Access.Ensure(ctx, spreadsheetID, spreadsheetURL)
	if errors.Is(err, access.ErrNeedAccess) {
		if err != access.ErrNeedAccess {
			log.Printf("запрос доступа: %v", err)
		}
		return false, access.ConfirmMessage(), nil
	}
	if err != nil {
		return false, "", err
	}
	if !allowed {
		return false, access.ConfirmMessage(), nil
	}
	return true, "", nil
}

func (d *Dialog) finishWrite(ctx context.Context, telegramID int64, binding store.Binding, hasBinding bool, pageURL, sheetName string) (string, error) {
	if err := sheetname.Validate(sheetName); err != nil {
		return "Имя листа не подходит. Пришлите другое имя.", nil
	}
	if !hasBinding {
		delete(d.pendingPage, telegramID)
		return "Сначала пришлите ссылку на Google-таблицу.", nil
	}
	id, _, ok := parseSpreadsheet(binding.SpreadsheetURL)
	if !ok {
		return "Сохранённая ссылка на таблицу не разбирается. Пришлите ссылку ещё раз.", nil
	}
	allowed, reply, err := d.ensureAccess(ctx, id, binding.SpreadsheetURL)
	if err != nil {
		return "", err
	}
	if !allowed {
		return reply, nil
	}
	snap, err := d.Pages.Fetch(ctx, pageURL)
	if err != nil {
		if _, conflict := err.(*page.ConflictError); conflict {
			delete(d.pendingPage, telegramID)
			return "Страница не записана: у повторов одного адреса картинки разные alt или title.", nil
		}
		return "", fmt.Errorf("чтение страницы: %w", err)
	}
	if err := d.Book.ReplaceSheet(ctx, id, sheetName, sheet.Rows(snap)); err != nil {
		return "", fmt.Errorf("запись листа: %w", err)
	}
	delete(d.pendingPage, telegramID)
	return "Лист записан.", nil
}

func parseSpreadsheet(text string) (id, raw string, ok bool) {
	m := spreadsheetIDRe.FindStringSubmatch(text)
	if m == nil {
		return "", "", false
	}
	return m[1], strings.TrimSpace(text), true
}

func isPageURL(text string) bool {
	u, err := url.Parse(text)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// SpreadsheetID достаёт идентификатор книги из ссылки.
func SpreadsheetID(raw string) (string, bool) {
	id, _, ok := parseSpreadsheet(raw)
	return id, ok
}
