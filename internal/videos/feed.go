package videos

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Video struct {
	ID          string
	Title       string
	Description string
	Published   time.Time
	Thumbnail   string
}

const (
	feedURL = "https://www.youtube.com/feeds/videos.xml?channel_id="
	ttl     = time.Hour
)

type atomFeed struct {
	// XMLName makes the decoder reject anything that is not a feed, so an HTML
	// error page or consent wall surfaces as an error instead of zero videos.
	XMLName xml.Name    `xml:"feed"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	VideoID   string `xml:"videoId"`
	Title     string `xml:"title"`
	Published string `xml:"published"`
	Group     struct {
		Thumbnail struct {
			URL string `xml:"url,attr"`
		} `xml:"thumbnail"`
		Description string `xml:"description"`
	} `xml:"group"`
}

// Parse skips entries without a video id, so a malformed entry cannot produce
// a card that plays nothing.
func Parse(r io.Reader) ([]Video, error) {
	var feed atomFeed
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode feed: %w", err)
	}
	out := make([]Video, 0, len(feed.Entries))
	for _, e := range feed.Entries {
		if e.VideoID == "" {
			continue
		}
		published, err := time.Parse(time.RFC3339, e.Published)
		if err != nil {
			published = time.Time{}
		}
		out = append(out, Video{
			ID:          e.VideoID,
			Title:       e.Title,
			Description: e.Group.Description,
			Published:   published,
			Thumbnail:   e.Group.Thumbnail.URL,
		})
	}
	return out, nil
}

var (
	mu       sync.Mutex
	cached   []Video
	cachedAt time.Time
)

var moduleRe = regexp.MustCompile(`(?i)^m[oó]dulo\s+(\d+)`)

// moduleNumber returns 0 for a title that is not a numbered module.
func moduleNumber(title string) int {
	m := moduleRe.FindStringSubmatch(title)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0
	}
	return n
}

// CourseOrder exists because publication date cannot order this channel. It
// uploaded modules 1 to 3 after module 4, and 1 to 3 in reverse.
func CourseOrder(items []Video) []Video {
	out := make([]Video, len(items))
	copy(out, items)

	sort.SliceStable(out, func(i, j int) bool {
		a, b := moduleNumber(out[i].Title), moduleNumber(out[j].Title)
		switch {
		case a > 0 && b > 0:
			return a < b
		case a > 0:
			return true
		case b > 0:
			return false
		default:
			return out[i].Published.After(out[j].Published)
		}
	})
	return out
}

// Fetches at most once an hour and serves the last good result when upstream
// fails, so a YouTube outage never empties the page.
func Recent(ctx context.Context, channelID string) ([]Video, error) {
	mu.Lock()
	defer mu.Unlock()

	if len(cached) > 0 && time.Since(cachedAt) < ttl {
		return cached, nil
	}
	fresh, err := fetch(ctx, channelID)
	if err != nil {
		if len(cached) > 0 {
			return cached, nil
		}
		return nil, err
	}
	cached, cachedAt = fresh, time.Now()
	return fresh, nil
}

func fetch(ctx context.Context, channelID string) ([]Video, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL+channelID, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch feed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch feed: status %d", resp.StatusCode)
	}
	return Parse(resp.Body)
}
