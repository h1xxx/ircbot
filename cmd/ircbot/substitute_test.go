package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestSubstitution(t *testing.T) {
	tests := []struct {
		name    string
		command string
		text    string
		want    string
	}{
		{"first only", "s/a/b/", "a a", "b a"},
		{"global", "s/a/b/g", "a a", "b b"},
		{"ignore case", "s/HELLO/bye/i", "Hello", "bye"},
		{"both flags", "s/A/b/gi", "a A", "b b"},
		{"delete", "s/ foo//", "a foo", "a"},
		{"regex", "s/c.t$/dog/", "cut cat", "cut dog"},
		{"no match", "s/x/y/", "abc", "abc"},
		{"escaped slash", `s/a\/b/c\/d/`, "a/b", "c/d"},
		{"invalid regex is literal", "s/:(/:)/", "hi :(", "hi :)"},
		{"dollar is literal", "s/one/$1/", "one", "$1"},
		{"surrounding space", " s/a/b/ ", "a", "b"},
		{"unicode", "s/ä/ö/", "bär", "bör"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub := parseSubstitution(tt.command)
			if sub == nil {
				t.Fatal("not parsed as a command")
			}
			got := sub.apply(tt.text)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseSubstitutionRejects(t *testing.T) {
	tests := []string{
		"", "hello", "s/he", "s/he/they", "s//x/", "s/a/b/x",
		"s/a/b/c/", "use s/a/b/", "https://a.test/s/a/b/",
	}

	for _, text := range tests {
		t.Run(text, func(t *testing.T) {
			if parseSubstitution(text) != nil {
				t.Error("parsed as a command")
			}
		})
	}
}

func TestHistoryCorrect(t *testing.T) {
	tests := []struct {
		name    string
		nick    string
		command string
		want    string
	}{
		{"latest message", "alice", "s/tea/milk/", "more milk"},
		{"older message", "alice", "s/like/love/", "i love tea"},
		{"other nick", "bob", "s/tea/milk/", ""},
		{"other channel", "alice", "s/secret/x/", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &History{}
			h.add("#a", "alice", "i like tea")
			h.add("#a", "alice", "more tea")
			h.add("#a", "bob", "coffee")
			h.add("#b", "alice", "secret")

			got := h.correct("#a", tt.nick, parseSubstitution(tt.command))
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHistoryCorrectTwice(t *testing.T) {
	h := &History{}
	h.add("#a", "alice", "one")
	h.correct("#a", "alice", parseSubstitution("s/one/two/"))

	got := h.correct("#a", "alice", parseSubstitution("s/two/three/"))
	if got != "three" {
		t.Errorf("got %q, want %q", got, "three")
	}
}

func TestHistoryLimits(t *testing.T) {
	h := &History{}
	for i := range HistorySize + 10 {
		h.add("#a", "alice", fmt.Sprintf("message %d", i))
	}
	if len(h.messages) != HistorySize {
		t.Errorf("got %d messages, want %d", len(h.messages), HistorySize)
	}

	// A global replacement can grow a message far beyond an irc line.
	long := "s/./" + strings.Repeat("x", 300) + "/g"
	got := h.correct("#a", "alice", parseSubstitution(long))
	if len(got) != MaxCorrectionSize {
		t.Errorf("got %d bytes, want %d", len(got), MaxCorrectionSize)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		str  string
		size int
		want string
	}{
		{"hello", 5, "hello"},
		{"hello!", 5, "he..."},
		{"äääää", 6, "ä..."},
	}

	for _, tt := range tests {
		t.Run(tt.str, func(t *testing.T) {
			got := truncate(tt.str, tt.size)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
