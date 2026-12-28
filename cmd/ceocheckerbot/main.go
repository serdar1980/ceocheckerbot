package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/serdar1980/ceocheckerbot/internal/access"
	"github.com/serdar1980/ceocheckerbot/internal/browser"
	"github.com/serdar1980/ceocheckerbot/internal/config"
	"github.com/serdar1980/ceocheckerbot/internal/dialog"
	"github.com/serdar1980/ceocheckerbot/internal/google"
	"github.com/serdar1980/ceocheckerbot/internal/page"
	"github.com/serdar1980/ceocheckerbot/internal/store"
	"github.com/serdar1980/ceocheckerbot/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.OpenPostgres(ctx, cfg.PostgresDSN())
	if err != nil {
		return err
	}
	defer st.Close()

	clients, err := google.NewClients(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRefreshToken)
	if err != nil {
		return err
	}

	dlg := dialog.New(
		st,
		&access.Service{
			Checker:   clients,
			Requester: browser.NewChrome(cfg.ChromeDebugURL),
		},
		page.NewHTTPFetcher(),
		google.NewBook(clients),
	)

	bot := telegram.New(cfg.TelegramBotToken, dlg.Handle)
	return bot.Run(ctx)
}
