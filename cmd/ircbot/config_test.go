package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	required := "server = irc.test:6697\nchannel = #chan\nnick = bot\n"

	tests := []struct {
		name    string
		data    string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			data: required,
			want: Config{
				Server:         "irc.test:6697",
				SSL:            true,
				Channel:        "#chan",
				Nick:           "bot",
				Ident:          "linkbot",
				Auth:           AuthNone,
				Account:        "bot",
				ReconnectDelay: 30 * time.Second,
			},
		},
		{
			name: "all keys, comments and spacing",
			data: "# comment\n\n" + required +
				"  ssl=false\r\nident =  me \nreconnect_delay = 5m\n" +
				"ssl_verify = true\nauth = sasl\naccount = acc\n" +
				"password = a=b #c",
			want: Config{
				Server:         "irc.test:6697",
				SSL:            false,
				SSLVerify:      true,
				Channel:        "#chan",
				Nick:           "bot",
				Ident:          "me",
				Auth:           AuthSASL,
				Account:        "acc",
				Password:       "a=b #c",
				ReconnectDelay: 5 * time.Minute,
			},
		},
		{name: "empty file", data: "", wantErr: true},
		{name: "missing nick", data: "server = a\nchannel = #b", wantErr: true},
		{name: "no separator", data: required + "ssl", wantErr: true},
		{name: "empty value", data: required + "ident =", wantErr: true},
		{name: "unknown key", data: required + "foo = bar", wantErr: true},
		{name: "bad auth", data: required + "auth = foo", wantErr: true},
		{name: "no password", data: required + "auth = sasl", wantErr: true},
		{name: "bad bool", data: required + "ssl = maybe", wantErr: true},
		{
			name:    "bad delay",
			data:    required + "reconnect_delay = 30",
			wantErr: true,
		},
		{
			name:    "delay too short",
			data:    required + "reconnect_delay = 0s",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ircbot.conf")
			err := os.WriteFile(path, []byte(tt.data), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			got, err := loadConfig(path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := loadConfig(filepath.Join(t.TempDir(), "missing.conf"))
	if err == nil {
		t.Fatal("expected an error")
	}
}

// The example config must always be loadable.
func TestLoadConfigExample(t *testing.T) {
	_, err := loadConfig("../../init/ircbot.conf.example")
	if err != nil {
		t.Fatal(err)
	}
}
