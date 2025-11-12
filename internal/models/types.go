package models

import "time"

// Idea represents a generated story idea stored in the database
type Idea struct {
	ID               string    `json:"id"`
	Logline          string    `json:"logline"`
	SourceSubreddits []string  `json:"source_subreddits"`
	CreatedAt        time.Time `json:"created_at"`
	EmbeddingVector  string    `json:"embedding_vector"` // Serialized float array
}

// RedditPost represents a scraped Reddit post
type RedditPost struct {
	ID           string
	Title        string
	Selftext     string
	Subreddit    string
	Author       string
	Score        int
	NumComments  int
	CreatedUTC   float64
	URL          string
	Permalink    string
}

// RedditComment represents a scraped Reddit comment
type RedditComment struct {
	ID         string
	Body       string
	Author     string
	Score      int
	CreatedUTC float64
	ParentID   string
}

// DailyBriefing represents the summarized content from Reddit
type DailyBriefing struct {
	Date        time.Time
	Themes      []string
	KeyTopics   []string
	Summary     string
	PostCount   int
}

// IdeaCandidate represents a potential story idea before uniqueness filtering
type IdeaCandidate struct {
	Logline         string
	Embedding       []float64
	SimilarityScore float64 // Cosine similarity to closest existing idea
}
