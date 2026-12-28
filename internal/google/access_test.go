package google

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func TestK3CanEdit(t *testing.T) {
	cases := []struct {
		name    string
		code    int
		body    string
		want    bool
		wantErr bool
	}{
		{"редактор", 400, `{"error":{"code":400,"message":"Must specify at least one request.","status":"INVALID_ARGUMENT"}}`, true, false},
		{"только чтение", 403, `{"error":{"code":403,"message":"The caller does not have permission","status":"PERMISSION_DENIED"}}`, false, false},
		{"таблицы нет", 404, `{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND"}}`, false, false},
		{"мало области токена", 403, `{"error":{"code":403,"message":"Request had insufficient authentication scopes.","status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"ACCESS_TOKEN_SCOPE_INSUFFICIENT"}]}}`, false, true},
		{"API выключен", 403, `{"error":{"code":403,"message":"Google Sheets API has not been used in project 1 before or it is disabled.","status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"SERVICE_DISABLED"}]}}`, false, true},
		{"сбой Google", 500, `{"error":{"code":500,"message":"Internal error encountered.","status":"INTERNAL"}}`, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var path, sent string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				path, sent = r.URL.Path, strings.TrimSpace(string(b))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			ctx := context.Background()
			svc, err := sheets.NewService(ctx, option.WithHTTPClient(srv.Client()), option.WithEndpoint(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			got, err := (&Clients{Sheets: svc}).CanEdit(ctx, "book")
			if (err != nil) != tc.wantErr {
				t.Fatalf("ошибка %v, ожидалась ошибка: %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("право на редактирование %v, ожидалось %v", got, tc.want)
			}
			if path != "/v4/spreadsheets/book:batchUpdate" {
				t.Fatalf("путь запроса %q", path)
			}
			if sent != `{"requests":[]}` {
				t.Fatalf("проверка должна уходить с пустым списком запросов, ушло %q", sent)
			}
		})
	}
}
