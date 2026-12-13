package api

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// maxLoggedHost cuts a refused Host in the detail and the log: it is
// whatever the client sent, up to the header limit.
const maxLoggedHost = 100

// CheckHost wraps next so that a request whose Host is not acceptable is
// answered with 421 problem+json before any route runs, whatever address
// serve listens on (spec api-contract, "Requests for unknown host names are
// refused"; harden-serve-http design D3, O1 c). It keeps a DNS-rebinding
// page from reading the API: such a page always reaches the server under an
// attacker-controlled name, while a browser sends an IP-literal Host only
// when the page's own origin is that IP.
//
// A Host is acceptable when, without its port and IPv6 brackets, it is
// localhost, an IP literal, or equal to an allowed name, all ASCII
// case-insensitively. An empty Host is refused. Each refusal logs one INFO
// line; nothing is logged at WARN, so a scan cannot flood the log.
func CheckHost(next http.Handler, allowed []string, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hostAllowed(r.Host, allowed) {
			next.ServeHTTP(w, r)
			return
		}
		host := r.Host
		if len(host) > maxLoggedHost {
			host = host[:maxLoggedHost] + "..."
		}
		logger.InfoContext(r.Context(), "refused a request for an unlisted host", "host", host)
		writeProblem(w, huma.Error421MisdirectedRequest(fmt.Sprintf(
			"this server does not answer for the host %q; use localhost or an IP address, or list the name in server.allowed_hosts", host)))
	})
}

// hostAllowed applies CheckHost's rule to one Host value.
func hostAllowed(hostport string, allowed []string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	} else if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	// ParseAddr also takes an IPv6 zone, as in [fe80::1%25en0].
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	for _, a := range allowed {
		if strings.EqualFold(host, a) {
			return true
		}
	}
	return false
}
