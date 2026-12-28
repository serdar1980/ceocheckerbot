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

	clicked, err := clickFirst(taskCtx, RequestButtonSelectors())
	if err != nil {
		return err
	}
	if !clicked {
		return fmt.Errorf("кнопка запроса доступа не найдена")
	}

	if err := chromedp.Do(taskCtx, chromedp.Sleep(time.Second)); err != nil {
		return fmt.Errorf("ожидание диалога запроса доступа: %w", err)
	}

	pageText, err := chromedp.Run(taskCtx, chromedp.Text(chromedp.CSS("body")))
	if err != nil {
		return fmt.Errorf("чтение страницы запроса доступа: %w", err)
	}
	if !sendPromptVisible(pageText) {
		return nil
	}

	sent, err := clickFirst(taskCtx, SendButtonSelectors())
	if err != nil {
		return fmt.Errorf("отправка запроса доступа: %w", err)
	}
	if !sent {
		return fmt.Errorf("диалог запроса открыт, кнопка отправки не нажата")
	}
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
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
	}
	return false, nil
}
