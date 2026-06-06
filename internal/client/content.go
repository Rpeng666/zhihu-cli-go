package client

import (
	"context"
	"encoding/json"
	"fmt"

	"zhihu-cli-go/internal/model"
)

// GetMe returns the authenticated user's profile.
func (c *Client) GetMe(_ context.Context) (*model.User, error) {
	var u model.User
	return &u, c.get(apiV4("/me"), &u)
}

// Search queries Zhihu. searchType: "general" | "people" | "topic".
func (c *Client) Search(_ context.Context, keyword, searchType string, offset, limit int) ([]any, bool, error) {
	url := buildURL(apiV4("/search_v3"), map[string]string{
		"gk_version":    "gz-gaokao",
		"t":             searchType,
		"q":             keyword,
		"correction":    "1",
		"offset":        fmt.Sprint(offset),
		"limit":         fmt.Sprint(limit),
		"filter_fields": "lc_idx",
		"lc_idx":        "0",
		"show_all_topics": "0",
		"search_source": "Normal",
	})
	var resp struct {
		Data   []struct {
			Type   string          `json:"type"`
			Object json.RawMessage `json:"object"`
		} `json:"data"`
		Paging model.Paging `json:"paging"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, false, err
	}
	results := make([]any, len(resp.Data))
	for i, item := range resp.Data {
		results[i] = item.Object
	}
	return results, resp.Paging.IsEnd, nil
}

// GetHotList returns the current hot list, up to limit items.
func (c *Client) GetHotList(_ context.Context, limit int) ([]model.HotItem, error) {
	url := buildURL(apiV3("/feed/topstory/hot-lists/total"), map[string]string{
		"limit": fmt.Sprint(limit),
	})
	var resp struct {
		Data []model.HotItem `json:"data"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	if limit > 0 && len(resp.Data) > limit {
		resp.Data = resp.Data[:limit]
	}
	return resp.Data, nil
}

// GetQuestion returns a single question by ID.
func (c *Client) GetQuestion(_ context.Context, id int64) (*model.Question, error) {
	url := buildURL(apiV4(fmt.Sprintf("/questions/%d", id)), map[string]string{
		"include": "data[*].author,answer_count,follower_count,visit_count,comment_count,created_time,updated_time,detail,topics",
	})
	var q model.Question
	return &q, c.get(url, &q)
}

// GetQuestionAnswers returns answers for a question.
// sortBy: "default" | "created".
func (c *Client) GetQuestionAnswers(_ context.Context, questionID int64, offset, limit int, sortBy string) ([]model.Answer, bool, error) {
	url := buildURL(apiV4(fmt.Sprintf("/questions/%d/answers", questionID)), map[string]string{
		"include": "data[*].content,excerpt,voteup_count,comment_count,created_time,updated_time,author",
		"offset":  fmt.Sprint(offset),
		"limit":   fmt.Sprint(limit),
		"sort_by": sortBy,
	})
	var resp model.ListResponse[model.Answer]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetAnswer returns a single answer by ID.
func (c *Client) GetAnswer(_ context.Context, id int64) (*model.Answer, error) {
	url := buildURL(apiV4(fmt.Sprintf("/answers/%d", id)), map[string]string{
		"include": "content,voteup_count,comment_count,created_time,updated_time,author,question",
	})
	var a model.Answer
	return &a, c.get(url, &a)
}

// GetAnswerComments returns comments on an answer.
// order: "normal" | "reverse".
func (c *Client) GetAnswerComments(_ context.Context, answerID int64, offset, limit int, order string) ([]model.Comment, bool, error) {
	url := buildURL(apiV4(fmt.Sprintf("/answers/%d/comments", answerID)), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
		"order":  order,
	})
	var resp model.ListResponse[model.Comment]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetFeed returns the recommendation feed.
func (c *Client) GetFeed(_ context.Context, offset, limit int) ([]model.FeedItem, bool, error) {
	url := buildURL(apiV3("/feed/topstory/recommend"), map[string]string{
		"page_number": "1",
		"limit":       fmt.Sprint(limit),
		"action":      "down",
	})
	var resp model.ListResponse[model.FeedItem]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetTopic returns a topic by ID.
func (c *Client) GetTopic(_ context.Context, id int64) (*model.Topic, error) {
	var t model.Topic
	return &t, c.get(apiV4(fmt.Sprintf("/topics/%d", id)), &t)
}

// GetTopicHotQuestions returns hot questions under a topic.
func (c *Client) GetTopicHotQuestions(_ context.Context, topicID int64, offset, limit int) ([]model.Question, bool, error) {
	url := buildURL(apiV4(fmt.Sprintf("/topics/%d/feeds/essence", topicID)), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
	})
	var resp struct {
		Data []struct {
			Target model.Question `json:"target"`
		} `json:"data"`
		Paging model.Paging `json:"paging"`
	}
	if err := c.get(url, &resp); err != nil {
		return nil, false, err
	}
	qs := make([]model.Question, len(resp.Data))
	for i, d := range resp.Data {
		qs[i] = d.Target
	}
	return qs, resp.Paging.IsEnd, nil
}

// helper shortcuts
func apiV3(path string) string { return "https://www.zhihu.com/api/v3" + path }
func apiV4(path string) string { return "https://www.zhihu.com/api/v4" + path }
