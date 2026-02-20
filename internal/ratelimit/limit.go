package ratelimit

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func stateDir() string {
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "wakatime-copilot")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "wakatime-copilot")
}

// ShouldLimit returns true if a heartbeat for key was sent within the last `seconds`.
func ShouldLimit(key string, seconds int) bool {
	dir := stateDir()
	os.MkdirAll(dir, 0o755)

	hash := fmt.Sprintf("%x", md5.Sum([]byte(key)))
	stamp := filepath.Join(dir, hash)

	now := time.Now().Unix()

	var last int64
	if data, err := os.ReadFile(stamp); err == nil {
		last, _ = strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	}

	if now-last < int64(seconds) {
		return true
	}

	os.WriteFile(stamp, []byte(strconv.FormatInt(now, 10)), 0o644)
	return false
}
