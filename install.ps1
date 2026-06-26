# Installs goprompt into your PowerShell $PROFILE (idempotent).
# Run once:  .\install.ps1   (after building goprompt.exe next to this script)

$exe    = Join-Path $PSScriptRoot 'goprompt.exe'
$marker = '# >>> goprompt >>>'

if (-not (Test-Path $exe)) {
    Write-Host "goprompt.exe not found next to install.ps1. Build it first:  go build -o goprompt.exe ." -ForegroundColor Yellow
    return
}

if (-not (Test-Path $PROFILE)) {
    [void](New-Item -ItemType File -Path $PROFILE -Force)
}

$content = Get-Content -Raw -Path $PROFILE -ErrorAction SilentlyContinue
if ($content -and $content.Contains($marker)) {
    Write-Host 'goprompt already installed in your profile.' -ForegroundColor Green
    return
}

# $ok / $code MUST be captured on the first line of prompt(), before anything
# else resets $? or $LASTEXITCODE. Duration comes from PowerShell's own history.
$block = @"
$marker
# PowerShell must read goprompt's UTF-8 output as UTF-8, else glyphs garble.
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
function prompt {
    `$ok = `$?; `$code = `$LASTEXITCODE
    if (`$null -eq `$code) { `$code = 0 }
    `$dur = 0
    `$h = Get-History -Count 1
    if (`$h) { `$dur = [int]`$h.Duration.TotalMilliseconds }
    & '$exe' `$code `$ok `$dur
    return ' '
}
# <<< goprompt <<<
"@

Add-Content -Path $PROFILE -Value $block
Write-Host "goprompt installed. Restart PowerShell or run:  . `$PROFILE" -ForegroundColor Green
