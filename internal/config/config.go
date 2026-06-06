package config

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	ChromeVersion = "145"
	UserAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" + ChromeVersion + ".0.0.0 Safari/537.36"

	BaseURL      = "https://www.zhihu.com"
	APIV3        = "https://www.zhihu.com/api/v3"
	APIV4        = "https://www.zhihu.com/api/v4"
	ZhuanlanAPI  = "https://zhuanlan.zhihu.com/api"
	QRCodeAPI    = "https://www.zhihu.com/api/v3/account/api/login/qrcode"
	ImageAPI     = "https://api.zhihu.com/images"
	ContentPublishURL = "https://www.zhihu.com/api/v4/content/publish"
	ContentDraftsURL  = "https://www.zhihu.com/api/v4/content/drafts"

	QRPollInterval = 150 // ms
	QRTimeout      = 120 // seconds
	ImagePollMax   = 15
	ImagePollDelay = 2 // seconds

	DefaultLimit = 20
)

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".zhihu-cli")
}

func CookieFile() string {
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
	return map[string]string{
		"User-Agent":      UserAgent,
		"sec-ch-ua":       `"Chromium";v="` + ChromeVersion + `", "Google Chrome";v="` + ChromeVersion + `", "Not-A.Brand";v="99"`,
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": platform,
		"sec-fetch-dest":     "empty",
		"sec-fetch-mode":     "cors",
		"sec-fetch-site":     "same-origin",
	}
}
