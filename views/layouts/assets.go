package layouts

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// cssVersion fingerprints the generated stylesheet at startup so the
// long-lived /static cache is busted whenever the CSS changes.
var cssVersion = func() string {
	b, err := os.ReadFile("static/css/styles.css")
	if err != nil {
		return "0"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:4])
}()
