package main

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// MaxPageSize caps how much of a page is read, after decompression.
const MaxPageSize = 2 << 20

// Non-public ranges which netip.Addr has no methods for.
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // this network
	netip.MustParsePrefix("100.64.0.0/10"),  // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),   // IETF assignments
	netip.MustParsePrefix("198.18.0.0/15"),  // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),    // reserved, broadcast
	netip.MustParsePrefix("::/96"),          // IPv4-compatible
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64, embeds IPv4
	netip.MustParsePrefix("64:ff9b:1::/48"), // local NAT64
	netip.MustParsePrefix("2001::/32"),      // Teredo, embeds IPv4
	netip.MustParsePrefix("2002::/16"),      // 6to4, embeds IPv4
	netip.MustParsePrefix("fec0::/10"),      // site-local
}

// httpClient fetches user-supplied URLs, so it only talks to public hosts.
var httpClient = newHTTPClient()

// newHTTPClient returns a client which refuses non-public addresses.
func newHTTPClient() *http.Client {
	dialer := &net.Dialer{Control: checkDial}

	return &http.Client{
		// Prevent slow servers from hanging the bot.
		Timeout: 5 * time.Second,
		// Proxy is left unset: a proxy would bypass the address check.
		Transport: &http.Transport{
			DialContext:       dialer.DialContext,
			ForceAttemptHTTP2: true,
			IdleConnTimeout:   30 * time.Second,
		},
	}
}

// checkDial rejects connections to non-public addresses. It runs after DNS
// resolution and for every redirect, so neither can be used to get around it.
func checkDial(network, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("parsing address: %w", err)
	}
	if !isPublic(addrPort.Addr()) {
		return fmt.Errorf("blocked non-public address %s", addrPort.Addr())
	}
	return nil
}

// isPublic reports whether addr is reachable over the public internet.
func isPublic(addr netip.Addr) bool {
	// Prefixes never match IPv4-mapped or zoned addresses.
	addr = addr.Unmap().WithZone("")

	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
