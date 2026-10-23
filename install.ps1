# =============================================================================
#  shellrc installer (Windows) - points $PROFILE at the repo's profile so the
#  repo is the single source of truth. Idempotent; safe to re-run.
# =============================================================================
$ErrorActionPreference = 'Stop'

# The profile lives in the kit submodule. Fetch it on a fresh clone.
if (-not (Test-Path (Join-Path $PSScriptRoot 'kit\windows\Microsoft.PowerShell_profile.ps1'))) {
    git -C $PSScriptRoot submodule update --init kit
}

$repoProfile = Join-Path $PSScriptRoot 'kit\windows\Microsoft.PowerShell_profile.ps1'
if (-not (Test-Path $repoProfile)) {
    throw "Repo profile not found at $repoProfile"
}

$loader = @'
# =============================================================================
#  shellrc loader  ->  real profile lives in the git repo (single source of truth)
#  Repo: https://github.com/ThanuMahee12/shellrc
# =============================================================================
$shellrc = "$env:USERPROFILE\shellrc\kit\windows\Microsoft.PowerShell_profile.ps1"
if (Test-Path $shellrc) {
    . $shellrc
} else {
    Write-Warning "shellrc profile not found at $shellrc"
    Write-Warning 'Clone it:  git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"'
}
'@

$target = $PROFILE.CurrentUserCurrentHost
New-Item -ItemType Directory -Force -Path (Split-Path $target) | Out-Null

if (Test-Path $target) {
    $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
    Copy-Item $target "$target.bak-$stamp" -Force
    Write-Host "Backed up existing profile -> $target.bak-$stamp" -ForegroundColor DarkGray
}

Set-Content -Path $target -Value $loader -Encoding utf8
Write-Host "Installed shellrc loader -> $target" -ForegroundColor Green

# --- SSH config: per-PC. Wire ~/.ssh/config at THIS machine's config ----------
$pc    = $env:COMPUTERNAME
$pcDir = Join-Path $PSScriptRoot "ssh\windows\$pc"
$repoSshConfig = Join-Path $pcDir 'config'

# New machine? Seed its FINAL config from any existing machine's. That file is
# Include lines only, and every Include points at ~/shellrc/registry/ssh/shared/... with
# no machine label in any path, so a plain copy is correct for any box. Only the
# header comment names the machine, so that is all we rewrite.
if (-not (Test-Path $repoSshConfig)) {
    New-Item -ItemType Directory -Force -Path $pcDir | Out-Null
    $template = @('ssh\windows','ssh\linux') |
        ForEach-Object { Get-ChildItem (Join-Path $PSScriptRoot $_) -Directory -ErrorAction SilentlyContinue } |
        ForEach-Object { Join-Path $_.FullName 'config' } |
        Where-Object { Test-Path $_ } | Select-Object -First 1
    if ($template) {
        (Get-Content $template) -replace '^# FINAL SSH CONFIG - machine: .*', "# FINAL SSH CONFIG - machine: $pc" |
            Set-Content $repoSshConfig -Encoding ascii
        Write-Host "Seeded final ssh config for '$pc' from: $template" -ForegroundColor Yellow
        Write-Host "  Hosts come from registry/ssh/shared/ - nothing else to copy." -ForegroundColor Yellow
        Write-Host "  Commit it:  git add ssh/windows/$pc/config" -ForegroundColor Yellow
    } else {
        Set-Content $repoSshConfig "# SSH config for $pc`r`n" -Encoding ascii
        Write-Host "Created empty per-PC ssh config for '$pc'." -ForegroundColor Yellow
    }
}

$sshDir  = Join-Path $env:USERPROFILE '.ssh'
$sshFile = Join-Path $sshDir 'config'
New-Item -ItemType Directory -Force -Path $sshDir | Out-Null

$includeStub = @"
# =============================================================================
#  Managed by shellrc (git).  Real config lives in the repo (per-PC):
#      ~/shellrc/ssh/windows/$pc/config
#  Edit the REPO file, not this one. This just includes it.
# =============================================================================
Include ../shellrc/ssh/windows/$pc/config
"@
if (Test-Path $sshFile) {
    $existing = Get-Content $sshFile -Raw -ErrorAction SilentlyContinue
    if ($existing -notmatch 'shellrc/ssh/windows/') {
        $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
        Copy-Item $sshFile "$sshFile.bak-$stamp" -Force
        Write-Host "Backed up existing ssh config -> $sshFile.bak-$stamp" -ForegroundColor DarkGray
    }
}
Set-Content -Path $sshFile -Value $includeStub -Encoding ascii
Write-Host "Wired ~/.ssh/config -> repo (per-PC: $pc)" -ForegroundColor Green

Write-Host "Restart PowerShell (or run: . `$PROFILE) to load your functions." -ForegroundColor Cyan
