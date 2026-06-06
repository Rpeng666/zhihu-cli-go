package client

import (
	"context"
	"encoding/json"
	"fmt"

	"zhihu-cli-go/internal/model"
)

// FeedDecoded is a feed item with its target decoded into a concrete type.
type FeedDecoded struct {
	Type      string
	CreatedAt int64
	Answer    *model.Answer
	Article   *model.Article
	Question  *model.Question
	Pin       *model.Pin
}

// GetFeedDecoded returns feed items with targets decoded by type.
func (c *Client) GetFeedDecoded(ctx context.Context, offset, limit int) ([]FeedDecoded, bool, error) {
	url := buildURL(apiV3("/feed/topstory/recommend"), map[string]string{
		"page_number": "1",
		"limit":       fmt.Sprint(limit),
		"action":      "down",
	})
	var resp struct {
		Data []struct {
			Type      string          `json:"type"`
			Target    json.RawMessage `json:"target"`
			CreatedAt int64           `json:"created_time"`
		} `json:"data"`
		Paging model.Paging `json:"paging"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, false, err
	}

	result := make([]FeedDecoded, 0, len(resp.Data))
	for _, item := range resp.Data {
		itemType := item.Type
		rawTarget := item.Target

		// Unwrap "feed" envelope — real type is inside target.type
		if itemType == "feed" {
			var wrapper struct {
				Type   string          `json:"type"`
				Target json.RawMessage `json:"target"`
			}
			if json.Unmarshal(rawTarget, &wrapper) == nil && wrapper.Type != "" {
				itemType = wrapper.Type
				if wrapper.Target != nil {
					rawTarget = wrapper.Target
				}
			}
		}

		d := FeedDecoded{Type: itemType, CreatedAt: item.CreatedAt}
		switch itemType {
		case "answer":
			var a model.Answer
			if json.Unmarshal(rawTarget, &a) == nil {
				d.Answer = &a
			}
		case "article":
			var ar model.Article
			if json.Unmarshal(rawTarget, &ar) == nil {
				d.Article = &ar
			}
		case "question":
			var q model.Question
			if json.Unmarshal(rawTarget, &q) == nil {
				d.Question = &q
			}
		case "pin":
			var p model.Pin
			if json.Unmarshal(rawTarget, &p) == nil {
				d.Pin = &p
			}
		}
		result = append(result, d)
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, resp.Paging.IsEnd, nil
}

// SearchDecoded is a search result with its object decoded.
type SearchDecoded struct {
	Type     string
	Answer   *model.Answer
	Article  *model.Article
	Question *model.Question
	User     *model.User
}

// SearchDecoded queries Zhihu and returns type-dispatched results.
func (c *Client) SearchDecoded(ctx context.Context, keyword, searchType string, offset, limit int) ([]SearchDecoded, bool, error) {
	url := buildURL(apiV4("/search_v3"), map[string]string{
		"gk_version":      "gz-gaokao",
		"t":               searchType,
		"q":               keyword,
		"correction":      "1",
		"offset":          fmt.Sprint(offset),
		"limit":           fmt.Sprint(limit),
		"filter_fields":   "lc_idx",
		"lc_idx":          "0",
		"show_all_topics": "0",
		"search_source":   "Normal",
	})
	var resp struct {
		Data []struct {
			Type   string          `json:"type"`
			Object json.RawMessage `json:"object"`
		} `json:"data"`
		Paging model.Paging `json:"paging"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, false, err
	}

	result := make([]SearchDecoded, 0, len(resp.Data))
	for _, item := range resp.Data {
		// The API wraps results in a "search_result" envelope with the real
		// object under the "object" key. Unwrap one level if needed.
		itemType := item.Type
		rawObj := item.Object
		if itemType == "search_result" || itemType == "hot_timing" {
			var wrapper struct {
				Type   string          `json:"type"`
				Object json.RawMessage `json:"object"`
			}
			if json.Unmarshal(rawObj, &wrapper) == nil && wrapper.Type != "" {
				itemType = wrapper.Type
				if wrapper.Object != nil {
					rawObj = wrapper.Object
				} else {
					rawObj = item.Object
				}
			}
		}

		d := SearchDecoded{Type: itemType}
		switch itemType {
		case "answer":
			var a model.Answer
			if json.Unmarshal(rawObj, &a) == nil {
				d.Answer = &a
			}
		case "article":
			var ar model.Article
			if json.Unmarshal(rawObj, &ar) == nil {
				d.Article = &ar
			}
		case "question":
			var q model.Question
			if json.Unmarshal(rawObj, &q) == nil {
				d.Question = &q
			}
		case "people":
			var u model.User
			if json.Unmarshal(rawObj, &u) == nil {
				d.User = &u
			}
		}
		if d.Answer != nil || d.Article != nil || d.Question != nil || d.User != nil {
			result = append(result, d)
		}
	}
	return result, resp.Paging.IsEnd, nil
}
