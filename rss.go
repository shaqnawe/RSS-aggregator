package main

import (
	"encoding/xml"
	"io"
	"net/http"
	"time"
)

// RSSFeed mirrors the XML shape of an RSS document so encoding/xml can
// unmarshal into it. The `xml:"..."` struct tags map each element name to a
// field — they must match the XML exactly (a typo silently yields empty data).
type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Language    string    `xml:"language"`
		Item        []RSSItem `xml:"item"` // repeated <item> elements -> slice
	} `xml:"channel"`
}

// RSSItem is a single entry within a feed's <channel>.
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"` // kept as a string; parsed later in scrapeFeed
}

// urlToFeed fetches an RSS feed over HTTP and parses it into an RSSFeed.
// It uses a client with a 10s timeout so a slow/hung server can't block forever.
func urlToFeed(url string) (RSSFeed, error) {
	httpClient := http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := httpClient.Get(url)
	if err != nil {
		return RSSFeed{}, err // on error, return the zero value + the error
	}
	defer resp.Body.Close() // always close the body to avoid leaking connections
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return RSSFeed{}, err
	}
	rssFeed := RSSFeed{}
	// Unmarshal needs a pointer so it can populate rssFeed in place.
	err = xml.Unmarshal(body, &rssFeed)
	if err != nil {
		return RSSFeed{}, err
	}
	return rssFeed, nil
}
