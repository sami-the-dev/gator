package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	conf "github.com/sami-the-dev/gator/internal/config"
	"github.com/sami-the-dev/gator/internal/database"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func CleanFeed(feed *RSSFeed) {
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, _ := range feed.Channel.Item {
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
	}

}

func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedUrl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var responseData RSSFeed
	err = xml.Unmarshal(bodyBytes, &responseData)
	CleanFeed(&responseData)

	return &responseData, nil
}
func ScrapeFeeds(s *conf.State) error {
	NextFeedToFetch, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	fetch_err := s.Db.MarkFeedFetched(context.Background(), NextFeedToFetch.ID)

	if fetch_err != nil {
		return fetch_err
	}

	fetchedFeed, err := FetchFeed(context.Background(), NextFeedToFetch.Url)
	if err != nil {
		return err
	}

	for _, item := range fetchedFeed.Channel.Item {
		t, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			return err
		}
		payload := database.CreatePostParams{
			ID:          uuid.New(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			FeedID:      NextFeedToFetch.ID,
			PublishedAt: t,
		}
		_, error := s.Db.CreatePost(context.Background(), payload)

		if error != nil {
			return err
		}

	}

	return nil
}
