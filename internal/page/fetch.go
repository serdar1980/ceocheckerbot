package page

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Fetcher загружает HTML страницы.
type Fetcher interface {
	Fetch(ctx context.Context, pageURL string) (*Snapshot, error)
}

// HTTPFetcher ходит на страницу по HTTP. Клиент из NewHTTPFetcher открывает
// только публичные адреса.
type HTTPFetcher struct {
	Client *http.Client
}

func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{Client: guardedClient(checkAddr)}
}

func (f *HTTPFetcher) Fetch(ctx context.Context, pageURL string) (*Snapshot, error) {
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, fmt.Errorf("адрес страницы: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, fmt.Errorf("адрес страницы должен быть http или https")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("запрос страницы: %w", err)
	}
	req.Header.Set("User-Agent", "ceocheckerbot/1")
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("загрузка страницы: код %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("чтение страницы: %w", err)
	}
	// После перенаправления относительные src считаются от конечного адреса,
	// а в листе остаётся присланный.
	snap, err := Parse(resp.Request.URL, string(body))
	if err != nil {
		return nil, err
	}
	snap.URL = base.String()
	return snap, nil
}

// MapFetcher отдаёт заранее разобранные снимки. Для тестов.
type MapFetcher struct {
	Pages map[string]*Snapshot
	Err   error
}

func (f *MapFetcher) Fetch(_ context.Context, pageURL string) (*Snapshot, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	snap, ok := f.Pages[pageURL]
	if !ok {
		return nil, fmt.Errorf("нет фикстуры страницы %s", pageURL)
	}
	return snap, nil
}
