package telegram

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestSendFailureDoesNotStopBot(t *testing.T) {
	const token = "123:SECRET"
	fails := map[string]func() (*http.Response, error){
		"отказ Telegram": func() (*http.Response, error) { return response(400, `{"ok":false}`), nil },
		"сбой сети":      func() (*http.Response, error) { return nil, errors.New("connection reset") },
	}
	for name, fail := range fails {
		t.Run(name, func(t *testing.T) {
			var journal bytes.Buffer
			log.SetOutput(&journal)
			defer log.SetOutput(io.Discard)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			polls := 0
			c := New(token, func(context.Context, int64, string) (string, error) { return "ответ", nil })
			c.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, "/sendMessage") {
					return fail()
				}
				polls++
				if polls == 1 {
					return response(200, `{"ok":true,"result":[{"update_id":7,"message":{"text":"x","from":{"id":1},"chat":{"id":1}}}]}`), nil
				}
				if got := r.URL.Query().Get("offset"); got != "8" {
					t.Errorf("после сбоя отправки offset %s, ожидался 8", got)
				}
				cancel()
				return response(200, `{"ok":true,"result":[]}`), nil
			})}

			if err := c.Run(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("Run завершился с %v, ожидалась только отмена", err)
			}
			if polls != 2 {
				t.Fatalf("опросов %d, ожидалось 2", polls)
			}
			if !strings.Contains(journal.String(), "отправка ответа") {
				t.Errorf("сбой отправки должен попасть в журнал: %q", journal.String())
			}
			if strings.Contains(journal.String(), "SECRET") {
				t.Errorf("токен попал в журнал: %q", journal.String())
			}
		})
	}
}
