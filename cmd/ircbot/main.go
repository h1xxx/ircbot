package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/fluffle/goirc/client"
)

const ConfigPath = "/etc/ircbot.conf"

// Regex to find URLs in a chat message.
var urlRegex = regexp.MustCompile(`(?i)\b(https?://[^\s]+)\b`)

func main() {
	conf, err := loadConfig(ConfigPath)
	if err != nil {
		log.Fatalf("Config error: %s\n", err.Error())
	}

	cfg := client.NewConfig(conf.Nick)
	cfg.Server = conf.Server
	cfg.NewNick = func(n string) string { return n + "_" }
	cfg.Me.Ident = conf.Ident
	cfg.Me.Name = "Go URL Snatcher"

	cfg.SSL = conf.SSL
	cfg.SSLConfig = newTLSConfig(conf)
	cfg.Sasl = newSASLClient(conf)

	c := client.Client(cfg)
	addAuthHandlers(c, conf)
	addNickHandler(c, conf)

	// Event: When connected, log in and join the channel.
	c.HandleFunc(client.CONNECTED, func(conn *client.Conn, line *client.Line) {
		log.Println("Connected to server! Joining channel:", conf.Channel)
		login(conn, conf)
		conn.Join(conf.Channel)
	})

	// Event: When disconnected, wake up the reconnect loop.
	disconnected := make(chan bool)
	c.HandleFunc(client.DISCONNECTED, func(conn *client.Conn, line *client.Line) {
		log.Println("Disconnected from server.")
		disconnected <- true
	})

	history := &History{}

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

		// Correct an earlier message with s/old/new/.
		sub := parseSubstitution(message)
		if sub != nil {
			text := history.correct(target, line.Nick, sub)
			if text != "" {
				conn.Privmsg(target, line.Nick+" meant: "+text)
			}
			return
		}
		history.add(target, line.Nick, message)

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

	// Stay connected: network outages and IP changes drop the connection.
	for {
		// The client overwrites these with what the server assigned, e.g.
		// "hal_" if a dead session still holds the nick, or "~linkbot".
		cfg.Me.Nick = conf.Nick
		cfg.Me.Ident = conf.Ident

		err := c.Connect()
		if err != nil {
			log.Printf("Connection error: %s\n", err.Error())
		} else {
			<-disconnected
		}

		log.Printf("Reconnecting in %s.\n", conf.ReconnectDelay)
		time.Sleep(conf.ReconnectDelay)
	}
}

// fetchURLInfo downloads the HTML and extracts the Title and Description.
func fetchURLInfo(urlStr string) string {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return ""
	}

	// Critical for youtube: masquerade as the TwitterBot. JS-heavy sites
	// like YouTube will serve a clean, non-JavaScript page with OpenGraph
	// metadata when they see this.
	req.Header.Set("User-Agent", "Twitterbot/1.0")

	res, err := httpClient.Do(req)
	if err != nil {
		log.Printf("Fetch error: %s\n", err.Error())
		return ""
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return ""
	}

	// Parse the HTML document using goquery. Titles are near the top, so a
	// truncated page is still useful.
	body := io.LimitReader(res.Body, MaxPageSize)
	doc, err := goquery.NewDocumentFromReader(body)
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
		description = truncate(description, 350)
		output += fmt.Sprintf(" | \x02[Desc]\x0F %s", description)
	}

	return output
}

// cleanWhitespace removes linebreaks, tabs, and double-spaces
func cleanWhitespace(str string) string {
	return strings.Join(strings.Fields(str), " ")
}
