package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/fluffle/goirc/client"
)

func TestAddNickHandler(t *testing.T) {
	tests := []struct {
		name     string
		assigned string
		want     string
	}{
		{"nick was taken", "hal_", "NICK hal"},
		// Nothing but the reply to the final PING.
		{"nick is ours", "hal", "PONG :end"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { listener.Close() })

			cfg := client.NewConfig("hal")
			cfg.Server = listener.Addr().String()
			cfg.Flood = true
			c := client.Client(cfg)
			addNickHandler(c, &Config{Nick: "hal"})

			err = c.Connect()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { c.Close() })

			server, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { server.Close() })

			err = server.SetDeadline(time.Now().Add(5 * time.Second))
			if err != nil {
				t.Fatal(err)
			}

			// Skip the initial NICK and USER.
			reader := bufio.NewReader(server)
			readLine(t, reader)
			readLine(t, reader)

			_, err = fmt.Fprintf(server, ":irc.test 001 %s :Welcome\r\n"+
				":irc.test PONG irc.test :1\r\nPING :end\r\n", tt.assigned)
			if err != nil {
				t.Fatal(err)
			}

			got := readLine(t, reader)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func readLine(t *testing.T, reader *bufio.Reader) string {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(line)
}
