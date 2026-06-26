package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// gitInfo runs one `git status` with a hard timeout so a huge/slow repo can
// never hang the prompt. Returns (nil, false) outside a repo, if git is
// missing, or on timeout — caller then omits the git segment.
func gitInfo(ctx context.Context) (*GitStatus, bool) {
	ctx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()

	out, err := exec.CommandContext(ctx, "git", "status", "--porcelain=2", "--branch").Output()
	if err != nil {
		return nil, false
	}

	gs := &GitStatus{}
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			gs.Branch = strings.TrimPrefix(line, "# branch.head ")
		case len(line) > 0 && strings.ContainsRune("12u?", rune(line[0])):
			// changed (1/2), unmerged (u), or untracked (?) entry → dirty
			gs.Dirty = true
		}
	}

	if gs.Branch == "" || gs.Branch == "(detached)" {
		gs.Branch = "detached"
	}
	return gs, true
}
