package heartbeat

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/Mirsmog/wakatime-copilot/internal/lang"
	"github.com/Mirsmog/wakatime-copilot/internal/ratelimit"
)

const (
	plugin     = "wakatime-copilot/0.1.0"
	rateLimit  = 30 // seconds per file
)

func Send(file, repoRoot string, isWrite bool) {
	project := filepath.Base(repoRoot)

	if ratelimit.ShouldLimit(file, rateLimit) {
		return
	}

	args := []string{
		"--entity", file,
		"--entity-type", "file",
		"--project", project,
		"--plugin", plugin,
	}

	if isWrite {
		args = append(args, "--write")
	}
	if l := lang.Detect(file); l != "" {
		args = append(args, "--alternate-language", l)
	}
	if n := countLines(file); n > 0 {
		args = append(args, "--lines-in-file", strconv.Itoa(n))
	}

	cmd := exec.Command("wakatime-cli", args...)
	cmd.Run()
}

func countLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	n := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		n++
	}
	return n
}
