package access

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestK8NoRequestWhenEditAllowed(t *testing.T) {
	req := &CountingRequester{}
	svc := &Service{
		Checker:   &StaticChecker{Allow: true},
		Requester: req,
	}
	ok, err := svc.Ensure(context.Background(), "sheet-id", "https://docs.google.com/spreadsheets/d/sheet-id/edit")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("при уже выданном праве Ensure должен вернуть true")
	}
	if req.Calls() != 0 {
		t.Fatalf("К8: запрос доступа выполнялся %d раз, ожидалось 0", req.Calls())
	}
}

func TestRequestWhenEditDenied(t *testing.T) {
	req := &CountingRequester{}
	svc := &Service{
		Checker:   &StaticChecker{Allow: false},
		Requester: req,
	}
	ok, err := svc.Ensure(context.Background(), "sheet-id", "https://docs.google.com/spreadsheets/d/sheet-id/edit")
	if !errors.Is(err, ErrNeedAccess) {
		t.Fatalf("без права ожидался ErrNeedAccess, получено %v", err)
	}
	if ok {
		t.Fatal("без права Ensure должен вернуть false")
	}
	if req.Calls() != 1 {
		t.Fatalf("без права запрос доступа должен выполниться 1 раз, было %d", req.Calls())
	}
}

func TestK6ConfirmMessage(t *testing.T) {
	msg := ConfirmMessage()
	if !strings.Contains(msg, OwnerEmail) {
		t.Fatalf("сообщение должно просить подтвердить доступ для %s: %q", OwnerEmail, msg)
	}
}

func TestBrowserErrorStillNeedAccess(t *testing.T) {
	req := &CountingRequester{Err: errors.New("кнопка не найдена")}
	svc := &Service{
		Checker:   &StaticChecker{Allow: false},
		Requester: req,
	}
	ok, err := svc.Ensure(context.Background(), "sheet-id", "https://docs.google.com/spreadsheets/d/sheet-id/edit")
	if ok {
		t.Fatal("без права Ensure должен вернуть false")
	}
	if !errors.Is(err, ErrNeedAccess) {
		t.Fatalf("ошибка браузера должна оставлять ErrNeedAccess: %v", err)
	}
	if req.Calls() != 1 {
		t.Fatalf("запрос доступа: %d", req.Calls())
	}
}

func TestCheckerErrorIsNotNeedAccess(t *testing.T) {
	svc := &Service{
		Checker:   &StaticChecker{Err: errors.New("drive 500")},
		Requester: &CountingRequester{},
	}
	ok, err := svc.Ensure(context.Background(), "sheet-id", "https://docs.google.com/spreadsheets/d/sheet-id/edit")
	if ok {
		t.Fatal("при ошибке проверки права доступ не считается выданным")
	}
	if err == nil || errors.Is(err, ErrNeedAccess) {
		t.Fatalf("ошибка Drive не должна маскироваться под ErrNeedAccess: %v", err)
	}
}
