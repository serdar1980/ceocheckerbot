// Package dialog ведёт сценарий Telegram: ссылка на таблицу, затем адреса страниц.
package dialog

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/serdar1980/ceocheckerbot/internal/access"
	"github.com/serdar1980/ceocheckerbot/internal/page"
	"github.com/serdar1980/ceocheckerbot/internal/sheet"
	"github.com/serdar1980/ceocheckerbot/internal/sheetname"
	"github.com/serdar1980/ceocheckerbot/internal/store"
)

var spreadsheetIDRe = regexp.MustCompile(`(?i)docs\.google\.com/spreadsheets/(?:u/\d+/)?d/([a-zA-Z0-9-_]+)`)

// Dialog обрабатывает одно входящее сообщение. Состояния между сообщениями в
// процессе нет: связка id Telegram и ссылки читается из хранилища.
type Dialog struct {
	Store  store.Store
	Access access.Checker
	Pages  page.Fetcher
	Book   sheet.Book
}

func New(st store.Store, acc access.Checker, pages page.Fetcher, book sheet.Book) *Dialog {
	return &Dialog{Store: st, Access: acc, Pages: pages, Book: book}
}

// Handle возвращает ответ пользователю. На одно сообщение связка читается из хранилища один раз.
func (d *Dialog) Handle(ctx context.Context, telegramID int64, text string) (string, error) {
	binding, hasBinding, err := d.Store.Get(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("чтение связки: %w", err)
	}

	trimmed := strings.TrimSpace(text)
	if id, ok := SpreadsheetID(trimmed); ok {
		if err := d.Store.Put(ctx, telegramID, trimmed); err != nil {
			return "", fmt.Errorf("сохранение связки: %w", err)
		}
		return d.afterSpreadsheet(ctx, id)
	}

	if !hasBinding {
		return "Пришлите ссылку на Google-таблицу.", nil
	}
	if u, ok := parsePageURL(trimmed); ok {
		return d.writePage(ctx, binding, trimmed, u)
	}
	return "Пришлите адрес страницы целиком, с http:// или https://.", nil
}

func (d *Dialog) afterSpreadsheet(ctx context.Context, spreadsheetID string) (string, error) {
	allowed, err := d.canEdit(ctx, spreadsheetID)
	if err != nil {
		return "", err
	}
	if !allowed {
		return access.GrantMessage(), nil
	}
	return "Таблица доступна. Пришлите адрес страницы.", nil
}

func (d *Dialog) writePage(ctx context.Context, binding store.Binding, pageURL string, u *url.URL) (string, error) {
	id, ok := SpreadsheetID(binding.SpreadsheetURL)
	if !ok {
		return "Сохранённая ссылка на таблицу не разбирается. Пришлите ссылку ещё раз.", nil
	}
	allowed, err := d.canEdit(ctx, id)
	if err != nil {
		return "", err
	}
	if !allowed {
		return access.GrantMessage(), nil
	}

	snap, err := d.Pages.Fetch(ctx, pageURL)
	if err != nil {
		var conflict *page.ConflictError
		if errors.As(err, &conflict) {
			return "Страница не записана: у повторов одного адреса картинки разные alt или title.", nil
		}
		if errors.Is(err, page.ErrForbiddenAddress) {
			return "Этот адрес не открыть: бот загружает только сайты в интернете на портах 80 и 443.", nil
		}
		return "", fmt.Errorf("чтение страницы: %w", err)
	}
	name := sheetname.FromURL(u)
	if err := d.Book.ReplaceSheet(ctx, id, name, sheet.Rows(snap)); err != nil {
		return "", fmt.Errorf("запись листа: %w", err)
	}
	return savedMessage(pageURL, name, snap), nil
}

func (d *Dialog) canEdit(ctx context.Context, spreadsheetID string) (bool, error) {
	allowed, err := d.Access.CanEdit(ctx, spreadsheetID)
	if err != nil {
		return false, fmt.Errorf("проверка права на редактирование: %w", err)
	}
	return allowed, nil
}

// maxShownURL — сколько знаков адреса показывать: Telegram не принимает
// сообщения длиннее 4096 знаков.
const maxShownURL = 300

// savedMessage — итог записи: адрес, лист и что собрано со страницы.
func savedMessage(pageURL, sheetName string, snap *page.Snapshot) string {
	if runes := []rune(pageURL); len(runes) > maxShownURL {
		pageURL = string(runes[:maxShownURL]) + "…"
	}
	withoutAlt := 0
	for _, img := range snap.Images {
		if img.Alt == "" {
			withoutAlt++
		}
	}
	return fmt.Sprintf("Адрес сохранён: %s\nЛист: %s\ntitle: %s\ndescription: %s\nКартинок: %d, без alt: %d",
		pageURL, sheetName, presence(snap.Title), presence(snap.Description), len(snap.Images), withoutAlt)
}

func presence(value string) string {
	if value == "" {
		return "нет"
	}
	return "есть"
}

func parsePageURL(text string) (*url.URL, bool) {
	u, err := url.Parse(text)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, false
	}
	return u, true
}

// SpreadsheetID достаёт идентификатор книги из ссылки.
func SpreadsheetID(raw string) (string, bool) {
	m := spreadsheetIDRe.FindStringSubmatch(raw)
	if m == nil {
		return "", false
	}
	return m[1], true
}
