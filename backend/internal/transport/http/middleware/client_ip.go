package middleware

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

const clientIPKey contextKey = 1

func TrustedClientIP(trustedProxies []netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := remoteIP(r.RemoteAddr)
		if isTrusted(clientIP, trustedProxies) {
			if forwarded := forwardedIP(r.Header.Get("X-Forwarded-For")); forwarded.IsValid() {
				clientIP = forwarded
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientIPKey, clientIP)))
	})
}

func ClientIPFromContext(ctx context.Context) (netip.Addr, bool) {
	clientIP, ok := ctx.Value(clientIPKey).(netip.Addr)
	return clientIP, ok
}

func remoteIP(remoteAddr string) netip.Addr {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	address, _ := netip.ParseAddr(host)
	return address
}

func isTrusted(address netip.Addr, trustedProxies []netip.Prefix) bool {
	for _, prefix := range trustedProxies {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

func forwardedIP(header string) netip.Addr {
	for _, item := range strings.Split(header, ",") {
		if address, err := netip.ParseAddr(strings.TrimSpace(item)); err == nil {
			return address
		}
	}
	return netip.Addr{}
}
