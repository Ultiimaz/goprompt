# goprompt

A fast, good-looking prompt theme engine for **Windows PowerShell**, written in Go.

It doesn't replace your shell — PowerShell calls one tiny static binary on every
prompt, the binary prints a styled line, PowerShell renders it. One process, near
zero work, so it's quick. Think oh-my-zsh's look, as a single native `.exe`.

![goprompt running](assets/screenshot.png)

## What it shows

```
λ  ~/projects/goprompt  git:(main) ▶
```

- **λ** — bold **green** when the last command succeeded, **red** when it failed.
- **path block** — current directory (home collapsed to `~`), on a blue block.
- **git block** — `git:(branch)`, **green** when clean, **yellow** with a `✗` when
  the worktree has changes. Hidden entirely outside a repo.
- A `▶` tail in the block's colour finishes the prompt.

The blocks use opaque background colours, so they sit as solid colour even over a
transparent (acrylic) terminal window.

## Requirements

- Windows with **PowerShell** 5.1 or 7
- [Go](https://go.dev/dl/) 1.21+ to build
- A terminal with truecolor (Windows Terminal recommended; legacy conhost won't
  show the colours)

No Nerd Font required — `λ`, `✗` and `▶` are standard Unicode.

## Install

```powershell
git clone https://github.com/Ultiimaz/goprompt
cd goprompt
go build -o goprompt.exe .
.\install.ps1      # appends a prompt function to your $PROFILE (idempotent)
. $PROFILE         # reload, or open a new terminal
```

`install.ps1` also sets `[Console]::OutputEncoding` to UTF-8 so the glyphs decode
correctly on Windows PowerShell 5.1.

To uninstall, delete the `# >>> goprompt >>>` … `# <<< goprompt <<<` block from
your `$PROFILE`.

## Customising

The whole theme lives in [`render.go`](render.go) as constants — colours, the `λ`
glyph, the `✗` dirty marker, the `▶` tail. Change them and rebuild:

```powershell
go build -o goprompt.exe .
```

## How it works

The `install.ps1` script defines a `prompt` function in your `$PROFILE`:

```powershell
function prompt {
    $ok = $?; $code = $LASTEXITCODE
    ...
    & 'path\to\goprompt.exe' $code $ok $dur
    return ' '
}
```

`goprompt.exe` reads the working directory, runs a single
`git status --porcelain=2 --branch` (guarded by a ~150 ms timeout so a huge or
slow repo can never hang the prompt), builds the segments, and prints the styled
line. If anything goes wrong it falls back to a bare `λ` — the prompt is never
allowed to error or hang.

## Layout

| File             | Purpose                                                        |
| ---------------- | -------------------------------------------------------------- |
| `main.go`        | parse args, read cwd, orchestrate, print                       |
| `git.go`         | one timeout-guarded `git status` → branch + dirty              |
| `render.go`      | the theme: colours, glyphs, and the pure render function       |
| `render_test.go` | tests for the segment logic and path display                   |
| `install.ps1`    | wires the prompt into `$PROFILE`                               |

## License

[MIT](LICENSE)
