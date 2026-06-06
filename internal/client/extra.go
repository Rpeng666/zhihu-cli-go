package client

import (
	"context"
	"fmt"
	"strings"

	"zhihu-cli-go/internal/model"
	"zhihu-cli-go/internal/paginate"
)

// WriteAnswer posts an answer to a question. content should be HTML (e.g. "<p>text</p>").
func (c *Client) WriteAnswer(_ context.Context, questionID int64, content string) (map[string]any, error) {
	// Wrap plain text in a paragraph tag if it doesn't look like HTML already.
	if !strings.HasPrefix(strings.TrimSpace(content), "<") {
		content = "<p>" + content + "</p>"
	}
	body := map[string]any{
		"content": content,
	}
	var result map[string]any
	return result, c.post(apiV4(fmt.Sprintf("/questions/%d/answers", questionID)), body, &result)
}

// GetCollectionItems returns the answers/articles in a favorites folder.
func (c *Client) GetCollectionItems(_ context.Context, collectionID int64, offset, limit int) ([]model.CollectionItem, bool, error) {
	url := buildURL(apiV4(fmt.Sprintf("/collections/%d/items", collectionID)), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.CollectionItem]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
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
