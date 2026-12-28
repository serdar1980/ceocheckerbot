// Package google ходит в Google API от имени аккаунта бота по refresh token.
package google

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	ScopeSpreadsheets = "https://www.googleapis.com/auth/spreadsheets"
	ScopeDriveMeta    = "https://www.googleapis.com/auth/drive.metadata.readonly"
)

// Clients — Sheets API для записи и Drive API для проверки права на правку.
type Clients struct {
	Sheets *sheets.Service
	Drive  *drive.Service
}

func NewClients(ctx context.Context, clientID, clientSecret, refreshToken string) (*Clients, error) {
	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{ScopeSpreadsheets, ScopeDriveMeta},
	}
	token := &oauth2.Token{RefreshToken: refreshToken}
	httpClient := cfg.Client(ctx, token)

	sheetsSvc, err := sheets.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("клиент Sheets API: %w", err)
	}
	driveSvc, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("клиент Drive API: %w", err)
	}
	return &Clients{Sheets: sheetsSvc, Drive: driveSvc}, nil
}
