package page

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
)

func TestK1CheckAddr(t *testing.T) {
	forbidden := []string{
		"0.0.0.1:80", "10.1.2.3:80", "100.64.0.1:80", "127.0.0.1:80", "169.254.169.254:80",
		"172.20.0.3:80", "192.0.0.1:80", "192.0.2.1:80", "192.88.99.1:80", "192.168.1.1:80",
		"198.18.0.1:80", "198.51.100.1:80", "203.0.113.1:80", "224.0.0.1:80", "255.255.255.255:80",
		"[::1]:80", "[::]:80", "[::ffff:127.0.0.1]:80", "[::ffff:10.0.0.1]:443", "[64:ff9b::a00:1]:80",
		"[fc00::1]:80", "[fe80::1]:80", "[fe80::1%eth0]:80", "[ff02::1]:80",
		"[2001::1]:80", "[2001:db8::1]:80", "[2002:7f00:1::1]:80",
		"8.8.8.8:22", "8.8.8.8:5432", "8.8.8.8:8080",
	}
	for _, s := range forbidden {
		if err := checkAddr(netip.MustParseAddrPort(s)); !errors.Is(err, ErrForbiddenAddress) {
			t.Errorf("%s должен быть закрыт, получено %v", s, err)
		}
	}
	allowed := []string{
		"8.8.8.8:80", "8.8.8.8:443", "172.15.0.1:80", "172.32.0.1:443", "[::ffff:8.8.8.8]:80",
		"[2a02:6b8::2:242]:443", "[2606:4700::1111]:80",
	}
	for _, s := range allowed {
		if err := checkAddr(netip.MustParseAddrPort(s)); err != nil {
			t.Errorf("%s должен быть открыт: %v", s, err)
		}
	}
}

// countingServer считает запросы, которые до него дошли.
func countingServer(t *testing.T, h http.HandlerFunc) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func servePage(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, `<html><head><title>внутренняя</title></head></html>`)
}

func addrOf(srv *httptest.Server) netip.AddrPort {
	return netip.MustParseAddrPort(srv.Listener.Addr().String())
}

func TestK2InternalAddressIsNotRequested(t *testing.T) {
	// Порт теста не 80, поэтому проверяется IP: порт подменяется на разрешённый.
	client := guardedClient(func(ap netip.AddrPort) error {
		return checkAddr(netip.AddrPortFrom(ap.Addr(), 80))
	})
	srv, hits := countingServer(t, servePage)
	for _, raw := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		for name, f := range map[string]*HTTPFetcher{"бот": NewHTTPFetcher(), "только IP": {Client: client}} {
			if _, err := f.Fetch(context.Background(), raw); !errors.Is(err, ErrForbiddenAddress) {
				t.Errorf("%s, %s: ожидался запрет, получено %v", name, raw, err)
			}
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("на внутренний сервер ушло запросов %d, ожидалось 0", hits.Load())
	}
}

func TestK3RedirectToInternalAddress(t *testing.T) {
	inner, innerHits := countingServer(t, servePage)
	outer, outerHits := countingServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, inner.URL, http.StatusFound)
	})
	f := &HTTPFetcher{Client: guardedClient(func(ap netip.AddrPort) error {
		if ap == addrOf(outer) {
			return nil // роль внешнего сайта
		}
		return checkAddr(ap)
	})}
	if _, err := f.Fetch(context.Background(), outer.URL); !errors.Is(err, ErrForbiddenAddress) {
		t.Fatalf("перенаправление внутрь должно дать запрет, получено %v", err)
	}
	if outerHits.Load() != 1 || innerHits.Load() != 0 {
		t.Fatalf("запросов на внешний %d, на внутренний %d, ожидалось 1 и 0", outerHits.Load(), innerHits.Load())
	}
}

func TestK4ProxyIsNotUsed(t *testing.T) {
	// ProxyFromEnvironment запоминает окружение при первом вызове, поэтому
	// проверяется сам транспорт, а не переменные.
	transport, ok := NewHTTPFetcher().Client.Transport.(*http.Transport)
	if !ok {
		t.Fatal("загрузчик должен использовать транспорт с проверкой адреса")
	}
	if transport.Proxy != nil {
		t.Fatal("прокси из окружения обошёл бы проверку адреса")
	}
}
