package layouts_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"codeberg.org/ligeros/clinicatorrealba/internal/model"
	"codeberg.org/ligeros/clinicatorrealba/views/layouts"
	"codeberg.org/ligeros/clinicatorrealba/views/pages"
)

var (
	scriptTag     = regexp.MustCompile(`(?is)<script\b[^>]*>`)
	inlineHandler = regexp.MustCompile(`(?is)\son[a-z]{3,}\s*=\s*"`)
)

// The CSP omits 'unsafe-inline' for scripts, so an inline <script> or an on*=
// handler anywhere in the component tree silently stops working in a browser
// while still rendering fine here. These assertions are what catches that
// before deploy. The theme script and the Navbar toggle were moved out to
// public/js/boot.js for this reason.
func TestRenderedPageUsesNoInlineScripts(t *testing.T) {
	html := renderHome(t)

	for _, tag := range scriptTag.FindAllString(html, -1) {
		lower := strings.ToLower(tag)
		// JSON-LD is a data block, not executable, so CSP does not apply to it.
		if strings.Contains(lower, "src=") || strings.Contains(lower, `type="application/ld+json"`) {
			continue
		}
		t.Errorf("inline <script> is blocked by script-src 'self': %s", tag)
	}
}

func TestRenderedPageUsesNoInlineEventHandlers(t *testing.T) {
	for _, match := range inlineHandler.FindAllString(renderHome(t), -1) {
		t.Errorf("inline event handler is blocked by the CSP: %s", match)
	}
}

func renderHome(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	page := layouts.BaseLayout(pages.HomePage(model.GetHomeData()), model.HomeMeta())
	if err := page.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render home page: %v", err)
	}
	return buf.String()
}
