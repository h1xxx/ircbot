package main

import (
	"crypto/tls"
	"log"
	"net"

	"github.com/emersion/go-sasl"
	"github.com/fluffle/goirc/client"
)

// Supported values of the auth config key.
const (
	AuthNone     = "none"
	AuthSASL     = "sasl"
	AuthNickServ = "nickserv"
)

const nickServ = "NickServ"

// newTLSConfig returns the TLS settings for the irc server connection.
func newTLSConfig(conf *Config) *tls.Config {
	host, _, err := net.SplitHostPort(conf.Server)
	if err != nil {
		// The port is optional.
		host = conf.Server
	}

	return &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: !conf.SSLVerify,
	}
}

// newSASLClient returns nil, which disables SASL, unless it is configured.
func newSASLClient(conf *Config) sasl.Client {
	if conf.Auth != AuthSASL {
		return nil
	}
	return sasl.NewPlainClient("", conf.Account, conf.Password)
}

// addAuthHandlers logs login results: the irc library is silent about them.
func addAuthHandlers(c *client.Conn, conf *Config) {
	switch conf.Auth {
	case AuthSASL:
		c.HandleFunc("903", logSASLSuccess)
		c.HandleFunc("904", logSASLFailure)
	case AuthNickServ:
		c.HandleFunc(client.NOTICE, logNickServ)
	}
}

func logSASLSuccess(conn *client.Conn, line *client.Line) {
	log.Println("SASL login successful.")
}

func logSASLFailure(conn *client.Conn, line *client.Line) {
	log.Println("SASL login failed:", line.Text())
}

func logNickServ(conn *client.Conn, line *client.Line) {
	if line.Nick == nickServ {
		log.Printf("%s: %s\n", nickServ, line.Text())
	}
}

// login runs once connected. SASL has already finished by then.
func login(conn *client.Conn, conf *Config) {
	switch conf.Auth {
	case AuthSASL:
		if !conn.HasCapability("sasl") {
			log.Println("Not logged in: server does not support SASL.")
		}
	case AuthNickServ:
		// The account is explicit as the current nick may be "hal_".
		conn.Privmsg(nickServ,
			"IDENTIFY "+conf.Account+" "+conf.Password)
	}
}
