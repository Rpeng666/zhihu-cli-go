package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"zhihu-cli-go/internal/model"
	"zhihu-cli-go/internal/paginate"
)

// WriteAnswer posts an answer to a question. content should be HTML (e.g. "<p>text</p>").
func (c *Client) WriteAnswer(_ context.Context, questionID int64, content string) (map[string]any, error) {
	if !strings.HasPrefix(strings.TrimSpace(content), "<") {
		content = "<p>" + content + "</p>"
	}
	body := map[string]any{
		"content":   content,
		"anonymity": "default",
		"reward_setting": map[string]any{
			"can_reward": false,
		},
	}
	var result map[string]any
	return result, c.postWithHeader(
		apiV4(fmt.Sprintf("/questions/%d/answers", questionID)),
		body, &result,
		map[string]string{"x-requested-with": "fetch"},
	)
}

// GetCollectionItems returns the answers/articles in a favorites folder.
// The API wraps each item in a "content" envelope: {"content": {"type": "answer", ...}}.
func (c *Client) GetCollectionItems(_ context.Context, collectionID int64, offset, limit int) ([]model.CollectionItem, bool, error) {
	url := buildURL(apiV4(fmt.Sprintf("/collections/%d/items", collectionID)), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
	})
	var raw struct {
		Data []struct {
			Content json.RawMessage `json:"content"`
		} `json:"data"`
		Paging model.Paging `json:"paging"`
	}
	if err := c.get(url, &raw); err != nil {
		return nil, false, err
	}
	result := make([]model.CollectionItem, 0, len(raw.Data))
	for _, d := range raw.Data {
		var typeProbe struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(d.Content, &typeProbe) != nil {
			continue
		}
		item := model.CollectionItem{Type: typeProbe.Type}
		switch typeProbe.Type {
		case "answer":
			var a model.Answer
			if json.Unmarshal(d.Content, &a) == nil {
				item.Answer = &a
			}
		case "article":
			var ar model.Article
			if json.Unmarshal(d.Content, &ar) == nil {
				item.Article = &ar
			}
		}
		result = append(result, item)
	}
	return result, raw.Paging.IsEnd, nil
}

// AllQuestionAnswers fetches every answer for a question using the paginator.
func (c *Client) AllQuestionAnswers(ctx context.Context, questionID int64, sortBy string) ([]model.Answer, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.Answer, bool, error) {
		return c.GetQuestionAnswers(ctx, questionID, offset, limit, sortBy)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllUserAnswers fetches every answer by a user.
func (c *Client) AllUserAnswers(ctx context.Context, urlToken, sortBy string) ([]model.Answer, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.Answer, bool, error) {
		return c.GetUserAnswers(ctx, urlToken, offset, limit, sortBy)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllUserArticles fetches every article by a user.
func (c *Client) AllUserArticles(ctx context.Context, urlToken string) ([]model.Article, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.Article, bool, error) {
		return c.GetUserArticles(ctx, urlToken, offset, limit)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllFollowers fetches the complete followers list.
func (c *Client) AllFollowers(ctx context.Context, urlToken string) ([]model.User, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.User, bool, error) {
		return c.GetFollowers(ctx, urlToken, offset, limit)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllFollowing fetches the complete following list.
func (c *Client) AllFollowing(ctx context.Context, urlToken string) ([]model.User, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.User, bool, error) {
		return c.GetFollowing(ctx, urlToken, offset, limit)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllCollections fetches every favorites folder of the authenticated user.
func (c *Client) AllCollections(ctx context.Context) ([]model.Collection, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.Collection, bool, error) {
		return c.GetCollections(ctx, offset, limit)
	}
	return paginate.All(ctx, fetch, 20, 0)
}

// AllCollectionItems fetches every item inside a favorites folder.
func (c *Client) AllCollectionItems(ctx context.Context, collectionID int64) ([]model.CollectionItem, error) {
	fetch := func(ctx context.Context, offset, limit int) ([]model.CollectionItem, bool, error) {
		return c.GetCollectionItems(ctx, collectionID, offset, limit)
	}
	return paginate.All(ctx, fetch, 20, 0)
}
