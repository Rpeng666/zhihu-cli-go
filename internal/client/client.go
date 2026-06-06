// Package client provides the Zhihu HTTP client with retry and CSRF injection.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"zhihu-cli-go/internal/auth"
	"zhihu-cli-go/internal/config"
)

const (
	retryMax     = 3
	retryBaseMs  = 300
)

// LoginError indicates an authentication failure (401/403).
type LoginError struct{ msg string }

func (e *LoginError) Error() string { return e.msg }

// APIError wraps a non-auth API error with status code.
type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.Code, e.Message)
}

// Client is the Zhihu HTTP client. Create via New().
type Client struct {
	http    *http.Client
	cookies *auth.Cookies
}

// New creates a Client from saved cookies.
func New() (*Client, error) {
	cookies, err := auth.Load()
	if err != nil {
		return nil, &LoginError{err.Error()}
	}
	return &Client{
		http:    &http.Client{Timeout: 30 * time.Second},
		cookies: cookies,
	}, nil
}

// NewWithCookies creates a Client from the given cookies (for testing / explicit auth).
func NewWithCookies(cookies *auth.Cookies) *Client {
	return &Client{
		http:    &http.Client{Timeout: 30 * time.Second},
		cookies: cookies,
	}
}

// do executes an HTTP request with retries and auth headers.
func (c *Client) do(req *http.Request) (*http.Response, error) {
	// Apply standard browser headers
	for k, v := range config.BrowserHeaders() {
		req.Header.Set(k, v)
	}
	req.Header.Set("Cookie", c.cookies.String())
	req.Header.Set("x-xsrftoken", c.cookies.XSRF)
	req.Header.Set("accept", "application/json, text/plain, */*")
	req.Header.Set("accept-language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("referer", config.BaseURL+"/")

	var (
		resp *http.Response
		err  error
	)
	for attempt := 0; attempt < retryMax; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(retryBaseMs*(1<<attempt)) * time.Millisecond)
			// Re-clone the body for retry
			if req.GetBody != nil {
				req.Body, _ = req.GetBody()
			}
		}
		resp, err = c.http.Do(req)
		if err != nil {
			continue
		}
		if resp.StatusCode == 401 {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, &LoginError{fmt.Sprintf("authentication failed (401) — run 'zhihu login' (body: %s)", string(body))}
		}
		if resp.StatusCode == 403 {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			// 403 can mean auth failure (10003) or rate-limit/permission (403 PermissionDeniedException).
			// Parse the body to surface the real message as an APIError when possible.
			var apiErr zhihuError
			if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
				if apiErr.Error.Code == 10003 || apiErr.Error.Code == 40101 {
					return nil, &LoginError{fmt.Sprintf("authentication failed (403) — run 'zhihu login' (body: %s)", string(body))}
				}
				return nil, &APIError{Code: apiErr.Error.Code, Message: apiErr.Error.Message}
			}
			return nil, &LoginError{fmt.Sprintf("authentication failed (403) — run 'zhihu login' (body: %s)", string(body))}
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			continue // retry on server errors
		}
		return resp, nil
	}
	if err != nil {
		return nil, fmt.Errorf("request failed after %d attempts: %w", retryMax, err)
	}
	return nil, fmt.Errorf("server error after %d attempts", retryMax)
}

// get performs a GET request and decodes the JSON body into dst.
func (c *Client) get(url string, dst any) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeJSON(resp, dst)
}

// post performs a POST request with a JSON body and decodes the response.
func (c *Client) post(url string, body any, dst any) error {
	return c.jsonRequest("POST", url, body, dst, nil)
}

// postWithHeader performs a POST with extra headers.
func (c *Client) postWithHeader(url string, body any, dst any, headers map[string]string) error {
	return c.jsonRequest("POST", url, body, dst, headers)
}

// patch performs a PATCH request with a JSON body.
func (c *Client) patch(url string, body any) error {
	return c.jsonRequest("PATCH", url, body, nil, nil)
}

// put performs a PUT request with a JSON body and decodes the response.
func (c *Client) put(url string, body any, dst any) error {
	return c.jsonRequest("PUT", url, body, dst, nil)
}

// delete performs a DELETE request.
func (c *Client) delete(url string) error {
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) jsonRequest(method, url string, body any, dst any, extraHeaders map[string]string) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("content-type", "application/json")
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if dst == nil {
		return nil
	}
	return decodeJSON(resp, dst)
}

type zhihuError struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Name    string `json:"name"`
	} `json:"error"`
}

func decodeJSON(resp *http.Response, dst any) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr zhihuError
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
			return &APIError{Code: apiErr.Error.Code, Message: apiErr.Error.Message}
		}
		return &APIError{Code: resp.StatusCode, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	if dst == nil {
		return nil
	}
	return json.Unmarshal(body, dst)
}

// buildURL constructs a URL with properly encoded query parameters.
func buildURL(base string, params map[string]string) string {
	if len(params) == 0 {
		return base
	}
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	return base + "?" + q.Encode()
}
