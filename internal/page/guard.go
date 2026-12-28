package page

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// ErrForbiddenAddress — адрес не из интернета или порт не 80 и не 443.
var ErrForbiddenAddress = errors.New("адрес закрыт для загрузки")

// forbiddenV4 — частные, служебные и зарезервированные диапазоны IPv4.
var forbiddenV4 = prefixes(
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8",
	"169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24",
	"192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24",
	"203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
)

// У IPv6 публичный только publicV6, внутри него forbiddenV6 — служебные и
// переходные диапазоны, в которых может лежать внутренний IPv4.
var (
	publicV6    = netip.MustParsePrefix("2000::/3")
	forbiddenV6 = prefixes("2001::/23", "2001:db8::/32", "2002::/16")
)

func prefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// checkAddr разрешает только публичный IP и порты 80 и 443.
func checkAddr(ap netip.AddrPort) error {
	addr := ap.Addr().Unmap()
	forbidden := forbiddenV4
	allowed := addr.Is4()
	if addr.Is6() {
		forbidden = forbiddenV6
		allowed = addr.Zone() == "" && publicV6.Contains(addr)
	}
	for _, p := range forbidden {
		if p.Contains(addr) {
			allowed = false
		}
	}
	if !allowed || (ap.Port() != 80 && ap.Port() != 443) {
		return fmt.Errorf("%w: %s", ErrForbiddenAddress, ap)
	}
	return nil
}

// guardedClient вызывает check перед каждым соединением, когда имя уже
// разобрано в IP. Поэтому проверку не обходят ни DNS, ни перенаправление.
func guardedClient(check func(netip.AddrPort) error) *http.Client {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("%w: %s", ErrForbiddenAddress, address)
			}
			return check(ap)
		},
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil // иначе проверялся бы адрес прокси, а не страницы
	transport.DialContext = dialer.DialContext
	return &http.Client{Timeout: 30 * time.Second, Transport: transport}
}
