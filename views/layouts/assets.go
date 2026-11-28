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
	cssContent  string
	cssVersion  string
	bootVersion string
)

func init() {
	b, err := os.ReadFile("static/css/styles.css")
	if err != nil {
		return
	}
	cssContent = string(b)
	cssVersion = hex.EncodeToString(fingerprint(b))

	// boot.js lives under /public, which is cached for a week. The query string
	// is what makes a deploy reach returning visitors before that expires.
	if js, err := os.ReadFile("public/js/boot.js"); err == nil {
		bootVersion = hex.EncodeToString(fingerprint(js))
	}
}

func fingerprint(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:4]
}
