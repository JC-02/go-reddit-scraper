package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/JC-02/go-reddit-scraper/internal/models"
)

// RedditScraper handles fetching posts and comments from Reddit
type RedditScraper struct {
	userAgent  string
	httpClient *http.Client
	rateLimiter *time.Ticker
	mu         sync.Mutex
}

// NewRedditScraper creates a new Reddit scraper instance
func NewRedditScraper(userAgent string) *RedditScraper {
	return &RedditScraper{
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		rateLimiter: time.NewTicker(2 * time.Second), // Reddit rate limit: 1 request per 2 seconds
	}
}

// Close stops the rate limiter
func (s *RedditScraper) Close() {
	s.rateLimiter.Stop()
}

// redditResponse represents the JSON structure from Reddit API
type redditResponse struct {
	Data struct {
		Children []struct {
			Data json.RawMessage `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

// ScrapeSubreddit fetches posts from a specified subreddit
// Uses Reddit's JSON API (no auth required for public posts)
func (s *RedditScraper) ScrapeSubreddit(subreddit string, limit int) ([]models.RedditPost, error) {
	url := fmt.Sprintf("https://www.reddit.com/r/%s/hot.json?limit=%d", subreddit, limit)

	// Wait for rate limiter
	<-s.rateLimiter.C

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", s.userAgent)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch subreddit: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("reddit API returned status %d: %s", resp.StatusCode, string(body))
	}

	var redditResp redditResponse
	if err := json.NewDecoder(resp.Body).Decode(&redditResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var posts []models.RedditPost
	for _, child := range redditResp.Data.Children {
		var post struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Selftext    string  `json:"selftext"`
			Subreddit   string  `json:"subreddit"`
			Author      string  `json:"author"`
			Score       int     `json:"score"`
			NumComments int     `json:"num_comments"`
			CreatedUTC  float64 `json:"created_utc"`
			URL         string  `json:"url"`
			Permalink   string  `json:"permalink"`
		}

		if err := json.Unmarshal(child.Data, &post); err != nil {
			continue // Skip malformed posts
		}

		posts = append(posts, models.RedditPost{
			ID:          post.ID,
			Title:       post.Title,
			Selftext:    post.Selftext,
			Subreddit:   post.Subreddit,
			Author:      post.Author,
			Score:       post.Score,
			NumComments: post.NumComments,
			CreatedUTC:  post.CreatedUTC,
			URL:         post.URL,
			Permalink:   post.Permalink,
		})
	}

	return posts, nil
}

// FetchComments retrieves comments for a specific post
func (s *RedditScraper) FetchComments(permalink string, limit int) ([]models.RedditComment, error) {
	url := fmt.Sprintf("https://www.reddit.com%s.json?limit=%d", permalink, limit)

	// Wait for rate limiter
	<-s.rateLimiter.C

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", s.userAgent)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch comments: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("reddit API returned status %d", resp.StatusCode)
	}

	// Reddit returns an array: [post_data, comments_data]
	var responses []redditResponse
	if err := json.NewDecoder(resp.Body).Decode(&responses); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(responses) < 2 {
		return nil, fmt.Errorf("unexpected response structure")
	}

	var comments []models.RedditComment
	for _, child := range responses[1].Data.Children {
		var comment struct {
			ID         string  `json:"id"`
			Body       string  `json:"body"`
			Author     string  `json:"author"`
			Score      int     `json:"score"`
			CreatedUTC float64 `json:"created_utc"`
			ParentID   string  `json:"parent_id"`
		}

		if err := json.Unmarshal(child.Data, &comment); err != nil {
			continue // Skip malformed comments
		}

		// Skip deleted/removed comments
		if comment.Body == "[deleted]" || comment.Body == "[removed]" {
			continue
		}

		comments = append(comments, models.RedditComment{
			ID:         comment.ID,
			Body:       comment.Body,
			Author:     comment.Author,
			Score:      comment.Score,
			CreatedUTC: comment.CreatedUTC,
			ParentID:   comment.ParentID,
		})
	}

	return comments, nil
}

// ScrapeMultipleSubreddits concurrently scrapes multiple subreddits
func (s *RedditScraper) ScrapeMultipleSubreddits(subreddits []string, postsPerSubreddit int) ([]models.RedditPost, error) {
	var wg sync.WaitGroup
	resultsChan := make(chan []models.RedditPost, len(subreddits))
	errorsChan := make(chan error, len(subreddits))

	for _, subreddit := range subreddits {
		wg.Add(1)
		go func(sub string) {
			defer wg.Done()

			posts, err := s.ScrapeSubreddit(sub, postsPerSubreddit)
			if err != nil {
				errorsChan <- fmt.Errorf("failed to scrape r/%s: %w", sub, err)
				return
			}

			resultsChan <- posts
		}(subreddit)
	}

	wg.Wait()
	close(resultsChan)
	close(errorsChan)

	// Collect results
	var allPosts []models.RedditPost
	for posts := range resultsChan {
		allPosts = append(allPosts, posts...)
	}

	// Check for errors
	var errs []error
	for err := range errorsChan {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return allPosts, fmt.Errorf("encountered %d errors during scraping: %v", len(errs), errs[0])
	}

	return allPosts, nil
}
