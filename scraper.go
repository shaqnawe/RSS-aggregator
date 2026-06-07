package main

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shaqnawe/rssagg/internal/database"
)

// startScraping runs forever, fetching feeds on a fixed interval. It's meant to
// be launched in its own goroutine (see main). On each tick it grabs the next
// `concurrency` feeds that are due, then scrapes them in parallel.
//
//   - concurrency: how many feeds to fetch per cycle (also the goroutine count)
//   - timeBetweenRequests: how long to wait between cycles
func startScraping(db *database.Queries, concurrency int, timeBetweenRequests time.Duration) {
	log.Printf("Scraping on %v goroutines every %s duration", concurrency, timeBetweenRequests)
	// A Ticker fires on its channel (ticker.C) every interval.
	ticker := time.NewTicker(timeBetweenRequests)
	// Unusual-looking loop: no init, no condition, and the post statement is
	// `<-ticker.C`. The body runs once immediately, then each later iteration
	// blocks on the ticker channel — i.e. "run now, then every interval".
	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(
			context.Background(),
			int32(concurrency), // SQL LIMIT expects int32
		)
		if err != nil {
			log.Println("Error fetching feeds:", err)
			continue
		}
		// A WaitGroup lets us wait for all the per-feed goroutines to finish
		// before starting the next cycle.
		wg := sync.WaitGroup{}
		for _, feed := range feeds {
			wg.Add(1)                    // register one goroutine
			go scrapeFeed(db, &wg, feed) // scrape this feed concurrently
		}
		wg.Wait() // block until every scrapeFeed has called wg.Done()
	}
}

// scrapeFeed fetches one feed and stores any new posts. It runs as a goroutine,
// so it takes the WaitGroup and signals completion via defer wg.Done().
func scrapeFeed(db *database.Queries, wg *sync.WaitGroup, feed database.Feed) {
	defer wg.Done() // runs no matter how this function returns

	// Mark fetched first so this feed moves to the back of the queue even if
	// the HTTP fetch below fails (prevents a broken feed from blocking others).
	err := db.MarkFeedAsFetched(context.Background(), feed.ID)
	if err != nil {
		log.Printf("Error marking feed as fetched for feed %s: %v", feed.ID, err)
		return
	}
	rssFeed, err := urlToFeed(feed.Url)
	if err != nil {
		log.Printf("Error fetching RSS feed for feed %s: %v", feed.ID, err)
		return
	}
	for _, item := range rssFeed.Channel.Item {
		// Map an optional description to a nullable DB column: empty -> NULL.
		description := sql.NullString{}
		if item.Description != "" {
			description.String = item.Description
			description.Valid = true
		}
		// RSS dates use RFC1123Z (e.g. "Mon, 02 Jan 2006 15:04:05 -0700").
		pubAt, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			log.Printf("Error parsing publication date for item %s in feed %s: %v", item.Title, feed.ID, err)
			continue
		}

		publishedAt := sql.NullTime{Time: pubAt, Valid: true}
		_, err = db.CreatePost(context.Background(),
			database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				FeedID:      feed.ID,
				Title:       item.Title,
				Url:         item.Link,
				Description: description,
				PublishedAt: publishedAt,
			})
		if err != nil {
			// The posts.url column is UNIQUE, so re-seeing a post we already
			// stored is expected and harmless — skip it quietly.
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Error creating post for item %s in feed %s: %v", item.Title, feed.ID, err)
			continue
		}
	}
	log.Printf("Successfully fetched feed %s, %v posts found", feed.Name, len(rssFeed.Channel.Item))
}
