package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gator/internal/database"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	fmt.Printf("Fetching feed: %s\n", feed.Name)

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, item := range rssFeed.Channel.Item {

		publishedTime, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			publishedTime, err = time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				publishedTime = time.Now()
			}
		}

		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: sql.NullTime{Time: publishedTime, Valid: true},
			FeedID:      feed.ID,
		})

		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok {
				if pqErr.Code == "23505" {
					continue
				}
			}
			fmt.Println(strings.Repeat("-", 40))
			fmt.Println(err)
		}
	}

	return nil
}