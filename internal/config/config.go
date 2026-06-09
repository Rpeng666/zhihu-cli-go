package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

// Default values — all overridable via environment variables.
const (
	defaultChromeVersion    = "145"
	defaultBaseURL          = "https://www.zhihu.com"
	defaultAPIV3            = "https://www.zhihu.com/api/v3"
	defaultAPIV4            = "https://www.zhihu.com/api/v4"
	defaultZhuanlanAPI      = "https://zhuanlan.zhihu.com/api"
	defaultQRCodeAPI        = "https://www.zhihu.com/api/v3/account/api/login/qrcode"
	defaultImageAPI         = "https://api.zhihu.com/images"
	defaultContentPublishURL = "https://www.zhihu.com/api/v4/content/publish"
	defaultContentDraftsURL  = "https://www.zhihu.com/api/v4/content/drafts"
	defaultQRPollInterval   = 150 // ms
	defaultQRTimeout        = 120 // seconds
	defaultImagePollMax     = 15
	defaultImagePollDelay   = 2 // seconds
	defaultDefaultLimit     = 20
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// Accessor functions — callers use these instead of the old constants.

func ChromeVersion() string { return envOr("ZHIHU_CHROME_VERSION", defaultChromeVersion) }

func GetUserAgent() string {
	if v := os.Getenv("ZHIHU_USER_AGENT"); v != "" {
		return v
	}
	cv := ChromeVersion()
	return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" + cv + ".0.0.0 Safari/537.36"
}

func BaseURL() string          { return envOr("ZHIHU_BASE_URL", defaultBaseURL) }
func APIV3() string            { return envOr("ZHIHU_API_V3", defaultAPIV3) }
func APIV4() string            { return envOr("ZHIHU_API_V4", defaultAPIV4) }
func ZhuanlanAPI() string      { return envOr("ZHIHU_ZHUANLAN_API", defaultZhuanlanAPI) }
func QRCodeAPI() string        { return envOr("ZHIHU_QRCODE_API", defaultQRCodeAPI) }
func ImageAPI() string         { return envOr("ZHIHU_IMAGE_API", defaultImageAPI) }
func ContentPublishURL() string { return envOr("ZHIHU_CONTENT_PUBLISH_URL", defaultContentPublishURL) }
func ContentDraftsURL() string  { return envOr("ZHIHU_CONTENT_DRAFTS_URL", defaultContentDraftsURL) }

func QRPollInterval() int { return envOrInt("ZHIHU_QR_POLL_INTERVAL", defaultQRPollInterval) }
func QRTimeout() int      { return envOrInt("ZHIHU_QR_TIMEOUT", defaultQRTimeout) }
func ImagePollMax() int   { return envOrInt("ZHIHU_IMAGE_POLL_MAX", defaultImagePollMax) }
func ImagePollDelay() int { return envOrInt("ZHIHU_IMAGE_POLL_DELAY", defaultImagePollDelay) }
func DefaultLimit() int   { return envOrInt("ZHIHU_DEFAULT_LIMIT", defaultDefaultLimit) }

func ConfigDir() string {
	if v := os.Getenv("ZHIHU_CONFIG_DIR"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".zhihu-cli")
}

func CookieFile() string {
	if v := os.Getenv("ZHIHU_COOKIE_FILE"); v != "" {
		return v
	}
	return filepath.Join(ConfigDir(), "cookies.json")
}

func QRImagePath() string {
	return filepath.Join(ConfigDir(), "login_qrcode.png")
}

func BrowserHeaders() map[string]string {
	platform := "\"Windows\""
	if runtime.GOOS == "darwin" {
		platform = "\"macOS\""
	} else if runtime.GOOS == "linux" {
		platform = "\"Linux\""
	}
	cv := ChromeVersion()
	return map[string]string{
		"User-Agent":         GetUserAgent(),
		"sec-ch-ua":          `"Chromium";v="` + cv + `", "Google Chrome";v="` + cv + `", "Not-A.Brand";v="99"`,
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": platform,
		"sec-fetch-dest":     "empty",
		"sec-fetch-mode":     "cors",
		"sec-fetch-site":     "same-origin",
	}
}
