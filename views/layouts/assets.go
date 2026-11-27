package layouts

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// The generated stylesheet is fingerprinted and inlined at startup. Inlining
// removes the one render-blocking round trip from the critical path; the file
// is a build artifact, so reading it once at boot is enough.
var (
	cssContent string
	cssVersion string
)

func init() {
	b, err := os.ReadFile("static/css/styles.css")
	if err != nil {
		return
	}
	cssContent = string(b)
	sum := sha256.Sum256(b)
	cssVersion = hex.EncodeToString(sum[:4])
}
