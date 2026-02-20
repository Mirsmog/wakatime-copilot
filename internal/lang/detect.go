package lang

import (
	"path/filepath"
	"strings"
)

var extMap = map[string]string{
	"ts": "TypeScript", "tsx": "TSX", "js": "JavaScript", "jsx": "JSX",
	"py": "Python", "go": "Go", "rs": "Rust", "rb": "Ruby",
	"java": "Java", "cs": "C#", "cpp": "C++", "c": "C", "h": "C",
	"hpp": "C++", "php": "PHP", "swift": "Swift", "kt": "Kotlin",
	"sh": "Shell", "bash": "Bash", "zsh": "Shell",
	"md": "Markdown", "json": "JSON", "yaml": "YAML", "yml": "YAML",
	"toml": "TOML", "html": "HTML", "css": "CSS", "scss": "SCSS",
	"sass": "Sass", "sql": "SQL", "vim": "VimL", "lua": "Lua",
	"r": "R", "tf": "Terraform", "proto": "Protocol Buffer",
	"dart": "Dart", "ex": "Elixir", "exs": "Elixir",
	"hs": "Haskell", "ml": "OCaml", "clj": "Clojure",
	"scala": "Scala", "vue": "Vue", "svelte": "Svelte",
	"mod": "Go", "sum": "Go",
}

func Detect(path string) string {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	return extMap[strings.ToLower(ext)]
}
