// Package browser нажимает кнопку запроса доступа в Chrome с уже вошедшим профилем.
package browser

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

// Chrome подключается к браузеру в Docker. Профиль монтируется с хоста в контейнер браузера.
type Chrome struct {
	debugURL string
	calls    atomic.Int64
}

func NewChrome(debugURL string) *Chrome {
	return &Chrome{debugURL: debugURL}
}

func (c *Chrome) Calls() int {
	return int(c.calls.Load())
}

// RequestEdit открывает ссылку таблицы и нажимает кнопку запроса доступа.
func (c *Chrome) RequestEdit(ctx context.Context, spreadsheetURL string) error {
	c.calls.Add(1)
	allocCtx, cancelAlloc := remote.NewAllocator(ctx, c.debugURL)
	defer cancelAlloc()
	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	if err := chromedp.Do(taskCtx,
		chromedp.Navigate(spreadsheetURL),
		chromedp.Sleep(2*time.Second),
	); err != nil {
		return fmt.Errorf("открытие таблицы в браузере: %w", err)
	}

	clicked, err := clickFirst(taskCtx, []string{
		`//button[contains(., "Request access")]`,
		`//button[contains(., "Запросить доступ")]`,
		`//div[@role="button" and contains(., "Request access")]`,
		`//div[@role="button" and contains(., "Запросить доступ")]`,
		`//*[@id="request-access-button"]`,
	})
	if err != nil {
		return err
	}
	if !clicked {
		return fmt.Errorf("кнопка запроса доступа не найдена")
	}

	_, _ = clickFirst(taskCtx, []string{
		`//button[contains(., "Send request")]`,
		`//button[contains(., "Отправить запрос")]`,
		`//button[contains(., "Send")]`,
		`//div[@role="button" and contains(., "Send request")]`,
		`//div[@role="button" and contains(., "Отправить")]`,
	})
	return nil
}

func clickFirst(ctx context.Context, selectors []string) (bool, error) {
	for _, sel := range selectors {
		clickCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := chromedp.Do(clickCtx, chromedp.Click(sel))
		cancel()
		if err == nil {
			return true, nil
		}
	}
	return false, nil
}
