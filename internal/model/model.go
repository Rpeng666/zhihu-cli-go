package model

import (
	"encoding/json"
	"strconv"
)

// FlexInt64 unmarshals either a JSON number or a JSON string into int64.
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(b []byte) error {
	var n int64
	if err := json.Unmarshal(b, &n); err == nil {
		*f = FlexInt64(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexInt64(n)
	return nil
}

func (f FlexInt64) MarshalJSON() ([]byte, error) { return json.Marshal(int64(f)) }
func (f FlexInt64) Int64() int64                 { return int64(f) }
func (f FlexInt64) String() string               { return strconv.FormatInt(int64(f), 10) }

// Paging is the standard list response envelope from Zhihu APIs.
type Paging struct {
	IsEnd    bool   `json:"is_end"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Totals   int    `json:"totals"`
}

// ListResponse wraps paginated API responses generically.
type ListResponse[T any] struct {
	Data   []T    `json:"data"`
	Paging Paging `json:"paging"`
}

// User represents a Zhihu user profile.
type User struct {
	ID             string `json:"id"`
	URLToken       string `json:"url_token"`
	Name           string `json:"name"`
	Headline       string `json:"headline"`
	Description    string `json:"description"`
	Gender         int    `json:"gender"` // -1=unknown 0=female 1=male
	AvatarURL      string `json:"avatar_url"`
	AnswerCount    int    `json:"answer_count"`
	ArticlesCount  int    `json:"articles_count"`
	FollowerCount  int    `json:"follower_count"`
	FollowingCount int    `json:"following_count"`
	VoteupCount    int    `json:"voteup_count"`
	ThankedCount   int    `json:"thanked_count"`
}

// Topic is a Zhihu topic/tag.
type Topic struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"introduction"`
}

// Question represents a Zhihu question.
type Question struct {
	ID            FlexInt64 `json:"id"`
	Title         string   `json:"title"`
	Detail        string   `json:"detail"`
	AnswerCount   int      `json:"answer_count"`
	FollowerCount int      `json:"follower_count"`
	VisitCount    int      `json:"visit_count"`
	CommentCount  int      `json:"comment_count"`
	Author        User     `json:"author"`
	Topics        []Topic  `json:"topics"`
	CreatedAt     int64    `json:"created"`
	UpdatedAt     int64    `json:"updated_time"`
}

// Answer represents a Zhihu answer.
type Answer struct {
	ID           FlexInt64 `json:"id"`
	Content      string   `json:"content"`
	Excerpt      string   `json:"excerpt"`
	VoteupCount  int      `json:"voteup_count"`
	CommentCount int      `json:"comment_count"`
	Author       User     `json:"author"`
	Question     Question `json:"question"`
	CreatedAt    int64    `json:"created_time"`
	UpdatedAt    int64    `json:"updated_time"`
}

// Comment represents a comment on an answer or article.
type Comment struct {
	ID        FlexInt64 `json:"id"`
	Content   string `json:"content"`
	Author    User   `json:"author"`
	LikeCount int    `json:"like_count"`
	CreatedAt int64  `json:"created_time"`
}

// Pin (想法) is a lightweight Zhihu post.
type Pin struct {
	ID           FlexInt64 `json:"id"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	Author       User   `json:"author"`
	LikeCount    int    `json:"like_count"`
	CommentCount int    `json:"comment_count"`
	CreatedAt    int64  `json:"created"`
}

// Article is a Zhihu column article (专栏文章).
type Article struct {
	ID           FlexInt64 `json:"id"`
	Title        string  `json:"title"`
	Content      string  `json:"content"`
	Excerpt      string  `json:"excerpt"`
	Author       User    `json:"author"`
	Topics       []Topic `json:"topics"`
	VoteupCount  int     `json:"voteup_count"`
	CommentCount int     `json:"comment_count"`
	CreatedAt    int64   `json:"created"`
	UpdatedAt    int64   `json:"updated"`
}

// HotItem is one entry in the Zhihu hot list.
type HotItem struct {
	Target     Question `json:"target"`
	DetailText string   `json:"detail_text"`
	Excerpt    string   `json:"excerpt"`
	Answers    []Answer `json:"children"`
}

// FeedItem is one entry in the recommendation feed.
// Target is kept as raw JSON so callers can unmarshal by Type.
type FeedItem struct {
	Target    json.RawMessage `json:"target"`
	Type      string          `json:"type"`
	CreatedAt int64           `json:"created_time"`
}

// NotificationActor is a person who triggered a notification.
type NotificationActor struct {
	Name     string `json:"name"`
	URLToken string `json:"url_token"`
}

// NotificationTarget is the content target of a notification.
type NotificationTarget struct {
	Text string `json:"text"`
}

// NotificationContent holds the structured body of a notification.
type NotificationContent struct {
	Verb   string               `json:"verb"`
	Actors []NotificationActor  `json:"actors"`
	Target NotificationTarget   `json:"target"`
}

// Notification is one entry in the notification list.
type Notification struct {
	ID        string              `json:"id"`
	Type      string              `json:"type"`
	Verb      string              `json:"verb"`
	Content   NotificationContent `json:"content"`
	CreatedAt int64               `json:"created_time"`
	IsRead    bool                `json:"is_read"`
}

// Collection is a Zhihu favorites folder.
type Collection struct {
	ID           FlexInt64 `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	AnswerCount  int    `json:"answer_count"`
	ArticleCount int    `json:"article_count"`
	ItemCount    int    `json:"item_count"`
	CreatedAt    int64  `json:"created_time"`
}

// CollectionItem is one entry inside a favorites folder.
type CollectionItem struct {
	Type      string   `json:"type"`   // "answer" | "article"
	Answer    *Answer  `json:"answer"`
	Article   *Article `json:"article"`
	CreatedAt int64    `json:"created_time"`
}

// ImageInfo holds the result of a successful image upload.
type ImageInfo struct {
	ImageID      string `json:"image_id"`
	Src          string `json:"src"`
	OriginalSrc  string `json:"original_src"`
	Watermark    string `json:"watermark"`
	WatermarkSrc string `json:"watermark_src"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
}
