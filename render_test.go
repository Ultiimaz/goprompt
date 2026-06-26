package main

import (
	"strings"
	"testing"
)

func TestRender_cleanSuccess(t *testing.T) {
	out := render(promptInput{dir: "G:/proj", git: &GitStatus{Branch: "main"}, ok: true})
	if !strings.HasPrefix(out, fgBoldGreen+arrow) {
		t.Errorf("success lambda should be bold green: %q", out)
	}
	if !strings.Contains(out, bgBlue) || !strings.Contains(out, "G:/proj") {
		t.Errorf("missing path block: %q", out)
	}
	if !strings.Contains(out, bgGreen) {
		t.Errorf("clean git block should be green: %q", out)
	}
	if !strings.Contains(out, "git:(") || !strings.Contains(out, "main") {
		t.Errorf("missing git segment: %q", out)
	}
	if strings.Contains(out, cross) {
		t.Errorf("clean repo must not show ✗: %q", out)
	}
}

func TestRender_dirtyFailure(t *testing.T) {
	out := render(promptInput{dir: "G:/proj", git: &GitStatus{Branch: "dev", Dirty: true}, ok: false})
	if !strings.HasPrefix(out, fgBoldRed+arrow) {
		t.Errorf("failure lambda should be bold red: %q", out)
	}
	if !strings.Contains(out, bgYellow) {
		t.Errorf("dirty git block should be yellow: %q", out)
	}
	if !strings.Contains(out, cross) {
		t.Errorf("dirty repo must show ✗: %q", out)
	}
}

func TestRender_noRepo(t *testing.T) {
	out := render(promptInput{dir: "~", ok: true})
	if strings.Contains(out, "git:(") {
		t.Errorf("must not show git segment outside a repo: %q", out)
	}
	if !strings.Contains(out, bgBlue) {
		t.Errorf("path block should still render outside a repo: %q", out)
	}
	if !strings.HasSuffix(out, tail+reset+" ") {
		t.Errorf("should end with colored tail: %q", out)
	}
}

func TestPathDisplay(t *testing.T) {
	if got := pathDisplay(`G:\a\b\myproj`); got != "G:/a/b/myproj" {
		t.Errorf("pathDisplay = %q, want G:/a/b/myproj", got)
	}
}
