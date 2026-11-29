package layouts_test

import (
	"regexp"
	"strings"
	"testing"
)

// A leading "//" makes Alpine compile a handler as an expression instead of a
// statement block, so it throws and never runs. public/js/alpine-3.15.12.min.js
// only wraps values that start with `if (...)` or `let`/`const`.
var eventHandler = regexp.MustCompile(`(?s)\s(?:@|x-on:)[a-zA-Z.:-]+="([^"]*)"`)

func TestEventHandlersDoNotStartWithComment(t *testing.T) {
	html := renderHome(t)
	handlers := eventHandler.FindAllStringSubmatch(html, -1)
	if len(handlers) == 0 {
		t.Fatal("no event handlers found; the scan is not reading the page")
	}
	for _, handler := range handlers {
		if value := strings.TrimSpace(handler[1]); strings.HasPrefix(value, "//") {
			t.Errorf("handler is compiled as an expression and never runs: %q", value)
		}
	}
}
