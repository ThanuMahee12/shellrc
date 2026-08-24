# =============================================================================
#  shellrc installer (Windows) - points $PROFILE at the repo's profile so the
#  repo is the single source of truth. Idempotent; safe to re-run.
# =============================================================================
$ErrorActionPreference = 'Stop'

$repoProfile = Join-Path $PSScriptRoot 'windows\Microsoft.PowerShell_profile.ps1'
if (-not (Test-Path $repoProfile)) {
    throw "Repo profile not found at $repoProfile"
}

$loader = @'
# =============================================================================
#  shellrc loader  ->  real profile lives in the git repo (single source of truth)
#  Repo: https://github.com/ThanuMahee12/shellrc
# =============================================================================
$shellrc = "$env:USERPROFILE\shellrc\windows\Microsoft.PowerShell_profile.ps1"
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

# --- SSH config: point ~/.ssh/config at the repo copy via Include -------------
$repoSshConfig = Join-Path $PSScriptRoot 'ssh\windows\config'
if (Test-Path $repoSshConfig) {
    $sshDir  = Join-Path $env:USERPROFILE '.ssh'
    $sshFile = Join-Path $sshDir 'config'
    New-Item -ItemType Directory -Force -Path $sshDir | Out-Null

    $includeStub = @'
# =============================================================================
#  Managed by shellrc (git).  Real config lives in the repo:
#      ~/shellrc/ssh/windows/config
#  Edit the REPO file, not this one. This just includes it.
# =============================================================================
Include ../shellrc/ssh/windows/config
'@
    if (Test-Path $sshFile) {
        # Skip if it's already just our Include stub
        $existing = Get-Content $sshFile -Raw -ErrorAction SilentlyContinue
        if ($existing -notmatch 'shellrc/ssh/windows/config') {
            $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
            Copy-Item $sshFile "$sshFile.bak-$stamp" -Force
            Write-Host "Backed up existing ssh config -> $sshFile.bak-$stamp" -ForegroundColor DarkGray
        }
    }
    Set-Content -Path $sshFile -Value $includeStub -Encoding ascii
    Write-Host "Wired ~/.ssh/config -> repo (Include)" -ForegroundColor Green
}

Write-Host "Restart PowerShell (or run: . `$PROFILE) to load your functions." -ForegroundColor Cyan
