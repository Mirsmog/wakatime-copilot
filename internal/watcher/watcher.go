package watcher

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"

	"github.com/Mirsmog/wakatime-copilot/internal/heartbeat"
)

var ignoreDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"dist": true, "build": true, ".next": true, "target": true,
	"__pycache__": true, ".cache": true, "coverage": true,
	".turbo": true, "out": true, ".svelte-kit": true,
}

func shouldIgnore(path string) bool {
	parts := strings.Split(path, string(os.PathSeparator))
	for _, part := range parts {
		if ignoreDirs[part] {
			return true
		}
	}
	return false
}

func Watch(root string) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()

	// Watch root and all subdirectories recursively
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if shouldIgnore(path) {
				return filepath.SkipDir
			}
			return w.Add(path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	for {
		select {
		case event, ok := <-w.Events:
			if !ok {
				return nil
			}
			if shouldIgnore(event.Name) {
				continue
			}
			isWrite := event.Has(fsnotify.Write) || event.Has(fsnotify.Create)
			if isWrite {
				go heartbeat.Send(event.Name, root, event.Has(fsnotify.Write))
			}
			// Watch newly created directories
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					w.Add(event.Name)
				}
			}
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			log.Println("watcher error:", err)
		}
	}
}
