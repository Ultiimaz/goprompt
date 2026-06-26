package main

import "strings"

const (
	reset = "\x1b[0m"
	arrow = "λ"
	cross = "✗"
	tail  = "▶" // standard glyph (not Nerd Font) — powerline-style block tail
)

// Lambda foreground: green on success, red on failure.
const (
	fgBoldGreen = "\x1b[1;32m"
	fgBoldRed   = "\x1b[1;31m"
)

// Block colors: opaque backgrounds render as solid blocks even over a
// transparent window, so the prompt floats as colored blocks.
const (
	fgWhite = "\x1b[38;5;255m"
	fgBlack = "\x1b[38;5;232m"

	bgBlue   = "\x1b[48;5;25m"  // path block
	bgGreen  = "\x1b[48;5;28m"  // clean git block
	bgYellow = "\x1b[48;5;136m" // dirty git block

	// same hues as foreground, for the trailing ▶ over the transparent bg
	fgBlue   = "\x1b[38;5;25m"
	fgGreen  = "\x1b[38;5;28m"
	fgYellow = "\x1b[38;5;136m"
)

type GitStatus struct {
	Branch string
	Dirty  bool
}

type promptInput struct {
	dir string     // full path (home-collapsed)
	git *GitStatus // nil outside a repo
	ok  bool       // last command succeeded
}

// render builds agnoster-style colored blocks:
//   λ [ <path> ][ git:(<branch>) ✗ ]▶
// Lambda green/red by exit status; path on a blue block; git on a green block
// (yellow when dirty); a ▶ in the last block's color tails it off.
func render(in promptInput) string {
	var b strings.Builder

	if in.ok {
		b.WriteString(fgBoldGreen)
	} else {
		b.WriteString(fgBoldRed)
	}
	b.WriteString(arrow + reset + " ")

	// path block
	b.WriteString(bgBlue + fgWhite + " " + in.dir + " " + reset)
	tailFg := fgBlue

	if in.git != nil {
		gitBg, gitFg := bgGreen, fgGreen
		if in.git.Dirty {
			gitBg, gitFg = bgYellow, fgYellow
		}
		txt := "git:(" + in.git.Branch + ")"
		if in.git.Dirty {
			txt += " " + cross
		}
		b.WriteString(gitBg + fgBlack + " " + txt + " " + reset)
		tailFg = gitFg
	}

	b.WriteString(tailFg + tail + reset + " ")
	return b.String()
}
