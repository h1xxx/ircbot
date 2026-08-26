package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/fluffle/goirc/client"
)

const (
	Server = "linuxconsole.net:6697"
	Channel = "#console"
	Nick    = "hal"
)

// Regex to find URLs in a chat message.
var urlRegex = regexp.MustCompile(`(?i)\b(https?://[^\s]+)\b`)

func main() {
	cfg := client.NewConfig(Nick)
	cfg.Server = Server
	cfg.NewNick = func(n string) string { return n + "_" }
	cfg.Me.Ident = "linkbot"
	cfg.Me.Name = "Go URL Snatcher"

	// Enable SSL for secure connections. Remove if using port 6667.
	cfg.SSL = true
	cfg.SSLConfig = &tls.Config{InsecureSkipVerify: true}

	c := client.Client(cfg)

	// Event: When connected, join the channel.
	c.HandleFunc(client.CONNECTED, func(conn *client.Conn, line *client.Line) {
		log.Println("Connected to server! Joining channel:", Channel)
		conn.Join(Channel)
	})

	// Event: When disconnected, try to reconnect.
	quit := make(chan bool)
	c.HandleFunc(client.DISCONNECTED, func(conn *client.Conn, line *client.Line) {
		log.Println("Disconnected from server.")
		quit <- true
	})

	// Event: Listen for messages in the channel.
	c.HandleFunc(client.PRIVMSG, func(conn *client.Conn, line *client.Line) {
		// The channel or user the message was sent to.
		target := line.Args[0]
		// The actual chat message.
		message := line.Args[1]

		// Only respond in channels (prevent PM spam loops).
		if !strings.HasPrefix(target, "#") {
			return
		}

		// Find all URLs in the message.
		urls := urlRegex.FindAllString(message, -1)
		for _, u := range urls {
			// Spawn a goroutine so the bot doesn't freeze while
			// fetching the webpage.
			go func(url string) {
				info := fetchURLInfo(url)
				if info != "" {
					// Send the result back to the channel
					conn.Privmsg(target, info)
				}
			}(u)
		}
	})

	// Connect to the server.
	err := c.Connect()
	if err != nil {
		log.Fatalf("Connection error: %s\n", err.Error())
	}

	// Keep the program running until disconnected.
	<-quit
}

// fetchURLInfo downloads the HTML and extracts the Title and Description.
func fetchURLInfo(urlStr string) string {
	// Use a custom HTTP client with a 5-second timeout (prevent bot hanging)
	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return ""
	}

	// Critical for youtube: masquerade as the TwitterBot. JS-heavy sites
	// like YouTube will serve a clean, non-JavaScript page with OpenGraph
	// metadata when they see this.
	req.Header.Set("User-Agent", "Twitterbot/1.0")

	res, err := httpClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		return ""
	}
	defer res.Body.Close()

	// Parse the HTML document using goquery.
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return ""
	}

	// Extract Title
	title := doc.Find("title").First().Text()

	// Extract Description (try standard meta, then try OpenGraph meta).
	description, exists := doc.Find("meta[name='description']").Attr("content")
	if !exists || description == "" {
		description, _ = doc.Find("meta[property='og:description']").Attr("content")
	}

	// Clean up whitespace (IRC will disconnect bots that send raw Newlines).
	title = cleanWhitespace(title)
	description = cleanWhitespace(description)

	// Don't output anything if there's no title.
	if title == "" {
		return ""
	}

	// Format the output string
	// \x02 is Bold, \x0F resets formatting.
	output := fmt.Sprintf("\x02[Title]\x0F %s", title)

	if description != "" {
		// Truncate description to prevent IRC flooding.
		if len(description) > 350 {
			description = description[:347] + "..."
		}
		output += fmt.Sprintf(" | \x02[Desc]\x0F %s", description)
	}

	return output
}

// cleanWhitespace removes linebreaks, tabs, and double-spaces
func cleanWhitespace(str string) string {
	return strings.Join(strings.Fields(str), " ")
}
