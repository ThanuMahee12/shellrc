

# Bench server management - list, connect, update IP
function bench {
    param(
        [string]$Target,
        [string]$NewIP,
        [switch]$c, # Connect flag
        [string]$u  # User account (optional, for root access)
    )

    # This PC's FINAL ssh config: Include lines only. The host blocks live in
    # the shared files it pulls in (ssh\shared\...), so we must resolve those.
    # Fall back to ~/.ssh/config if this machine's repo copy is not present.
    $sshConfig = "$env:USERPROFILE\shellrc\ssh\windows\$env:COMPUTERNAME\config"
    if (-not (Test-Path $sshConfig)) { $sshConfig = "$env:USERPROFILE\.ssh\config" }

    # Files ssh actually consults, in PRECEDENCE order. Parsed from the Include
    # lines rather than hardcoded, so it cannot drift from the config. OpenSSH
    # takes the FIRST value per keyword, so the first file defining a host is the
    # one in effect - and therefore the only correct one to rewrite.
    $script:includeFiles = @()
    foreach ($line in (Get-Content $sshConfig)) {
        if ($line -match '^\s*[Ii]nclude\s+(\S+)') {
            $pat = $Matches[1]
            $pat = $pat -replace '^~', $env:USERPROFILE
            $pat = $pat -replace '/', '\'
            $found = Get-ChildItem -Path $pat -File -ErrorAction SilentlyContinue
            foreach ($ff in $found) { $script:includeFiles += $ff.FullName }
        }
    }
    # No Include lines (flat legacy config)? Then the config itself holds the hosts.
    if ($script:includeFiles.Count -eq 0) { $script:includeFiles = @($sshConfig) }

    # First included file that defines an EXACT Host name. Word-boundary guarded
    # so sf_bench never matches sf_bench_svc_dshare_p, and the settings-only
    # alchmy_ny5p* wildcard block (no HostName) is never what gets rewritten.
    # The per-server alchemy blocks DO carry their literal name now, so an
    # alchemy IP is readable and rewritable - that is intended.
    # Require BOTH an exact Host-name match and a HostName line inside that
    # block. A file may name a host only to set User (shared/*/identity.config)
    # with no HostName - claiming it would make the rewrite silently no-op.
    function Get-HostFile($hostName) {
        foreach ($f in $script:includeFiles) {
            $inBlock = $false
            foreach ($line in (Get-Content $f)) {
                if ($line -match '^Host\s+(.+)$') {
                    $names = $Matches[1].Trim() -split '\s+'
                    $inBlock = ($names -contains $hostName)
                } elseif ($inBlock -and $line -match '^\s*[Hh]ost[Nn]ame\s+\S+') {
                    return $f
                }
            }
        }
        return $null
    }

    # Define bench servers: alias -> ssh host name
    $benches = @{
        "sf"   = "sf_bench"
        "dev"  = "bench-dev-thanush"
        "cw"   = "bench-dev-thanush"
        "devr" = "bench-dev-thanush"
        "stag" = "bench-dev-stag"
        "jana" = "bench-dev-jana"
    }

    # Aliases that sudo to root after connecting (also via: -u root)
    $rootAliases = @("devr")

    # Helper to get IP from the file that actually defines the host
    function Get-HostIP($hostName) {
        $f = Get-HostFile $hostName
        if (-not $f) { return "not found" }
        $esc = [regex]::Escape($hostName)
        $txt = Get-Content $f -Raw
        if ($txt -match "(?s)Host $esc\s*\n(?:(?!Host\s+\S).*?\n)*?\s*[Hh]ost[Nn]ame\s+(\S+)") {
            return $Matches[1]
        }
        return "not found"
    }

    # Helper to update IP, in the ONE file that owns the host. Rewriting the
    # final config instead would match nothing and lose the edit silently.
    function Set-HostIP($hostName, $ip) {
        $f = Get-HostFile $hostName
        if (-not $f) {
            Write-Host "Host '$hostName' is not defined in any included config" -ForegroundColor Red
            return
        }
        $esc = [regex]::Escape($hostName)
        $txt = Get-Content $f -Raw
        $new = $txt -replace "(Host $esc\s*\n(?:(?!Host\s+\S).*?\n)*?\s*[Hh]ost[Nn]ame\s+)\S+", "`${1}$ip"
        if ($new -eq $txt) {
            Write-Host "No HostName line found for '$hostName' in $f" -ForegroundColor Red
            return
        }
        Set-Content $f -Value $new -NoNewline
        Write-Host "  (updated $f)" -ForegroundColor DarkGray
    }

    # No arguments - show available benches
    if ([string]::IsNullOrEmpty($Target)) {
        Write-Host "`nAvailable Bench Servers:" -ForegroundColor Yellow
        Write-Host "========================" -ForegroundColor Yellow
        Write-Host "  sf   -> sf_bench           ($(Get-HostIP 'sf_bench'))" -ForegroundColor Cyan
        Write-Host "  dev  -> bench-dev-thanush  ($(Get-HostIP 'bench-dev-thanush'))" -ForegroundColor Cyan
        Write-Host "  cw   -> bench-dev-thanush  ($(Get-HostIP 'bench-dev-thanush'))" -ForegroundColor Cyan
        Write-Host "  devr -> bench-dev-thanush  ($(Get-HostIP 'bench-dev-thanush')) [sudo root]" -ForegroundColor Cyan
        Write-Host "  stag -> bench-dev-stag     ($(Get-HostIP 'bench-dev-stag'))" -ForegroundColor Cyan
        Write-Host "  jana -> bench-dev-jana     ($(Get-HostIP 'bench-dev-jana'))" -ForegroundColor Cyan
        Write-Host "`nUsage:" -ForegroundColor Yellow
        Write-Host "  bench <alias>              Show current IP" -ForegroundColor White
        Write-Host "  bench <alias> -c           Connect to bench" -ForegroundColor White
        Write-Host "  bench <alias> <ip>         Update IP only" -ForegroundColor White
        Write-Host "  bench <alias> <ip> -c      Update IP and connect" -ForegroundColor White
        Write-Host "  bench <alias> -c -u root   Connect, then sudo su - root" -ForegroundColor White
        Write-Host "  Example: bench sf 10.74.234.100 -c" -ForegroundColor DarkGray
        Write-Host "  Example: bench dev -c -u root  (same as: bench devr -c)" -ForegroundColor DarkGray
        return
    }

    # Check if target is valid alias
    if (-not $benches.ContainsKey($Target)) {
        Write-Host "Unknown bench: $Target" -ForegroundColor Red
        Write-Host "Available: $($benches.Keys -join ', ')" -ForegroundColor Yellow
        return
    }

    $sshHost = $benches[$Target]
    $currentIP = Get-HostIP $sshHost

    # If IP provided, update config
    if (-not [string]::IsNullOrEmpty($NewIP)) {
        Set-HostIP $sshHost $NewIP
        Write-Host "$sshHost IP updated: $currentIP -> $NewIP" -ForegroundColor Green
    } elseif (-not $c) {
        # No IP and no -c flag - just show current IP
        Write-Host "$sshHost current IP: $currentIP" -ForegroundColor Cyan
        return
    }

    # Connect only if -c flag is set
    if ($c) {
        $asRoot = ($rootAliases -contains $Target) -or ($u -eq "root")
        if ($asRoot) {
            Write-Host "Connecting to $sshHost (sudo su - root)..." -ForegroundColor Cyan
            ssh -t $sshHost "sudo su - root"
        } else {
            Write-Host "Connecting to $sshHost..." -ForegroundColor Cyan
            ssh $sshHost
        }
    }
}

# Alchemy server management - connect to alchmy_ny5p01-05
function alc {
    param(
        [string]$Server,
        [string]$Account  # P = svcP, U = svcU
    )

    # Server IPs for display
    $serverIPs = @{
        "1" = "10.202.210.141"
        "2" = "10.202.210.162"
        "3" = "10.202.210.163"
        "4" = "10.202.210.164"
        "5" = "10.202.210.165"
        "6" = "10.202.210.166"
        "7" = "10.202.210.167"
        "8" = "10.202.210.168"
        "9" = "10.202.210.169"
    }

    # Available service accounts per server
    $svcAccounts = @{
        "1" = @("P", "U")
        "2" = @("P", "U")
        "3" = @()
        "4" = @("P", "U")
        "5" = @()
        "6" = @("P", "U")
        "7" = @("P", "U")
        "8" = @("P", "U")
        "9" = @("P", "U")

    }

    # No arguments - show available servers
    if ([string]::IsNullOrEmpty($Server)) {
        Write-Host "`nAlchemy Production Servers:" -ForegroundColor Yellow
        Write-Host "===========================" -ForegroundColor Yellow
        Write-Host "  1 -> alchmy_ny5p01  ($($serverIPs['1']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  2 -> alchmy_ny5p02  ($($serverIPs['2']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  3 -> alchmy_ny5p03  ($($serverIPs['3']))" -ForegroundColor Cyan
        Write-Host "  4 -> alchmy_ny5p04  ($($serverIPs['4']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  5 -> alchmy_ny5p05  ($($serverIPs['5']))" -ForegroundColor Cyan
        Write-Host "  6 -> alchmy_ny5p06  ($($serverIPs['6']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  7 -> alchmy_ny5p06  ($($serverIPs['7']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  8 -> alchmy_ny5p06  ($($serverIPs['8']))  [P, U]" -ForegroundColor Cyan
        Write-Host "  9 -> alchmy_ny5p06  ($($serverIPs['9']))  [P, U]" -ForegroundColor Cyan
        Write-Host "`nUsage:" -ForegroundColor Yellow
        Write-Host "  alc <1-9>           Connect as bthanujan.mahendran" -ForegroundColor White
        Write-Host "  alc <1-9> P         Connect as svc_dat_alchemy (svcP)" -ForegroundColor White
        Write-Host "  alc <1-9> U         Connect as svc_dat_alche_u (svcU)" -ForegroundColor White
        Write-Host "  Example: alc 1 P" -ForegroundColor DarkGray
        return
    }

    # Validate server number
    if ($Server -notmatch '^[1-9]$') {
        Write-Host "Invalid server: $Server (use 1-9)" -ForegroundColor Red
        return
    }

    # Build SSH host name (one entry per machine)
    $sshHost = "alchmy_ny5p0$Server"
    $remoteCmd = $null

    # Handle service account suffix -> sudo su - at connect time
    if (-not [string]::IsNullOrEmpty($Account)) {
        $Account = $Account.ToUpper()

        if ($Account -eq "P" -or $Account -eq "U") {
            if ($svcAccounts[$Server] -contains $Account) {
                $remoteCmd = if ($Account -eq "P") { "sudo su - svc_dat_alchemy" } else { "sudo su - svc_dat_alche_u" }
            } else {
                Write-Host "Server $Server does not have svc$Account account" -ForegroundColor Red
                return
            }
        } else {
            Write-Host "Unknown account: $Account (use P or U)" -ForegroundColor Red
            return
        }
    }

    $acctLabel = if ($remoteCmd) { " [svc$Account]" } else { "" }
    Write-Host "Connecting to $sshHost ($($serverIPs[$Server]))$acctLabel..." -ForegroundColor Cyan
    if ($remoteCmd) { ssh -t $sshHost $remoteCmd } else { ssh $sshHost }
}
function sli {
    param(
        [string]$Server,
        [string]$Account  # S = svc_cwiqsequent
    )

    # Server IPs for display
    $serverIPs = @{
        "dev" = "10.202.67.114"
        "prod" = "10.202.210.177"
    }

    # Available service accounts per server (S = svc_cwiqsequent)
    $svcAccounts = @{
        "dev" = @("S")
        "prod" = @()
    }

    # No arguments - show available servers
    if ([string]::IsNullOrEmpty($Server)) {
        Write-Host "`nSLI Reporting Servers:" -ForegroundColor Yellow
        Write-Host "======================" -ForegroundColor Yellow
        Write-Host "  dev  -> slidev  ($($serverIPs['dev']))  [S]" -ForegroundColor Cyan
        Write-Host "  prod -> sliprod ($($serverIPs['prod']))" -ForegroundColor Cyan
        Write-Host "`nUsage:" -ForegroundColor Yellow
        Write-Host "  sli <dev|prod>      Connect to SLI reporting server" -ForegroundColor White
        Write-Host "  sli <dev|prod> S    Connect, then sudo su - svc_cwiqsequent (dev only)" -ForegroundColor White
        Write-Host "  Example: sli dev" -ForegroundColor DarkGray
        Write-Host "  Example: sli dev S" -ForegroundColor DarkGray
        Write-Host "  Example: sli prod" -ForegroundColor DarkGray
        return
    }

    # Validate server
    if ($Server -notmatch '^(dev|prod)$') {
        Write-Host "Invalid server: $Server (use dev or prod)" -ForegroundColor Red
        return
    }

    # Build SSH host name
    if ($Server -eq "dev") {
        $sshHost = "slidev"
    } else {
        $sshHost = "sliprod"
    }

    # Service account is selected at connect time, NOT via a per-user Host
    # alias: a RemoteCommand host would break scp/rsync (see CLAUDE.md).
    if (-not [string]::IsNullOrEmpty($Account)) {
        $Account = $Account.ToUpper()
        if ($Account -ne "S") {
            Write-Host "Unknown account: $Account (use S for svc_cwiqsequent)" -ForegroundColor Red
            return
        }
        if ($svcAccounts[$Server] -notcontains "S") {
            Write-Host "Server $Server does not have the svc_cwiqsequent account (dev only)" -ForegroundColor Red
            return
        }
        Write-Host "Connecting to $sshHost ($($serverIPs[$Server])) as svc_cwiqsequent..." -ForegroundColor Cyan
        ssh -t $sshHost "sudo su - svc_cwiqsequent"
        return
    }

    Write-Host "Connecting to $sshHost ($($serverIPs[$Server]))..." -ForegroundColor Cyan
    ssh $sshHost
}



# SCP file transfer - copy files to/from remote servers
function xcp {
    param(
        [string]$server,    # alc1, alc2, bench-sf, bench-cw, etc.
        [string]$u,         # User account: P (svc_dat_alchemy) or U (svc_dat_alche_u)
        [string]$src,       # Source path (remote)
        [string]$des,       # Destination path (local)
        [switch]$v,         # Verbose
        [switch]$r,         # Recursive (for directories)
        [switch]$up         # Upload mode (local -> remote)
    )

    # Server mappings
    $alcServers = @{
        "1" = "alchmy_ny5p01"; "2" = "alchmy_ny5p02"; "3" = "alchmy_ny5p03"
        "4" = "alchmy_ny5p04"; "5" = "alchmy_ny5p05"; "6" = "alchmy_ny5p06"
    }
    $alcSvcAccounts = @{ "1" = $true; "2" = $true; "4" = $true; "6" = $true }

    $benchServers = @{
        "sf" = "sf_bench"; "dev" = "bench-dev-thanush"
        "cw" = "bench-dev-thanush"; "stag" = "bench-dev-stag"
        "jana" = "bench-dev-jana"
    }

    # No arguments - show help
    if ([string]::IsNullOrEmpty($server)) {
        Write-Host "`nSCP File Transfer:" -ForegroundColor Yellow
        Write-Host "==================" -ForegroundColor Yellow
        Write-Host "`nServers:" -ForegroundColor Yellow
        Write-Host "  alc1-6      Alchemy servers [P, U for 1,2,4,6]" -ForegroundColor Cyan
        Write-Host "  bench-sf    SF Bench server" -ForegroundColor Cyan
        Write-Host "  bench-cw    CW Dev Bench" -ForegroundColor Cyan
        Write-Host "  bench-stag  Staging Bench" -ForegroundColor Cyan
        Write-Host "  bench-jana  jananthini.shuresh's bench box" -ForegroundColor Cyan
        Write-Host "`nUsage (Download - default):" -ForegroundColor Yellow
        Write-Host "  xcp -server <srv> -src <remote> -des <local> [-u P|U] [-r] [-v]" -ForegroundColor White
        Write-Host "`nUsage (Upload):" -ForegroundColor Yellow
        Write-Host "  xcp -server <srv> -src <local> -des <remote> -up [-r] [-v]" -ForegroundColor White
        Write-Host "`nExamples:" -ForegroundColor Yellow
        Write-Host "  # Download from alc1 as your user" -ForegroundColor DarkGray
        Write-Host "  xcp -server alc1 -src /sf/data/file.txt -des C:\local\" -ForegroundColor White
        Write-Host "`n  # Download from alc1 as svc_dat_alchemy (P)" -ForegroundColor DarkGray
        Write-Host "  xcp -server alc1 -u P -src /sf/data/file.txt -des C:\local\" -ForegroundColor White
        Write-Host "`n  # Download from alc2 as svc_dat_alche_u (U)" -ForegroundColor DarkGray
        Write-Host "  xcp -server alc2 -u U -src /sf/data/dir -des C:\local\ -r" -ForegroundColor White
        Write-Host "`n  # Upload to alc1" -ForegroundColor DarkGray
        Write-Host "  xcp -server alc1 -src C:\local\file.txt -des /remote/ -up" -ForegroundColor White
        return
    }

    # Parse server
    $sshHost = $null
    $serverNum = $null
    if ($server -match '^alc(\d)$') {
        $serverNum = $Matches[1]
        if ($alcServers.ContainsKey($serverNum)) {
            $sshHost = $alcServers[$serverNum]

            # Handle service account
            if (-not [string]::IsNullOrEmpty($u)) {
                $u = $u.ToUpper()
                if ($u -eq "P" -or $u -eq "U") {
                    if ($alcSvcAccounts.ContainsKey($serverNum)) {
                        $sshHost = "${sshHost}_svc$u"
                    } else {
                        Write-Host "Server alc$serverNum does not have service accounts" -ForegroundColor Red
                        return
                    }
                } else {
                    Write-Host "Invalid user: $u (use P or U)" -ForegroundColor Red
                    return
                }
            }
        }
    } elseif ($server -match '^bench-(\w+)$') {
        $alias = $Matches[1]
        if ($benchServers.ContainsKey($alias)) {
            $sshHost = $benchServers[$alias]
        }
    }

    if (-not $sshHost) {
        Write-Host "Unknown server: $server" -ForegroundColor Red
        Write-Host "Use: alc1-6, bench-sf, bench-cw, bench-stag" -ForegroundColor Yellow
        return
    }

    # Validate src and des
    if ([string]::IsNullOrEmpty($src) -or [string]::IsNullOrEmpty($des)) {
        Write-Host "Error: Both -src and -des are required" -ForegroundColor Red
        return
    }

    # Build SCP command
    $scpArgs = @()
    if ($v) { $scpArgs += "-v" }
    if ($r) { $scpArgs += "-r" }

    if ($up) {
        # Upload: local -> remote
        $localPath = $src
        $remotePath = "${sshHost}:$des"
        Write-Host "Uploading to $sshHost..." -ForegroundColor Cyan
        Write-Host "  $src -> $des" -ForegroundColor DarkGray
        scp @scpArgs $localPath $remotePath
    } else {
        # Download: remote -> local (default)
        $remotePath = "${sshHost}:$src"
        $localPath = $des
        Write-Host "Downloading from $sshHost..." -ForegroundColor Cyan
        Write-Host "  $src -> $des" -ForegroundColor DarkGray
        scp @scpArgs $remotePath $localPath
    }

    if ($LASTEXITCODE -eq 0) {
        Write-Host "Transfer complete!" -ForegroundColor Green
    } else {
        Write-Host "Transfer failed (exit code: $LASTEXITCODE)" -ForegroundColor Red
    }
}

# Rsync file transfer - sync files to/from remote servers
function xrsync {
    param(
        [string]$server,    # alc1, alc2, bench-sf, bench-cw, etc.
        [string]$u,         # User account: P (svc_dat_alchemy) or U (svc_dat_alche_u)
        [string]$src,       # Source path (remote)
        [string]$des,       # Destination path (local)
        [switch]$v,         # Verbose
        [switch]$up,        # Upload mode (local -> remote)
        [switch]$del,       # Delete extraneous files from dest
        [switch]$dry,       # Dry run
        [string]$exclude    # Exclude pattern
    )

    # Server mappings
    $alcServers = @{
        "1" = "alchmy_ny5p01"; "2" = "alchmy_ny5p02"; "3" = "alchmy_ny5p03"
        "4" = "alchmy_ny5p04"; "5" = "alchmy_ny5p05"; "6" = "alchmy_ny5p06"
    }
    $alcSvcAccounts = @{ "1" = $true; "2" = $true; "4" = $true; "6" = $true }

    $benchServers = @{
        "sf" = "sf_bench"; "dev" = "bench-dev-thanush"
        "cw" = "bench-dev-thanush"; "stag" = "bench-dev-stag"
        "jana" = "bench-dev-jana"
    }

    # No arguments - show help
    if ([string]::IsNullOrEmpty($server)) {
        Write-Host "`nRsync File Transfer:" -ForegroundColor Yellow
        Write-Host "====================" -ForegroundColor Yellow
        Write-Host "`nServers:" -ForegroundColor Yellow
        Write-Host "  alc1-6      Alchemy servers [P, U for 1,2,4,6]" -ForegroundColor Cyan
        Write-Host "  bench-sf    SF Bench server" -ForegroundColor Cyan
        Write-Host "  bench-cw    CW Dev Bench" -ForegroundColor Cyan
        Write-Host "  bench-stag  Staging Bench" -ForegroundColor Cyan
        Write-Host "  bench-jana  jananthini.shuresh's bench box" -ForegroundColor Cyan
        Write-Host "`nUsage (Download - default):" -ForegroundColor Yellow
        Write-Host "  xrsync -server <srv> -src <remote> -des <local> [-u P|U] [-v] [-del] [-dry]" -ForegroundColor White
        Write-Host "`nUsage (Upload):" -ForegroundColor Yellow
        Write-Host "  xrsync -server <srv> -src <local> -des <remote> -up [-v] [-del] [-dry]" -ForegroundColor White
        Write-Host "`nFlags:" -ForegroundColor Yellow
        Write-Host "  -u P|U      Service account (P=svc_dat_alchemy, U=svc_dat_alche_u)" -ForegroundColor White
        Write-Host "  -v          Verbose output" -ForegroundColor White
        Write-Host "  -del        Delete extraneous files from destination" -ForegroundColor White
        Write-Host "  -dry        Dry run (show what would be done)" -ForegroundColor White
        Write-Host "  -exclude    Exclude pattern (e.g., '*.log')" -ForegroundColor White
        Write-Host "`nExamples:" -ForegroundColor Yellow
        Write-Host "  # Download from alc1" -ForegroundColor DarkGray
        Write-Host "  xrsync -server alc1 -src /sf/data/dir/ -des C:\local\" -ForegroundColor White
        Write-Host "`n  # Download as svc_dat_alchemy with dry run" -ForegroundColor DarkGray
        Write-Host "  xrsync -server alc1 -u P -src /sf/data/dir/ -des C:\local\ -dry" -ForegroundColor White
        Write-Host "`n  # Upload with delete" -ForegroundColor DarkGray
        Write-Host "  xrsync -server alc2 -src C:\local\dir\ -des /remote/ -up -del" -ForegroundColor White
        Write-Host "`n  # Exclude pattern" -ForegroundColor DarkGray
        Write-Host "  xrsync -server alc1 -src /sf/data/ -des C:\local\ -exclude '*.log'" -ForegroundColor White
        return
    }

    # Parse server
    $sshHost = $null
    $serverNum = $null
    if ($server -match '^alc(\d)$') {
        $serverNum = $Matches[1]
        if ($alcServers.ContainsKey($serverNum)) {
            $sshHost = $alcServers[$serverNum]

            # Handle service account
            if (-not [string]::IsNullOrEmpty($u)) {
                $u = $u.ToUpper()
                if ($u -eq "P" -or $u -eq "U") {
                    if ($alcSvcAccounts.ContainsKey($serverNum)) {
                        $sshHost = "${sshHost}_svc$u"
                    } else {
                        Write-Host "Server alc$serverNum does not have service accounts" -ForegroundColor Red
                        return
                    }
                } else {
                    Write-Host "Invalid user: $u (use P or U)" -ForegroundColor Red
                    return
                }
            }
        }
    } elseif ($server -match '^bench-(\w+)$') {
        $alias = $Matches[1]
        if ($benchServers.ContainsKey($alias)) {
            $sshHost = $benchServers[$alias]
        }
        elseif($alias -match '^sli-(\w+)$') {
            $sliAlias = $Matches[1]
            if ($sliAlias -eq "dev") {
                $sshHost = "sli-dev"
            } elseif ($sliAlias -eq "prod") {
                $sshHost = "sli-prod"
            }
        }
    }

    if (-not $sshHost) {
        Write-Host "Unknown server: $server" -ForegroundColor Red
        Write-Host "Use: alc1-6, bench-sf, bench-cw, bench-stag, sli-dev, sli-prod " -ForegroundColor Yellow
        return
    }

    # Validate src and des
    if ([string]::IsNullOrEmpty($src) -or [string]::IsNullOrEmpty($des)) {
        Write-Host "Error: Both -src and -des are required" -ForegroundColor Red
        return
    }

    # Build rsync command
    $rsyncArgs = @("-avz", "-e", "ssh")
    if ($v) { $rsyncArgs += "--progress" }
    if ($del) { $rsyncArgs += "--delete" }
    if ($dry) { $rsyncArgs += "--dry-run" }
    if (-not [string]::IsNullOrEmpty($exclude)) { $rsyncArgs += "--exclude=$exclude" }

    if ($up) {
        # Upload: local -> remote
        $localPath = $src
        $remotePath = "${sshHost}:$des"
        Write-Host "Syncing to $sshHost..." -ForegroundColor Cyan
        Write-Host "  $src -> $des" -ForegroundColor DarkGray
        if ($dry) { Write-Host "  (DRY RUN)" -ForegroundColor Yellow }
        rsync @rsyncArgs $localPath $remotePath
    } else {
        # Download: remote -> local (default)
        $remotePath = "${sshHost}:$src"
        $localPath = $des
        Write-Host "Syncing from $sshHost..." -ForegroundColor Cyan
        Write-Host "  $src -> $des" -ForegroundColor DarkGray
        if ($dry) { Write-Host "  (DRY RUN)" -ForegroundColor Yellow }
        rsync @rsyncArgs $remotePath $localPath
    }

    if ($LASTEXITCODE -eq 0) {
        Write-Host "Sync complete!" -ForegroundColor Green
    } else {
        Write-Host "Sync failed (exit code: $LASTEXITCODE)" -ForegroundColor Red
    }
}


# EC2 devHub instance - start/stop/status
function devhub {
    param(
        [string]$Action,        # on, off, status, ip
        [string]$u = "thanu"    # User: thanu (default) or jana
    )

    # User -> instance mapping
    $instances = @{
        "thanu" = "i-08f7004eaf540c0da"
        "jana"  = "i-06b7c299b7199820d"
    }

    $u = $u.ToLower()
    if (-not $instances.ContainsKey($u)) {
        Write-Host "Unknown user: $u (available: $($instances.Keys -join ', '))" -ForegroundColor Red
        return
    }

    $instanceId = $instances[$u]
    $awsProfile = "us-west-2"
    $region     = "us-west-2"

    function Get-DevHubState {
        $json = aws ec2 describe-instances `
            --profile $awsProfile --region $region `
            --instance-ids $instanceId `
            --query "Reservations[0].Instances[0].{State:State.Name,PublicIp:PublicIpAddress,PublicDns:PublicDnsName,PrivateIp:PrivateIpAddress,Type:InstanceType}" `
            --output json 2>&1 | Out-String
        if ($LASTEXITCODE -ne 0) {
            Write-Host "AWS call failed:" -ForegroundColor Red
            Write-Host $json -ForegroundColor DarkRed
            return $null
        }
        return ($json | ConvertFrom-Json)
    }

    function Show-DevHubState {
        param($s)
        if ($null -eq $s) { return }
        $color = switch ($s.State) {
            "running"  { "Green" }
            "stopped"  { "DarkGray" }
            "pending"  { "Yellow" }
            "stopping" { "Yellow" }
            default    { "Cyan" }
        }
        Write-Host "`ndevHub [$u] ($instanceId)" -ForegroundColor Yellow
        Write-Host "  State    : $($s.State)" -ForegroundColor $color
        Write-Host "  Type     : $($s.Type)" -ForegroundColor Cyan
        Write-Host "  PublicIP : $($s.PublicIp)" -ForegroundColor Cyan
        Write-Host "  PublicDNS: $($s.PublicDns)" -ForegroundColor Cyan
        Write-Host "  PrivateIP: $($s.PrivateIp)" -ForegroundColor Cyan
    }

    if ([string]::IsNullOrEmpty($Action)) {
        Show-DevHubState (Get-DevHubState)
        Write-Host "`nUsage:" -ForegroundColor Yellow
        Write-Host "  devhub                       Show current state (default user: thanu)" -ForegroundColor White
        Write-Host "  devhub on                    Start instance (waits until running)" -ForegroundColor White
        Write-Host "  devhub off                   Stop instance" -ForegroundColor White
        Write-Host "  devhub ip                    Show public IP/DNS" -ForegroundColor White
        Write-Host "  devhub status                Same as no args" -ForegroundColor White
        Write-Host "  devhub <action> -u <user>    Target a specific user's instance" -ForegroundColor White
        Write-Host "`nUsers:" -ForegroundColor Yellow
        foreach ($k in $instances.Keys) {
            Write-Host ("  {0,-6} -> {1}" -f $k, $instances[$k]) -ForegroundColor Cyan
        }
        Write-Host "`nExample: devhub on -u jana" -ForegroundColor DarkGray
        return
    }

    switch ($Action.ToLower()) {
        "on" {
            $s = Get-DevHubState
            if ($null -eq $s) { return }
            if ($s.State -eq "running") {
                Write-Host "Already running." -ForegroundColor Green
                Show-DevHubState $s
                return
            }
            if ($s.State -eq "pending") {
                Write-Host "Already starting, waiting for running..." -ForegroundColor Yellow
                aws ec2 wait instance-running --profile $awsProfile --region $region --instance-ids $instanceId
                Show-DevHubState (Get-DevHubState)
                return
            }
            if ($s.State -in @("stopping","shutting-down")) {
                Write-Host "Instance is $($s.State); waiting for stopped before starting..." -ForegroundColor Yellow
                aws ec2 wait instance-stopped --profile $awsProfile --region $region --instance-ids $instanceId
                if ($LASTEXITCODE -ne 0) { Write-Host "wait instance-stopped failed" -ForegroundColor Red; return }
            }
            if ($s.State -eq "terminated") {
                Write-Host "Instance is terminated and cannot be started." -ForegroundColor Red
                return
            }
            Write-Host "Starting $instanceId..." -ForegroundColor Cyan
            aws ec2 start-instances --profile $awsProfile --region $region --instance-ids $instanceId | Out-Null
            if ($LASTEXITCODE -ne 0) { Write-Host "start-instances failed" -ForegroundColor Red; return }
            Write-Host "Waiting for running state..." -ForegroundColor DarkGray
            aws ec2 wait instance-running --profile $awsProfile --region $region --instance-ids $instanceId
            if ($LASTEXITCODE -ne 0) { Write-Host "wait failed" -ForegroundColor Red; return }
            Show-DevHubState (Get-DevHubState)
        }
        "off" {
            $s = Get-DevHubState
            if ($null -eq $s) { return }
            if ($s.State -eq "stopped") {
                Write-Host "Already stopped." -ForegroundColor DarkGray
                return
            }
            if ($s.State -eq "stopping") {
                Write-Host "Already stopping, waiting for stopped..." -ForegroundColor Yellow
                aws ec2 wait instance-stopped --profile $awsProfile --region $region --instance-ids $instanceId
                Show-DevHubState (Get-DevHubState)
                return
            }
            if ($s.State -eq "pending") {
                Write-Host "Instance is pending; waiting for running before stopping..." -ForegroundColor Yellow
                aws ec2 wait instance-running --profile $awsProfile --region $region --instance-ids $instanceId
            }
            Write-Host "Stopping $instanceId..." -ForegroundColor Cyan
            aws ec2 stop-instances --profile $awsProfile --region $region --instance-ids $instanceId | Out-Null
            if ($LASTEXITCODE -ne 0) { Write-Host "stop-instances failed" -ForegroundColor Red; return }
            Show-DevHubState (Get-DevHubState)
        }
        "status" { Show-DevHubState (Get-DevHubState) }
        "ip" {
            $s = Get-DevHubState
            if ($null -eq $s) { return }
            if ([string]::IsNullOrEmpty($s.PublicIp)) {
                Write-Host "No public IP (state: $($s.State))" -ForegroundColor Yellow
            } else {
                Write-Host "$($s.PublicIp)  $($s.PublicDns)" -ForegroundColor Cyan
            }
        }
        default {
            Write-Host "Unknown action: $Action (use on, off, status, ip)" -ForegroundColor Red
        }
    }
}

$ChocolateyProfile = "$env:ChocolateyInstall\helpers\chocolateyProfile.psm1"
if (Test-Path($ChocolateyProfile)) {
  Import-Module "$ChocolateyProfile"
}

# =============================================================================
#  Per-device overrides (NOT committed - see .gitignore).
#  Put machine-specific settings/aliases in  shellrc\windows\local.ps1
#  e.g.  $env:AWS_PROFILE = "..."   or   Set-Alias ...
# =============================================================================
$localOverride = Join-Path $PSScriptRoot 'local.ps1'
if (Test-Path $localOverride) { . $localOverride }
