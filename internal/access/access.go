// Package access проверяет право на редактирование и при необходимости запрашивает его.
package access

import (
	"context"
	"errors"
	"fmt"
)

// ErrNeedAccess — права на редактирование нет. Браузер мог не нажать кнопку:
// вызывающий всё равно сообщает пользователю подтвердить доступ.
var ErrNeedAccess = errors.New("нужно подтвердить доступ на редактирование")

const OwnerEmail = "chenballbey890@gmail.com"

// Checker читает, есть ли право на редактирование. Запись в таблицу не вызывает.
type Checker interface {
	CanEdit(ctx context.Context, spreadsheetID string) (bool, error)
}

// Requester нажимает кнопку запроса доступа в браузере. Sheets API сюда не входит.
type Requester interface {
	RequestEdit(ctx context.Context, spreadsheetURL string) error
	Calls() int
}

// Service решает, нужен ли запрос доступа.
type Service struct {
	Checker   Checker
	Requester Requester
}

// Ensure возвращает true, если право на редактирование уже есть.
// Если права нет, запрос уходит в браузер ровно один раз за вызов.
func (s *Service) Ensure(ctx context.Context, spreadsheetID, spreadsheetURL string) (bool, error) {
	ok, err := s.Checker.CanEdit(ctx, spreadsheetID)
	if err != nil {
		return false, fmt.Errorf("проверка права на редактирование: %w", err)
	}
	if ok {
		return true, nil
	}
	if err := s.Requester.RequestEdit(ctx, spreadsheetURL); err != nil {
		return false, fmt.Errorf("%w: %w", ErrNeedAccess, err)
	}
	return false, ErrNeedAccess
}

// ConfirmMessage — текст пользователю, пока владелец не выдал доступ.
func ConfirmMessage() string {
	return "Подтвердите доступ на редактирование для " + OwnerEmail
}
