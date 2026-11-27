package videos

import (
	"strings"
	"testing"
)

// Trimmed from a real https://www.youtube.com/feeds/videos.xml response. The
// namespace prefixes are the point: the parser matches on local names only.
const fixture = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
 <title>A-linea Academy - Ortodoncia Invisible</title>
 <entry>
  <id>yt:video:ech3QjSXdww</id>
  <yt:videoId>ech3QjSXdww</yt:videoId>
  <title>Modulo 9: Finalización y Contención</title>
  <published>2026-11-16T13:48:41+00:00</published>
  <media:group>
   <media:title>Modulo 9: Finalización y Contención</media:title>
   <media:thumbnail url="https://i2.ytimg.com/vi/ech3QjSXdww/hqdefault.jpg" width="480" height="360"/>
   <media:description>Revisaremos el termino del tratamiento y su contención</media:description>
  </media:group>
 </entry>
 <entry>
  <yt:videoId>7Gc14fWPjH0</yt:videoId>
  <title>Modulo 8: Refinamiento</title>
  <published>2026-11-11T10:07:54+00:00</published>
  <media:group>
   <media:thumbnail url="https://i4.ytimg.com/vi/7Gc14fWPjH0/hqdefault.jpg" width="480" height="360"/>
   <media:description>Refinamiento del caso</media:description>
  </media:group>
 </entry>
 <entry>
  <title>Entrada sin video</title>
  <published>2026-11-10T10:00:00+00:00</published>
 </entry>
</feed>`

func TestParse(t *testing.T) {
	got, err := Parse(strings.NewReader(fixture))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d videos, want 2 (entry without videoId must be skipped)", len(got))
	}

	first := got[0]
	if first.ID != "ech3QjSXdww" {
		t.Errorf("ID = %q, want ech3QjSXdww", first.ID)
	}
	if first.Title != "Modulo 9: Finalización y Contención" {
		t.Errorf("Title = %q", first.Title)
	}
	if first.Description != "Revisaremos el termino del tratamiento y su contención" {
		t.Errorf("Description = %q", first.Description)
	}
	if first.Thumbnail != "https://i2.ytimg.com/vi/ech3QjSXdww/hqdefault.jpg" {
		t.Errorf("Thumbnail = %q", first.Thumbnail)
	}
	if first.Published.Year() != 2026 || first.Published.Month() != 11 || first.Published.Day() != 16 {
		t.Errorf("Published = %v, want 2026-11-16", first.Published)
	}
}

func TestParseRejectsNonFeed(t *testing.T) {
	if _, err := Parse(strings.NewReader("<html><body>nope</body></html>")); err == nil {
		t.Fatal("want error for non-feed input, got nil")
	}
}
