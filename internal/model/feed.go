package model

import "encoding/json"

// FeedTarget holds the union of possible feed item targets.
// Only one field will be non-nil after unmarshaling.
type FeedTarget struct {
	Answer   *Answer
	Article  *Article
	Question *Question
	Pin      *Pin
}

// FeedItemRaw is the raw wire format before type-dispatch.
type FeedItemRaw struct {
	Type      string          `json:"type"`
	Target    json.RawMessage `json:"target"`
	CreatedAt int64           `json:"created_time"`
}

// SearchResult wraps a single search hit with its type tag.
type SearchResult struct {
	Type   string          `json:"type"`
	Object json.RawMessage `json:"object"`

	// Decoded variants — only one is set
	Answer   *Answer
	Article  *Article
	Question *Question
	User     *User
}
