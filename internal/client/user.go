package client

import (
	"context"
	"fmt"

	"zhihu-cli-go/internal/model"
)

// GetUserProfile returns a user's public profile by url_token.
func (c *Client) GetUserProfile(_ context.Context, urlToken string) (*model.User, error) {
	url := buildURL(apiV4("/members/"+urlToken), map[string]string{
		"include": "answer_count,articles_count,follower_count,following_count,voteup_count,thanked_count,favorite_count,favorited_count,gender,badge,description,business,educations,employments,locations",
	})
	var u model.User
	return &u, c.get(url, &u)
}

// GetUserAnswers returns answers written by a user.
// sortBy: "created" | "voteups".
func (c *Client) GetUserAnswers(_ context.Context, urlToken string, offset, limit int, sortBy string) ([]model.Answer, bool, error) {
	url := buildURL(apiV4("/members/"+urlToken+"/answers"), map[string]string{
		"include": "data[*].content,excerpt,voteup_count,comment_count,created_time,question",
		"offset":  fmt.Sprint(offset),
		"limit":   fmt.Sprint(limit),
		"sort_by": sortBy,
	})
	var resp model.ListResponse[model.Answer]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetUserArticles returns articles written by a user.
func (c *Client) GetUserArticles(_ context.Context, urlToken string, offset, limit int) ([]model.Article, bool, error) {
	url := buildURL(apiV4("/members/"+urlToken+"/articles"), map[string]string{
		"include": "data[*].content,voteup_count,comment_count,created_time,updated_time",
		"offset":  fmt.Sprint(offset),
		"limit":   fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.Article]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetFollowers returns a user's followers.
func (c *Client) GetFollowers(_ context.Context, urlToken string, offset, limit int) ([]model.User, bool, error) {
	url := buildURL(apiV4("/members/"+urlToken+"/followers"), map[string]string{
		"include": "data[*].answer_count,articles_count,follower_count",
		"offset":  fmt.Sprint(offset),
		"limit":   fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.User]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetFollowing returns users that urlToken follows.
func (c *Client) GetFollowing(_ context.Context, urlToken string, offset, limit int) ([]model.User, bool, error) {
	url := buildURL(apiV4("/members/"+urlToken+"/followees"), map[string]string{
		"include": "data[*].answer_count,articles_count,follower_count",
		"offset":  fmt.Sprint(offset),
		"limit":   fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.User]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// FollowUser follows a user by url_token.
func (c *Client) FollowUser(_ context.Context, urlToken string) error {
	return c.post(apiV4("/members/"+urlToken+"/followers"), nil, nil)
}

// UnfollowUser unfollows a user by url_token.
func (c *Client) UnfollowUser(_ context.Context, urlToken string) error {
	return c.delete(apiV4("/members/" + urlToken + "/followers"))
}

// GetCollections returns the authenticated user's favorites folders.
// Mirrors Python: first fetches /me to get url_token, then /members/{token}/favlists.
func (c *Client) GetCollections(_ context.Context, offset, limit int) ([]model.Collection, bool, error) {
	var me model.User
	if err := c.get(apiV4("/me"), &me); err != nil {
		return nil, false, err
	}
	url := buildURL(apiV4("/members/"+me.URLToken+"/favlists"), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.Collection]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}

// GetNotifications returns the authenticated user's notifications.
func (c *Client) GetNotifications(_ context.Context, offset, limit int) ([]model.Notification, bool, error) {
	url := buildURL(apiV4("/notifications/v2/recent"), map[string]string{
		"offset": fmt.Sprint(offset),
		"limit":  fmt.Sprint(limit),
	})
	var resp model.ListResponse[model.Notification]
	return resp.Data, resp.Paging.IsEnd, c.get(url, &resp)
}
