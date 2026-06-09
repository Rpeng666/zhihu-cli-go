package env

import (
	"bufio"
	"os"
	"strings"
)

// Load reads a .env file and sets any env vars not already present in the environment.
// Looks for .env in the current directory, or the path set by ZHIHU_ENV_FILE.
// Missing .env is silently ignored — it is always optional.
func Load() {
	path := os.Getenv("ZHIHU_ENV_FILE")
	if path == "" {
		path = ".env"
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		// Real environment variables always win over .env values.
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}
