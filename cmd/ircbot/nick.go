package main

import (
	"log"

	"github.com/fluffle/goirc/client"
)

// addNickHandler reclaims the configured nick when it was taken on connect,
// usually by our own dead session. The irc library pings the server every
// few minutes, so each PONG is a good time to retry.
func addNickHandler(c *client.Conn, conf *Config) {
	c.HandleFunc(client.PONG, func(conn *client.Conn, line *client.Line) {
		current := conn.Me().Nick
		if current == conf.Nick {
			return
		}
		log.Printf("Changing nick from %s to %s.\n", current, conf.Nick)
		conn.Nick(conf.Nick)
	})
}
