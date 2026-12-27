package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestIsPublic(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"8.8.8.8", true},
		{"172.32.0.1", true},
		{"100.128.0.1", true},
		{"2606:4700:4700::1111", true},
		{"::ffff:8.8.8.8", true},
		{"127.0.0.1", false},
		{"10.0.0.1", false},
		{"172.16.0.1", false},
		{"192.168.1.1", false},
		{"169.254.169.254", false},
		{"100.64.0.1", false},
		{"0.0.0.0", false},
		{"0.1.2.3", false},
		{"224.0.0.1", false},
		{"255.255.255.255", false},
		{"::", false},
		{"::1", false},
		{"::ffff:192.168.1.1", false},
		{"64:ff9b::c0a8:101", false},
		{"2002:c0a8:101::1", false},
		{"fd00::1", false},
		{"fe80::1%eth0", false},
		{"fec0::1%eth0", false},
		{"ff02::1", false},
	}

	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			got := isPublic(netip.MustParseAddr(tt.addr))
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHTTPClientBlocksLocal(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	byName := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	for _, url := range []string{srv.URL, byName} {
		t.Run(url, func(t *testing.T) {
			res, err := newHTTPClient().Get(url)
			if err == nil {
				res.Body.Close()
				t.Fatal("expected the request to be blocked")
			}
			if !strings.Contains(err.Error(), "blocked non-public") {
				t.Errorf("unexpected error: %s", err)
			}
		})
	}
}

func TestFetchURLInfoSizeCap(t *testing.T) {
	title := "<title>hello</title>"
	padding := strings.Repeat(" ", MaxPageSize)

	tests := []struct {
		name string
		page string
		want string
	}{
		{"small page", title, "\x02[Title]\x0F hello"},
		{"title before the cap", title + padding, "\x02[Title]\x0F hello"},
		{"title after the cap", padding + title, ""},
	}

	// The test server is local, which the real client refuses.
	original := httpClient
	httpClient = http.DefaultClient
	t.Cleanup(func() { httpClient = original })

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, req *http.Request) {
					// Fails for large pages: the client hangs up early.
					_, err := w.Write([]byte(tt.page))
					if err != nil {
						t.Logf("writing page: %s", err)
					}
				}))
			t.Cleanup(srv.Close)

			got := fetchURLInfo(srv.URL)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
