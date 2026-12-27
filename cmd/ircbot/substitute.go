package main

import (
	"regexp"
	"strings"
)

// HistorySize is how many recent messages can be corrected.
const HistorySize = 100

// MaxCorrectionSize keeps a correction within a single irc line.
const MaxCorrectionSize = 400

// Matches s/old/new/ with optional flags. Slashes are escaped as \/. The
// last slash is required, as "s/he/they" is ordinary text.
var substituteRegex = regexp.MustCompile(
	`^s/((?:\\.|[^/\\])+)/((?:\\.|[^/\\])*)/([gi]*)$`)

var unescaper = strings.NewReplacer(`\\`, `\`, `\/`, `/`)

// substitution is a parsed s/old/new/ command.
type substitution struct {
	pattern     *regexp.Regexp
	replacement string
	global      bool
}

// parseSubstitution returns nil if text is not a s/old/new/ command.
func parseSubstitution(text string) *substitution {
	match := substituteRegex.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return nil
	}

	prefix := ""
	if strings.Contains(match[3], "i") {
		prefix = "(?i)"
	}

	pattern, err := regexp.Compile(prefix + match[1])
	if err != nil {
		// Likely meant literally, e.g. s/:(/:)/
		literal := regexp.QuoteMeta(unescaper.Replace(match[1]))
		pattern = regexp.MustCompile(prefix + literal)
	}

	return &substitution{
		pattern:     pattern,
		replacement: unescaper.Replace(match[2]),
		global:      strings.Contains(match[3], "g"),
	}
}

// apply replaces the first match in text, or all of them if global.
func (s *substitution) apply(text string) string {
	if s.global {
		return s.pattern.ReplaceAllLiteralString(text, s.replacement)
	}

	loc := s.pattern.FindStringIndex(text)
	if loc == nil {
		return text
	}
	return text[:loc[0]] + s.replacement + text[loc[1]:]
}

type message struct {
	channel string
	nick    string
	text    string
}

// History holds recent messages, oldest first. It is not safe for concurrent
// use: the irc client runs message handlers one at a time.
type History struct {
	messages []message
}

func (h *History) add(channel, nick, text string) {
	h.messages = append(h.messages, message{channel, nick, text})
	if len(h.messages) > HistorySize {
		h.messages = h.messages[1:]
	}
}

// correct applies sub to the latest message of nick which it changes, and
// returns the new text. It returns an empty string if there is none.
func (h *History) correct(channel, nick string, sub *substitution) string {
	for i := len(h.messages) - 1; i >= 0; i-- {
		msg := &h.messages[i]
		if msg.channel != channel || msg.nick != nick {
			continue
		}

		text := sub.apply(msg.text)
		if text == msg.text {
			continue
		}

		// Stored so that corrections can be corrected as well.
		msg.text = truncate(text, MaxCorrectionSize)
		return msg.text
	}
	return ""
}

// truncate shortens str to at most size bytes, without splitting characters.
func truncate(str string, size int) string {
	if len(str) <= size {
		return str
	}
	return strings.ToValidUTF8(str[:size-3], "") + "..."
}
