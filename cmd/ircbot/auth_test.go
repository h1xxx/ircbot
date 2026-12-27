package main

import "testing"

func TestNewTLSConfig(t *testing.T) {
	tests := []struct {
		name     string
		conf     Config
		wantHost string
		wantSkip bool
	}{
		{
			name:     "verify",
			conf:     Config{Server: "irc.test:6697", SSLVerify: true},
			wantHost: "irc.test",
		},
		{
			name:     "no port, no verify",
			conf:     Config{Server: "irc.test"},
			wantHost: "irc.test",
			wantSkip: true,
		},
		{
			name:     "ipv6",
			conf:     Config{Server: "[::1]:6697", SSLVerify: true},
			wantHost: "::1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newTLSConfig(&tt.conf)
			if got.ServerName != tt.wantHost {
				t.Errorf("host: got %q, want %q",
					got.ServerName, tt.wantHost)
			}
			if got.InsecureSkipVerify != tt.wantSkip {
				t.Errorf("skip verify: got %v, want %v",
					got.InsecureSkipVerify, tt.wantSkip)
			}
		})
	}
}

func TestNewSASLClient(t *testing.T) {
	tests := []struct {
		auth   string
		wantIR string
	}{
		{AuthNone, ""},
		{AuthNickServ, ""},
		{AuthSASL, "\x00acc\x00pw"},
	}

	for _, tt := range tests {
		t.Run(tt.auth, func(t *testing.T) {
			conf := &Config{Auth: tt.auth, Account: "acc", Password: "pw"}
			got := newSASLClient(conf)
			if got == nil {
				if tt.wantIR != "" {
					t.Fatal("expected a client")
				}
				return
			}

			mech, ir, err := got.Start()
			if err != nil {
				t.Fatal(err)
			}
			if mech != "PLAIN" || string(ir) != tt.wantIR {
				t.Errorf("got %s %q, want PLAIN %q", mech, ir, tt.wantIR)
			}
		})
	}
}
