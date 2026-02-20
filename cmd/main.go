package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mirsmog/wakatime-copilot/internal/watcher"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "watch":
		dir := "."
		if len(os.Args) >= 3 {
			dir = os.Args[2]
		}
		runWatch(dir)
	case "version", "--version", "-v":
		fmt.Printf("wakatime-copilot %s\n", version)
	default:
		printUsage()
		os.Exit(1)
	}
}

func runWatch(dir string) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)

	errCh := make(chan error, 1)
	go func() {
		errCh <- watcher.Watch(dir)
	}()

	select {
	case <-sigs:
		// clean exit on signal
	case err := <-errCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `wakatime-copilot %s

Usage:
  wakatime-copilot watch [dir]   Watch directory for changes and send heartbeats
  wakatime-copilot version       Print version
`, version)
}
