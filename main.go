package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// The prompt must never break the shell. Any panic → bare arrow.
	defer func() {
		if recover() != nil {
			fmt.Print(arrow + " ")
		}
	}()

	// Args from the PowerShell prompt function: <exitCode> <ok> <durationMs>.
	// robbyrussell only needs success/failure (drives the arrow color).
	ok := true
	if len(os.Args) >= 3 {
		ok = strings.EqualFold(os.Args[2], "true")
	}

	dir := "?"
	if cwd, err := os.Getwd(); err == nil {
		dir = pathDisplay(cwd)
	}

	in := promptInput{dir: dir, ok: ok}
	if git, has := gitInfo(context.Background()); has {
		in.git = git
	}

	fmt.Print(render(in))
}

// pathDisplay shows the full path with $HOME collapsed to ~ and forward slashes.
func pathDisplay(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home) {
		p = "~" + p[len(home):]
	}
	return filepath.ToSlash(p)
}
