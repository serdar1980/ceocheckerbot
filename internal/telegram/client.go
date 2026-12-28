// Package telegram принимает сообщения Bot API и отправляет ответы.
package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Handler обрабатывает текст одного пользователя.
type Handler func(ctx context.Context, telegramID int64, text string) (string, error)

// handleTimeout ограничивает обработку одного сообщения: они идут по очереди,
// и зависший запрос остановил бы бота для всех.
const handleTimeout = 2 * time.Minute

// Client — длинный опрос getUpdates.
type Client struct {
	token   string
	http    *http.Client
	handler Handler
	offset  int64
}

func New(token string, handler Handler) *Client {
	return &Client{
		token:   token,
		http:    &http.Client{Timeout: 60 * time.Second},
		handler: handler,
	}
}

func (c *Client) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		updates, err := c.getUpdates(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("получение сообщений: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}
		for _, upd := range updates {
			if upd.UpdateID >= c.offset {
				c.offset = upd.UpdateID + 1
			}
			if upd.Message == nil || upd.Message.From == nil {
				continue
			}
			text := upd.Message.Text
			handleCtx, cancel := context.WithTimeout(ctx, handleTimeout)
			reply, err := c.handler(handleCtx, upd.Message.From.ID, text)
			cancel()
			if err != nil {
				log.Printf("обработка сообщения: %v", err)
				reply = "Не удалось обработать сообщение."
			}
			if reply == "" {
				continue
			}
			if err := c.sendMessage(ctx, upd.Message.Chat.ID, reply); err != nil {
				log.Printf("отправка ответа: %v", err)
			}
		}
	}
}

type updateResponse struct {
	OK     bool     `json:"ok"`
	Result []update `json:"result"`
}

type update struct {
	UpdateID int64    `json:"update_id"`
	Message  *message `json:"message"`
}

type message struct {
	Text string `json:"text"`
	From *user  `json:"from"`
	Chat chat   `json:"chat"`
}

type user struct {
	ID int64 `json:"id"`
}

type chat struct {
	ID int64 `json:"id"`
}

// withoutURL убирает из ошибки адрес запроса: в нём токен бота.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

func (c *Client) getUpdates(ctx context.Context) ([]update, error) {
	q := url.Values{}
	q.Set("timeout", "50")
	q.Set("offset", strconv.FormatInt(c.offset, 10))
	endpoint := "https://api.telegram.org/bot" + c.token + "/getUpdates?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, withoutURL(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var parsed updateResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("разбор getUpdates: %w", err)
	}
	if !parsed.OK {
		return nil, fmt.Errorf("getUpdates: отказ Telegram")
	}
	return parsed.Result, nil
}

func (c *Client) sendMessage(ctx context.Context, chatID int64, text string) error {
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("text", text)
	endpoint := "https://api.telegram.org/bot" + c.token + "/sendMessage"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return withoutURL(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sendMessage: код %d", resp.StatusCode)
	}
	return nil
}
