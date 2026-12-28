package store

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schema = `
CREATE TABLE IF NOT EXISTS spreadsheet_bindings (
	telegram_id BIGINT PRIMARY KEY,
	spreadsheet_url TEXT NOT NULL
)`

// Postgres хранит связку в PostgreSQL. Каталог данных задаёт Docker через том хоста.
type Postgres struct {
	pool     *pgxpool.Pool
	getCalls atomic.Int64
}

func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("проверка PostgreSQL: %w", err)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("схема связки: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) Put(ctx context.Context, telegramID int64, spreadsheetURL string) error {
	_, err := p.pool.Exec(ctx, `
INSERT INTO spreadsheet_bindings (telegram_id, spreadsheet_url)
VALUES ($1, $2)
ON CONFLICT (telegram_id) DO UPDATE SET spreadsheet_url = EXCLUDED.spreadsheet_url`,
		telegramID, spreadsheetURL)
	if err != nil {
		return fmt.Errorf("запись связки: %w", err)
	}
	return nil
}

func (p *Postgres) Get(ctx context.Context, telegramID int64) (Binding, bool, error) {
	p.getCalls.Add(1)
	var url string
	err := p.pool.QueryRow(ctx, `
SELECT spreadsheet_url FROM spreadsheet_bindings WHERE telegram_id = $1`, telegramID).Scan(&url)
	if err == pgx.ErrNoRows {
		return Binding{}, false, nil
	}
	if err != nil {
		return Binding{}, false, fmt.Errorf("чтение связки: %w", err)
	}
	return Binding{TelegramID: telegramID, SpreadsheetURL: url}, true, nil
}

func (p *Postgres) GetCalls() int {
	return int(p.getCalls.Load())
}
