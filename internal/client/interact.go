package client

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"zhihu-cli-go/internal/config"
	"zhihu-cli-go/internal/model"
)

// VoteUp upvotes an answer. Returns false if already voted (idempotent).
func (c *Client) VoteUp(_ context.Context, answerID int64) error {
	body := map[string]string{"type": "up"}
	return c.post(apiV4(fmt.Sprintf("/answers/%d/voters", answerID)), body, nil)
}

// VoteNeutral cancels a vote on an answer.
func (c *Client) VoteNeutral(_ context.Context, answerID int64) error {
	body := map[string]string{"type": "neutral"}
	return c.post(apiV4(fmt.Sprintf("/answers/%d/voters", answerID)), body, nil)
}

// FollowQuestion follows a question.
func (c *Client) FollowQuestion(_ context.Context, questionID int64) error {
	return c.post(apiV4(fmt.Sprintf("/questions/%d/followers", questionID)), nil, nil)
}

// UnfollowQuestion unfollows a question.
func (c *Client) UnfollowQuestion(_ context.Context, questionID int64) error {
	return c.delete(apiV4(fmt.Sprintf("/questions/%d/followers", questionID)))
}

// DeleteQuestion deletes a question the authenticated user owns.
func (c *Client) DeleteQuestion(_ context.Context, questionID int64) error {
	return c.delete(apiV4(fmt.Sprintf("/questions/%d", questionID)))
}

// DeletePin deletes a Pin the authenticated user owns.
func (c *Client) DeletePin(_ context.Context, pinID int64) error {
	return c.delete(apiV4(fmt.Sprintf("/pins/%d", pinID)))
}

// DeleteArticle deletes an article the authenticated user owns.
func (c *Client) DeleteArticle(_ context.Context, articleID int64) error {
	return c.delete("https://zhuanlan.zhihu.com/api/articles/" + fmt.Sprint(articleID))
}

// --- Publish ---

// createContentDraft creates a content draft and returns its content_id.
// action: "pin" | "article"
func (c *Client) createContentDraft(action string) (string, error) {
	var resp struct {
		Data struct {
			ContentID string `json:"content_id"`
		} `json:"data"`
	}
	if err := c.post(config.ContentDraftsURL, map[string]string{"action": action}, &resp); err != nil {
		return "", fmt.Errorf("create draft: %w", err)
	}
	if resp.Data.ContentID == "" {
		return "", fmt.Errorf("draft created but no content_id returned")
	}
	return resp.Data.ContentID, nil
}

// contentPublish posts to the unified content/publish endpoint and returns the result.
func (c *Client) contentPublish(payload map[string]any) (map[string]any, error) {
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Result string `json:"result"`
		} `json:"data"`
	}
	if err := c.postWithHeader(config.ContentPublishURL, payload, &resp, map[string]string{
		"x-requested-with": "fetch",
	}); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		msg := resp.Message
		if msg == "" {
			msg = "unknown publish error"
		}
		return nil, fmt.Errorf("publish failed: %s", msg)
	}
	if resp.Data.Result != "" {
		var result map[string]any
		if err := json.Unmarshal([]byte(resp.Data.Result), &result); err == nil {
			return result, nil
		}
	}
	return map[string]any{}, nil
}

// buildImgHTML builds HTML <img> tags from image infos, matching Python's _build_img_html.
func buildImgHTML(images []model.ImageInfo) string {
	var b strings.Builder
	for _, img := range images {
		orig := img.OriginalSrc
		if orig == "" {
			orig = img.Src
		}
		wm := img.Watermark
		if wm == "" {
			wm = "watermark"
		}
		fmt.Fprintf(&b,
			`<img src="%s" data-caption="" data-size="normal" data-rawwidth="%d" data-rawheight="%d" data-watermark="%s" data-original-src="%s" data-watermark-src="%s" data-private-watermark-src=""/>`,
			img.Src, img.Width, img.Height, wm, orig, img.WatermarkSrc,
		)
	}
	return b.String()
}

// CreateQuestion publishes a new question.
// Matches Python: simple API when no images, content/publish with hybrid HTML when images present.
func (c *Client) CreateQuestion(_ context.Context, title, detail string, topicIDs []string, images []model.ImageInfo) (map[string]any, error) {
	if len(images) > 0 {
		html := detail + buildImgHTML(images)
		topics := topicIDs
		if topics == nil {
			topics = []string{}
		}
		payload := map[string]any{
			"action": "question",
			"data": map[string]any{
				"title": map[string]string{"title": title},
				"topic": map[string]any{"topics": topics},
				"hybrid": map[string]any{
					"html":       html,
					"textLength": len(detail),
				},
				"extra_info":     map[string]string{"publisher": "pc"},
				"questionConfig": map[string]string{"type": "0"},
				"draft":          map[string]int{"disabled": 1},
			},
		}
		return c.contentPublish(payload)
	}

	// No images: use the simpler /api/v4/questions endpoint
	body := map[string]any{
		"title":  title,
		"detail": detail,
	}
	if len(topicIDs) > 0 {
		body["topic_url_tokens"] = topicIDs
	}
	var result map[string]any
	return result, c.post(apiV4("/questions"), body, &result)
}

// CreatePin publishes a new Pin (想法).
// Matches Python: always uses content/publish with a draft ID.
func (c *Client) CreatePin(_ context.Context, title, content string, images []model.ImageInfo) (map[string]any, error) {
	draftID, err := c.createContentDraft("pin")
	if err != nil {
		return nil, err
	}

	var bodyHTML string
	if content != "" {
		bodyHTML = "<p>" + content + "</p>"
	}
	textLen := len(title) + len(content)

	payload := map[string]any{
		"action": "pin",
		"data": map[string]any{
			"commentsPermission": map[string]string{"comment_permission": "all"},
			"extra_info":         map[string]string{"view_permission": "all", "publisher": "pc"},
			"draft":              map[string]any{"disabled": 1, "id": draftID},
			"title":              map[string]string{"title": title},
			"hybrid": map[string]any{
				"html":       bodyHTML + buildImgHTML(images),
				"textLength": textLen,
			},
		},
	}

	if len(images) > 0 {
		medias := make([]map[string]any, len(images))
		for i, img := range images {
			orig := img.OriginalSrc
			if orig == "" {
				orig = img.Src
			}
			wm := img.Watermark
			if wm == "" {
				wm = "watermark"
			}
			medias[i] = map[string]any{
				"image": map[string]any{
					"width":        img.Width,
					"height":       img.Height,
					"url":          img.Src,
					"originalUrl":  orig,
					"watermark":    wm,
					"watermarkUrl": img.WatermarkSrc,
				},
			}
		}
		payload["data"].(map[string]any)["media"] = map[string]any{"medias": medias}
	}

	return c.contentPublish(payload)
}

// CreateArticle publishes a new column article.
// Matches Python: 3-step zhuanlan flow (create draft → PATCH → PUT publish) when no images;
// content/publish with draft ID when images are present.
func (c *Client) CreateArticle(_ context.Context, title, content string, topicIDs []string, images []model.ImageInfo) (map[string]any, error) {
	if len(images) > 0 {
		html := content + buildImgHTML(images)
		draftID, err := c.createContentDraft("article")
		if err != nil {
			return nil, err
		}
		payload := map[string]any{
			"action": "article",
			"data": map[string]any{
				"title":              map[string]string{"title": title},
				"hybrid":             map[string]any{"html": html, "textLength": len(content)},
				"extra_info":         map[string]string{"publisher": "pc"},
				"draft":              map[string]any{"disabled": 1, "id": draftID},
				"commentsPermission": map[string]string{"comment_permission": "anyone"},
			},
		}
		return c.contentPublish(payload)
	}

	base := config.ZhuanlanAPI

	// Step 1: Create draft
	var draft struct {
		ID any `json:"id"`
	}
	if err := c.post(base+"/articles/drafts", map[string]any{}, &draft); err != nil {
		return nil, fmt.Errorf("create article draft: %w", err)
	}
	draftID := fmt.Sprint(draft.ID)
	if draftID == "" || draftID == "<nil>" {
		return nil, fmt.Errorf("article draft created but no ID returned")
	}

	// Step 2: PATCH draft with title, content, topics
	patchBody := map[string]any{"title": title, "content": content}
	if len(topicIDs) > 0 {
		patchBody["topics"] = topicIDs
	}
	if err := c.patch(base+"/articles/"+draftID+"/draft", patchBody); err != nil {
		return nil, fmt.Errorf("update article draft: %w", err)
	}

	// Step 3: PUT to publish
	var result map[string]any
	if err := c.put(base+"/articles/"+draftID+"/publish",
		map[string]any{"column": nil, "commentPermission": "anyone"}, &result); err != nil {
		return nil, fmt.Errorf("publish article: %w", err)
	}
	return result, nil
}

// --- Image Upload ---

// imageUploadToken is the OSS auth token returned by the registration endpoint.
type imageUploadToken struct {
	AccessToken string `json:"access_token"` // x-oss-security-token
	AccessID    string `json:"access_id"`    // OSS Authorization ID
	AccessKey   string `json:"access_key"`   // HMAC-SHA1 signing key
}

// imageRegisterResp matches Zhihu's /api/images registration response.
type imageRegisterResp struct {
	UploadFile struct {
		ImageID   string `json:"image_id"`
		State     int    `json:"state"`      // 1=already exists, 2=needs OSS upload
		ObjectKey string `json:"object_key"` // OSS object key (state==2 only)
	} `json:"upload_file"`
	UploadToken imageUploadToken `json:"upload_token"`
}

// imageStatusResp is the polling response from GET /api/images/{id}.
type imageStatusResp struct {
	Status       string `json:"status"` // "pending" | "success" | "failed"
	Src          string `json:"src"`
	OriginalSrc  string `json:"original_src"`
	Watermark    string `json:"watermark"`
	WatermarkSrc string `json:"watermark_src"`
}

// UploadImage handles the full 3-step image upload flow.
// source: "answer" | "article" | "pin" | "question"
func (c *Client) UploadImage(ctx context.Context, filePath, source string) (*model.ImageInfo, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	ct := mime.TypeByExtension(ext)
	if ct == "" {
		ct = "image/jpeg"
	}
	width, height := imageDimensions(data)

	// Step 1: Register image by MD5 hash (matches Python's image_hash field)
	h := md5.Sum(data)
	regBody := map[string]string{
		"image_hash": fmt.Sprintf("%x", h[:]),
		"source":     source,
	}
	var regResp imageRegisterResp
	if err := c.post(config.ImageAPI, regBody, &regResp); err != nil {
		return nil, fmt.Errorf("image register: %w", err)
	}
	imageID := regResp.UploadFile.ImageID

	// Step 2: Upload to OSS only if the image is new (state==2)
	if regResp.UploadFile.State == 2 {
		if err := c.ossUpload(regResp.UploadFile.ObjectKey, regResp.UploadToken, data, ct); err != nil {
			return nil, fmt.Errorf("OSS upload: %w", err)
		}
	}

	// Step 3: Poll until image processing completes
	for i := 0; i < config.ImagePollMax; i++ {
		time.Sleep(time.Duration(config.ImagePollDelay) * time.Second)
		var status imageStatusResp
		if err := c.get(config.ImageAPI+"/"+imageID, &status); err != nil {
			continue
		}
		if status.Status == "success" && status.Src != "" {
			wm := status.Watermark
			if wm == "" {
				wm = "watermark"
			}
			return &model.ImageInfo{
				ImageID:      imageID,
				Src:          status.Src,
				OriginalSrc:  status.OriginalSrc,
				Watermark:    wm,
				WatermarkSrc: status.WatermarkSrc,
				Width:        width,
				Height:       height,
			}, nil
		}
		if status.Status == "failed" {
			return nil, fmt.Errorf("image processing failed")
		}
	}
	return nil, fmt.Errorf("image upload timed out")
}

// ossUpload performs a signed PUT to Alibaba Cloud OSS, matching Python's _upload_to_oss exactly.
func (c *Client) ossUpload(objectKey string, token imageUploadToken, data []byte, contentType string) error {
	uploadURL := "https://zhihu-pics-upload.zhimg.com/" + objectKey
	date := time.Now().UTC().Format(http.TimeFormat)

	// String-to-sign includes security token header and canonical resource — matches Python
	stringToSign := "PUT\n\n" + contentType + "\n" + date + "\n" +
		"x-oss-security-token:" + token.AccessToken + "\n" +
		"/zhihu-pics/" + objectKey
	mac := hmac.New(sha1.New, []byte(token.AccessKey))
	mac.Write([]byte(stringToSign))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequest("PUT", uploadURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Date", date)
	req.Header.Set("x-oss-security-token", token.AccessToken)
	req.Header.Set("Authorization", "OSS "+token.AccessID+":"+sig)
	req.ContentLength = int64(len(data))

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("OSS responded %d", resp.StatusCode)
	}
	return nil
}

// imageDimensions returns pixel width and height from raw image bytes. Returns 0,0 on failure.
func imageDimensions(data []byte) (int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}
