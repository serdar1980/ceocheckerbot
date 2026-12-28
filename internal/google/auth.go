// Package google ходит в Google API от имени аккаунта бота по refresh token.
package google

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const ScopeSpreadsheets = "https://www.googleapis.com/auth/spreadsheets"

// Clients — Sheets API для записи и проверки права на правку.
type Clients struct {
	Sheets *sheets.Service
}

func NewClients(ctx context.Context, clientID, clientSecret, refreshToken string) (*Clients, error) {
	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{ScopeSpreadsheets},
	}
	token := &oauth2.Token{RefreshToken: refreshToken}
	httpClient := cfg.Client(ctx, token)

	sheetsSvc, err := sheets.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("клиент Sheets API: %w", err)
	}
	return &Clients{Sheets: sheetsSvc}, nil
}
