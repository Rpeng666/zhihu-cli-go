package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"zhihu-cli-go/internal/config"

	qrcode "github.com/skip2/go-qrcode"
)

// Cookies holds the three required Zhihu auth cookies.
type Cookies struct {
	ZC0  string `json:"z_c0"`
	XSRF string `json:"_xsrf"`
	DC0  string `json:"d_c0"`
}

// IsValid returns true if all required cookies are non-empty.
func (c *Cookies) IsValid() bool {
	return c.ZC0 != "" && c.XSRF != "" && c.DC0 != ""
}

// String returns a Cookie header value string.
func (c *Cookies) String() string {
	return fmt.Sprintf("z_c0=%s; _xsrf=%s; d_c0=%s", c.ZC0, c.XSRF, c.DC0)
}

// Save persists cookies to disk.
func (c *Cookies) Save() error {
	if err := os.MkdirAll(config.ConfigDir(), 0700); err != nil {
		return err
	}
	// Match Python format: {"cookies": {...}}
	data, err := json.MarshalIndent(map[string]any{
		"cookies": map[string]string{
			"z_c0":  c.ZC0,
			"_xsrf": c.XSRF,
			"d_c0":  c.DC0,
		},
	}, "", "  ")
	if err != nil {
		return err
	}
	path := config.CookieFile()
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	return nil
}

// Load reads cookies from disk. Supports both Go format and Python format.
// If ZHIHU_COOKIE env var is set, it is parsed directly without touching disk.
func Load() (*Cookies, error) {
	if raw := os.Getenv("ZHIHU_COOKIE"); raw != "" {
		return ParseCookieString(raw)
	}

	data, err := os.ReadFile(config.CookieFile())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("未登录 — 请先运行 'zhihu login'")
		}
		return nil, err
	}

	// Try Python format first: {"cookies": {"z_c0": ..., "_xsrf": ..., "d_c0": ...}}
	var pyFmt struct {
		Cookies map[string]string `json:"cookies"`
	}
	if json.Unmarshal(data, &pyFmt) == nil && len(pyFmt.Cookies) > 0 {
		c := &Cookies{
			ZC0:  pyFmt.Cookies["z_c0"],
			XSRF: pyFmt.Cookies["_xsrf"],
			DC0:  pyFmt.Cookies["d_c0"],
		}
		if c.IsValid() {
			return c, nil
		}
	}

	// Fall back to Go format: {"z_c0": ..., "_xsrf": ..., "d_c0": ...}
	var c Cookies
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("Cookie 文件格式错误: %w", err)
	}
	if !c.IsValid() {
		return nil, fmt.Errorf("Cookie 不完整，请重新登录")
	}
	return &c, nil
}

// Clear deletes saved cookies.
func Clear() error {
	err := os.Remove(config.CookieFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ParseCookieString parses a raw cookie header string into a Cookies struct.
func ParseCookieString(raw string) (*Cookies, error) {
	c := &Cookies{}
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "z_c0":
			c.ZC0 = strings.TrimSpace(v)
		case "_xsrf":
			c.XSRF = strings.TrimSpace(v)
		case "d_c0":
			c.DC0 = strings.TrimSpace(v)
		}
	}
	if !c.IsValid() {
		return nil, fmt.Errorf("Cookie 中缺少必要字段（需要 z_c0、_xsrf、d_c0）")
	}
	return c, nil
}

// --- QR Code Login ---

// QRLogin starts the QR code login flow and returns authenticated Cookies.
// Mirrors the Python _qrcode_login_api() flow exactly.
func QRLogin(printFn func(string)) (*Cookies, error) {
	return qrLogin(printFn, false)
}

// QRLoginDebug is like QRLogin but prints each poll response for diagnosis.
func QRLoginDebug(printFn func(string)) (*Cookies, error) {
	return qrLogin(printFn, true)
}

func qrLogin(printFn func(string), debug bool) (*Cookies, error) {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}

	baseHeaders := config.BrowserHeaders()

	doGet := func(u string, extraHeaders map[string]string) (*http.Response, error) {
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			return nil, err
		}
		for k, v := range baseHeaders {
			req.Header.Set(k, v)
		}
		for k, v := range extraHeaders {
			req.Header.Set(k, v)
		}
		if xsrf := jarCookie(jar, config.BaseURL(), "_xsrf"); xsrf != "" {
			req.Header.Set("x-xsrftoken", xsrf)
		}
		return client.Do(req)
	}

	doPost := func(u string, body []byte, extraHeaders map[string]string) (*http.Response, error) {
		req, err := http.NewRequest("POST", u, strings.NewReader(string(body)))
		if err != nil {
			return nil, err
		}
		for k, v := range baseHeaders {
			req.Header.Set(k, v)
		}
		for k, v := range extraHeaders {
			req.Header.Set(k, v)
		}
		req.Header.Set("Content-Type", "application/json")
		if xsrf := jarCookie(jar, config.BaseURL(), "_xsrf"); xsrf != "" {
			req.Header.Set("x-xsrftoken", xsrf)
		}
		return client.Do(req)
	}

	// 1. GET signin page — gets initial _xsrf and d_c0
	if resp, err := doGet(config.BaseURL()+"/signin", map[string]string{
		"Referer": config.BaseURL() + "/",
	}); err == nil {
		resp.Body.Close()
	}

	// 2. POST /udid — triggers d_c0 assignment
	if resp, err := doPost(config.BaseURL()+"/udid", []byte("{}"), map[string]string{
		"Referer": config.BaseURL() + "/signin",
		"Origin":  config.BaseURL(),
	}); err == nil {
		resp.Body.Close()
	}

	// 3. GET captcha — needed for scan_info flow
	if resp, err := doGet(config.APIV3()+"/oauth/captcha/v2?type=captcha_sign_in", nil); err == nil {
		resp.Body.Close()
	}

	// 4. POST QR code init
	resp, err := doPost(config.QRCodeAPI(), []byte("{}"), map[string]string{
		"Referer":          config.BaseURL() + "/signin",
		"Origin":           config.BaseURL(),
		"x-requested-with": "fetch",
	})
	if err != nil {
		return nil, fmt.Errorf("二维码初始化失败: %w", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var initData struct {
		Token   string `json:"token"`
		QRToken string `json:"qrcode_token"`
		Link    string `json:"link"`
		QrLink  string `json:"qr_link"`
	}
	if err := json.Unmarshal(body, &initData); err != nil {
		return nil, fmt.Errorf("二维码响应解析失败: %w", err)
	}
	token := initData.Token
	if token == "" {
		token = initData.QRToken
	}
	link := initData.Link
	if link == "" {
		link = initData.QrLink
	}
	if token == "" || link == "" {
		return nil, fmt.Errorf("未获取到二维码 token（响应: %s）", string(body))
	}

	if debug {
		printFn(fmt.Sprintf("[debug] init response: %s", string(body)))
		printFn(fmt.Sprintf("[debug] token=%s", token))
		pollURL0 := config.QRCodeAPI() + "/" + token + "/scan_info"
		printFn(fmt.Sprintf("[debug] poll URL will be: %s", pollURL0))
	}

	// 5. Render QR code
	qr, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("二维码生成失败: %w", err)
	}
	_ = os.MkdirAll(config.ConfigDir(), 0700)
	_ = qr.WriteFile(256, config.QRImagePath())
	printFn(qr.ToSmallString(false))
	printFn(fmt.Sprintf("QR image saved: %s", config.QRImagePath()))
	printFn("Scan with Zhihu app, then confirm on your phone...")

	// 6. Poll scan_info — or fall back to user-triggered check if 403 (bot detection)
	pollURL := config.QRCodeAPI() + "/" + token + "/scan_info"
	deadline := time.Now().Add(time.Duration(config.QRTimeout()) * time.Second)
	const maxConsecutive403 = 3
	consecutive403 := 0

	for time.Now().Before(deadline) {
		time.Sleep(time.Duration(config.QRPollInterval()) * time.Millisecond)

		req, _ := http.NewRequest("GET", pollURL, nil)
		for k, v := range baseHeaders {
			req.Header.Set(k, v)
		}
		req.Header.Set("Referer", config.BaseURL()+"/signin?next=%2F")
		req.Header.Set("Accept", "*/*")
		req.Header.Set("x-requested-with", "fetch")
		req.Header.Set("x-zse-93", "101_3_3.0")
		if xsrf := jarCookie(jar, config.BaseURL(), "_xsrf"); xsrf != "" {
			req.Header.Set("x-xsrftoken", xsrf)
		}

		pollResp, err := client.Do(req)
		if err != nil {
			if debug {
				printFn(fmt.Sprintf("[debug] poll error: %v", err))
			}
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		if debug {
			printFn(fmt.Sprintf("[debug] status=%d body=%s", pollResp.StatusCode, string(pollBody)))
		}

		// Always check the jar first — z_c0 may arrive via Set-Cookie even on a 403
		if jarCookie(jar, config.BaseURL(), "z_c0") != "" {
			break
		}

		if pollResp.StatusCode == 403 {
			consecutive403++
			if consecutive403 >= maxConsecutive403 {
				// Bot detection triggered on scan_info — switch to user-triggered flow
				printFn("\n[提示] 检测到 Zhihu 反爬拦截，已切换为手动模式。")
				printFn("请在手机上完成确认后，按 Enter 键继续...")
				buf := make([]byte, 1)
				os.Stdin.Read(buf)
				break
			}
			continue
		}
		consecutive403 = 0

		if pollResp.StatusCode != 200 && pollResp.StatusCode != 201 {
			continue
		}

		var info map[string]any
		if len(pollBody) > 0 {
			_ = json.Unmarshal(pollBody, &info)
		}

		if confirmed := isLoginConfirmed(jar, config.BaseURL(), info); confirmed {
			break
		}
	}

	// 7. Verify z_c0 obtained
	zc0 := jarCookie(jar, config.BaseURL(), "z_c0")
	if zc0 == "" {
		// One last attempt: fetch /api/v4/me to trigger cookie delivery
		if resp, err := doGet(config.APIV4()+"/me", nil); err == nil {
			resp.Body.Close()
			zc0 = jarCookie(jar, config.BaseURL(), "z_c0")
		}
	}
	if zc0 == "" {
		return nil, fmt.Errorf("二维码登录超时或未确认（未收到 z_c0）")
	}

	cookies := &Cookies{
		ZC0:  zc0,
		XSRF: jarCookie(jar, config.BaseURL(), "_xsrf"),
		DC0:  jarCookie(jar, config.BaseURL(), "d_c0"),
	}
	if !cookies.IsValid() {
		return nil, fmt.Errorf("登录确认成功但 Cookie 不完整，请重试")
	}
	return cookies, nil
}

// isLoginConfirmed checks whether the poll response or cookie jar indicate success.
func isLoginConfirmed(jar http.CookieJar, baseURL string, info map[string]any) bool {
	// Check cookie jar first
	if jarCookie(jar, baseURL, "z_c0") != "" {
		return true
	}
	if info == nil {
		return false
	}
	// access_token or user_id present → confirmed
	if v, ok := info["access_token"]; ok && v != nil && v != "" {
		return true
	}
	if v, ok := info["user_id"]; ok && v != nil && v != float64(0) {
		return true
	}
	// status as int: 0=not scanned, 1=scanned not confirmed, 2+=confirmed
	if v, ok := info["status"]; ok {
		switch s := v.(type) {
		case float64:
			if s >= 2 {
				return true
			}
		case string:
			su := strings.ToUpper(s)
			if su == "CONFIRMED" || su == "LOGIN_SUCCESS" || su == "SUCCESS" || su == "OK" || su == "LOGGED_IN" {
				return true
			}
		}
	}
	if v, ok := info["success"]; ok {
		if b, ok := v.(bool); ok && b {
			return true
		}
	}
	if v, ok := info["logged_in"]; ok {
		if b, ok := v.(bool); ok && b {
			return true
		}
	}
	// z_c0 in body
	if v, ok := info["z_c0"]; ok && v != nil && v != "" {
		return true
	}
	return false
}

// jarCookie extracts a named cookie from the jar for the given base URL.
func jarCookie(jar http.CookieJar, baseURL, name string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	for _, c := range jar.Cookies(u) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func applyHeaders(req *http.Request) {
	for k, v := range config.BrowserHeaders() {
		req.Header.Set(k, v)
	}
}

// ConfigDirPath exposes the config dir for display commands.
func ConfigDirPath() string {
	return filepath.Dir(config.CookieFile())
}
