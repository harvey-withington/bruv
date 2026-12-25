#requires -Version 5.1
<#
.SYNOPSIS
  Build BRUV and update the BRUV Server service on another Windows
  machine (a home server) over SSH.

.DESCRIPTION
  A push deploy. It builds the release locally (npm run release: bruv.exe,
  the desktop app; bruv-server.exe, BRUV Server alone; and their
  installers), copies both programs to the server, then over SSH stops the
  service, replaces the programs in its folder with those of the same name
  (keeping a .bak of each) and starts it again. A service installed before
  BRUV Server had a program of its own runs bruv.exe; bruv-server.exe
  beside it is what installs updates, and goes by its own version, so both
  are always replaced together. Windows can't replace a program that is
  running, hence stop, swap, start. If the swap fails, each .bak is put
  back and the service started.

  The build is a test build, named after the last release
  (scripts/version.mjs), so the server is offered the next release and can
  be updated to it from any device.

  Both installers are kept on the server too, in a folder in the SSH
  user's home (installers\bruv-2.0, beside the other apps' installers),
  one of each per deploy: BRUV Server's (bruv-server-amd64-installer.exe)
  as bruv-2-setup-<yyyy-MM-dd>-<NNN>.exe and the desktop app's
  (bruv-amd64-installer.exe) as bruv-2-desktop-setup-<yyyy-MM-dd>-<NNN>.exe,
  with the same number, counting up, the newest -KeepBuilds (6) of each
  kept. So the server always holds installers matching the service it
  runs, for its own computer and for the devices that use it, and a few
  to go back to. -SkipInstaller opts out.

  Where the program is on the server is read from the service itself
  (Win32_Service.PathName); nothing about the install is assumed.

  On the server, once:
    - OpenSSH Server on, and the SSH user a local Administrator (the swap
      touches Program Files and the service):
        Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0
        Start-Service sshd; Set-Service sshd -StartupType Automatic
    - BRUV installed with its server (the BRUV-Server-2 service exists).
    - Reachable from this machine (a tailnet, or the local network).

  What you don't want to pass each time can be in the environment:
    BRUV_DEPLOY_HOST, BRUV_DEPLOY_USER, BRUV_DEPLOY_BUILDS_DIR.

.EXAMPLE
  ./scripts/deploy-server.ps1 -RemoteHost homeserver.tailnet.ts.net -SshUser admin

.EXAMPLE
  # Deploy what was built last, without building again:
  ./scripts/deploy-server.ps1 -RemoteHost homeserver.ts.net -SkipBuild
#>
[CmdletBinding()]
param(
  [string]$RemoteHost = $env:BRUV_DEPLOY_HOST,
  [string]$SshUser    = $(if ($env:BRUV_DEPLOY_USER) { $env:BRUV_DEPLOY_USER } else { $env:USERNAME }),
  # BRUV 2.0's service (internal/daemon); BRUV 1.0's is BRUV-Server.
  [string]$ServiceName = 'BRUV-Server-2',
  # Asked after the deploy to see the new build answering (/version needs
  # no token). Give it for a server behind TLS (https, port 443).
  [string]$HealthUrl,
  # The folder, in the SSH user's home, that keeps the installers.
  [string]$RemoteBuildsDir = $(if ($env:BRUV_DEPLOY_BUILDS_DIR) { $env:BRUV_DEPLOY_BUILDS_DIR } else { 'installers\bruv-2.0' }),
  # How many installers to keep there; older ones are deleted.
  [ValidateRange(1, 1000)][int]$KeepBuilds = 6,
  [switch]$SkipBuild,     # deploy what is in app\build\bin already
  [switch]$SkipInstaller, # don't build or copy the installer
  [switch]$NoBackup,      # don't keep a .bak (not recommended)
  [switch]$Force          # don't ask before deploying
)

$ErrorActionPreference = 'Stop'
function Info($m) { Write-Host $m -ForegroundColor Cyan }
function Ok($m)   { Write-Host $m -ForegroundColor Green }
function Warn($m) { Write-Host $m -ForegroundColor Yellow }
function Die($m)  { Write-Host $m -ForegroundColor Red; exit 1 }

$scriptDir = if ($PSScriptRoot) { $PSScriptRoot } else { Split-Path -Parent $MyInvocation.MyCommand.Path }
$repoRoot = (Resolve-Path (Join-Path $scriptDir '..')).Path
$binDir = Join-Path $repoRoot 'app\build\bin'
$LocalExe = Join-Path $binDir 'bruv.exe'
$LocalServerExe = Join-Path $repoRoot 'app\build\server\bruv-server.exe'
# The server keeps both installers: BRUV Server's, and the desktop app's
# for the devices that use it (a per-user install, decision 0012).
$LocalInstaller = Join-Path $binDir 'bruv-server-amd64-installer.exe'
$LocalDesktopInstaller = Join-Path $binDir 'bruv-amd64-installer.exe'

if (-not $RemoteHost) {
  Die "No server to deploy to. Pass -RemoteHost <host>, or set `$env:BRUV_DEPLOY_HOST."
}
$Target = "$SshUser@$RemoteHost"
if (-not $HealthUrl) { $HealthUrl = "http://${RemoteHost}:9870/version" }

$version = ''
try { $version = "$(node (Join-Path $scriptDir 'version.mjs'))".Trim() } catch { }
if (-not $version) { $version = 'dev' }

# --- 1. Build (unless skipped) -------------------------------------------
if ($SkipBuild) {
  if (-not (Test-Path $LocalExe)) { Die "Nothing built at $LocalExe (drop -SkipBuild to build it)." }
  Info "Not building; deploying $LocalExe as it is"
} else {
  # npm run release stamps the build as $version, with the commit's
  # own date: a client compares that to notice a server older than it is.
  # It fails, rather than going on without one, when the installer was
  # asked for and NSIS is not there to make it.
  $releaseArgs = @('run', 'release')
  if ($SkipInstaller) { $releaseArgs += @('--', '--no-installer') }
  Info "Building BRUV $version$(if (-not $SkipInstaller) { ' and its installer' })..."
  Push-Location $repoRoot
  try {
    $env:RELEASE_VERSION = ''
    & npm @releaseArgs
    if ($LASTEXITCODE -ne 0) { Die "The build failed (exit $LASTEXITCODE). Without NSIS, pass -SkipInstaller." }
  } finally { Pop-Location }
  if (-not (Test-Path $LocalExe)) { Die "The build ended without $LocalExe." }
}
if (-not (Test-Path $LocalServerExe)) { Die "Nothing built at $LocalServerExe (drop -SkipBuild to build it)." }
$size = [math]::Round((Get-Item $LocalExe).Length / 1MB, 1)
Info "To deploy: $LocalExe ($size MB)"

# --- 2. Confirm -----------------------------------------------------------
if (-not $Force) {
  Warn "About to update the service '$ServiceName' on $Target (stop, replace the program, start)."
  $ans = Read-Host "Go ahead? [y/N]"
  if ($ans -notmatch '^(y|yes)$') { Die "Nothing was deployed." }
}

# --- 3. Copy the program to the server (the SSH user's home) --------------
Info "Copying the program to $Target ..."
& scp -o BatchMode=yes $LocalExe "${Target}:bruv-2-deploy.exe"
if ($LASTEXITCODE -ne 0) { Die "scp failed (exit $LASTEXITCODE). Is OpenSSH reachable on $RemoteHost?" }
& scp -o BatchMode=yes $LocalServerExe "${Target}:bruv-2-deploy-server.exe"
if ($LASTEXITCODE -ne 0) { Die "scp failed (exit $LASTEXITCODE). Is OpenSSH reachable on $RemoteHost?" }

# --- 3b. Keep the installer on the server, numbered ------------------------
# One file per deploy in $RemoteBuildsDir, numbered one higher than the
# highest there, the newest $KeepBuilds kept. This comes second to the
# service: a failure here warns and never stops the deploy.
function Invoke-RemotePS([string]$script) {
  $enc = [Convert]::ToBase64String([System.Text.Encoding]::Unicode.GetBytes($script))
  & ssh -o BatchMode=yes $Target "powershell -NoProfile -NonInteractive -EncodedCommand $enc"
}

$installerPushed = $null
$desktopPushed = $null
$buildRecord = $null
if ($SkipInstaller) {
  Info "Leaving the installer out (-SkipInstaller)."
} elseif (-not (Test-Path $LocalInstaller)) {
  Warn "No installer at ${LocalInstaller}: the server's builds are left as they are."
} else {
  $nextNumber = @'
$dir = Join-Path $env:USERPROFILE '__DIR__'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$max = 0
Get-ChildItem -LiteralPath $dir -Filter 'bruv-2-setup-*.exe' | ForEach-Object {
  if ($_.BaseName -match '-(\d+)$') { $n = [int]$matches[1]; if ($n -gt $max) { $max = $n } }
}
Write-Output ($max + 1)
'@
  $next = (Invoke-RemotePS $nextNumber.Replace('__DIR__', $RemoteBuildsDir) | Select-Object -Last 1)
  if ($LASTEXITCODE -ne 0 -or "$next" -notmatch '^\d+$') {
    Warn "Couldn't read the build number from ${Target}:${RemoteBuildsDir}: the installer was not copied."
  } else {
    $buildName = 'bruv-2-setup-{0}-{1:D3}.exe' -f (Get-Date -Format 'yyyy-MM-dd'), [int]$next
    $isize = [math]::Round((Get-Item $LocalInstaller).Length / 1MB, 1)
    Info "Copying the installer ($isize MB) to ${Target}:$RemoteBuildsDir/$buildName ..."
    & scp -o BatchMode=yes $LocalInstaller "${Target}:$RemoteBuildsDir/$buildName"
    if ($LASTEXITCODE -ne 0) {
      Warn "Copying the installer failed (exit $LASTEXITCODE); going on with the service."
    } else {
      $installerPushed = "$RemoteBuildsDir/$buildName"
      # The desktop app's, numbered as BRUV Server's.
      $desktopName = $buildName -replace '^bruv-2-setup-', 'bruv-2-desktop-setup-'
      if (-not (Test-Path $LocalDesktopInstaller)) {
        Warn "No desktop installer at ${LocalDesktopInstaller}: only BRUV Server's was copied."
      } else {
        $dsize = [math]::Round((Get-Item $LocalDesktopInstaller).Length / 1MB, 1)
        Info "Copying the desktop installer ($dsize MB) to ${Target}:$RemoteBuildsDir/$desktopName ..."
        & scp -o BatchMode=yes $LocalDesktopInstaller "${Target}:$RemoteBuildsDir/$desktopName"
        if ($LASTEXITCODE -ne 0) {
          Warn "Copying the desktop installer failed (exit $LASTEXITCODE); going on with the service."
        } else {
          $desktopPushed = "$RemoteBuildsDir/$desktopName"
        }
      }
      $prune = @'
$dir = Join-Path $env:USERPROFILE '__DIR__'
foreach ($kind in 'bruv-2-setup-', 'bruv-2-desktop-setup-') {
$builds = Get-ChildItem -LiteralPath $dir -Filter ($kind + '*.exe') |
  Where-Object { $_.BaseName -match '-(\d+)$' } |
  Sort-Object { [int]($_.BaseName -replace '^.*-(\d+)$', '$1') } -Descending
$builds | Select-Object -Skip __KEEP__ | ForEach-Object { Remove-Item -LiteralPath $_.FullName -Force; Write-Output "removed old build $($_.Name)" }
}
'@
      $pruned = @(Invoke-RemotePS $prune.Replace('__DIR__', $RemoteBuildsDir).Replace('__KEEP__', [string]$KeepBuilds))
      if ($LASTEXITCODE -ne 0) { Warn "Removing old builds failed (exit $LASTEXITCODE); they are left in place." }
      $pruned | ForEach-Object { Write-Host $_ }
      # One line of JSON for a build log.
      $buildRecord = [ordered]@{
        build   = [int]$next
        name    = $buildName
        date    = (Get-Date -Format 'yyyy-MM-dd')
        bytes   = (Get-Item $LocalInstaller).Length
        sha256  = (Get-FileHash -Algorithm SHA256 -LiteralPath $LocalInstaller).Hash.ToLower()
        path    = "$RemoteBuildsDir/$buildName"
        version = $version
        desktop = $desktopPushed
        removed = @($pruned | Where-Object { $_ -match '^removed old build (.+)$' } | ForEach-Object { $matches[1] })
      }
    }
  }
}

# --- 4. On the server: stop, back up, replace, start; put back on failure --
# A single-quoted here-string keeps every $ for the server's own shell;
# the two placeholders are filled in here. It is copied over as a file and
# run from it: encoded on the command line, as the short ones above are, it
# would be longer than the 8191 characters cmd takes.
$remote = @'
$ErrorActionPreference = 'Stop'
$svc = '__SVC__'
$DoBackup = __BACKUP__
$stagedDesktop = Join-Path $env:USERPROFILE 'bruv-2-deploy.exe'
$stagedServer = Join-Path $env:USERPROFILE 'bruv-2-deploy-server.exe'

$svcObj = Get-CimInstance Win32_Service -Filter "Name='$svc'" -ErrorAction Stop
if (-not $svcObj) { throw "the service '$svc' is not installed on this machine" }
if ($svcObj.PathName.Trim() -notmatch '^\s*"?(.+?\.exe)"?') { throw "could not read the program from the service's path: $($svcObj.PathName)" }
$exe = $matches[1]
Write-Output "on the server: $exe"
# Each program in the service's folder is replaced by the one of the same
# name: the one it runs, and the other where it is there.
$folder = Split-Path -Parent $exe
$swaps = @(
  @{ To = (Join-Path $folder 'bruv.exe'); From = $stagedDesktop },
  @{ To = (Join-Path $folder 'bruv-server.exe'); From = $stagedServer }
) | Where-Object { Test-Path -LiteralPath $_.To }
if (-not ($swaps | Where-Object { $_.To -eq $exe })) { throw "the service runs a program this can't replace: $exe" }
foreach ($s in $swaps) { if (-not (Test-Path -LiteralPath $s.From)) { throw "the copied program is missing at $($s.From)" } }

Write-Output "stopping $svc..."
Stop-Service -Name $svc -Force
(Get-Service $svc).WaitForStatus('Stopped', '00:00:45')
# Whatever else runs these same programs (a desktop app in the tray): only
# those at these paths, never another bruv.exe.
Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -and $swaps.To -contains $_.Path } | Stop-Process -Force -ErrorAction SilentlyContinue

# A file can stay held a moment after the service has stopped. A copy
# onto a held file fails before it writes anything, so trying again is
# safe and the program on disk stays whole.
function Copy-WithRetry([string]$src, [string]$dst) {
  for ($i = 1; $i -le 6; $i++) {
    try { Copy-Item -LiteralPath $src -Destination $dst -Force; return }
    catch {
      if ($i -eq 6) { throw }
      Write-Output "the file is held (attempt $i of 6); trying again in 2s..."
      Start-Sleep -Seconds 2
    }
  }
}

try {
  # Every backup is made before anything is replaced.
  if ($DoBackup) { foreach ($s in $swaps) { Copy-WithRetry $s.To "$($s.To).bak"; $s.Saved = $true; Write-Output "backed up to $($s.To).bak" } }
  foreach ($s in $swaps) { Copy-WithRetry $s.From $s.To; Write-Output "replaced $($s.To)" }
  Start-Service -Name $svc
  (Get-Service $svc).WaitForStatus('Running', '00:00:45')
  Write-Output "service running"
}
catch {
  Write-Output "FAILED: $($_.Exception.Message)"
  # Only a backup made just now: an older one is another build's.
  foreach ($s in ($swaps | Where-Object { $_.Saved })) {
    try { Copy-WithRetry "$($s.To).bak" $s.To; Write-Output "put the previous $($s.To) back" }
    catch { Write-Output "could not put the previous $($s.To) back; what is on disk was left as it is" }
  }
  # Never leave the server with nothing running: whatever happened, the
  # program on disk runs, so always try to start the service again.
  try {
    Start-Service -Name $svc
    (Get-Service $svc).WaitForStatus('Running', '00:00:30')
    Write-Output "service started again on the previous program"
  } catch {
    Write-Output "WARNING: the service could not be started; start it by hand: sc start $svc"
  }
  throw
}
finally { Remove-Item -LiteralPath $stagedDesktop, $stagedServer, $PSCommandPath -Force -ErrorAction SilentlyContinue }
Write-Output "OK"
'@
$remote = $remote.Replace('__SVC__', $ServiceName).Replace('__BACKUP__', $(if ($NoBackup) { '$false' } else { '$true' }))

Info "Deploying on $RemoteHost ..."
$swapScript = Join-Path ([IO.Path]::GetTempPath()) "bruv-2-deploy-$PID.ps1"
try {
  Set-Content -LiteralPath $swapScript -Value $remote -Encoding UTF8
  & scp -o BatchMode=yes $swapScript "${Target}:bruv-2-deploy.ps1"
  if ($LASTEXITCODE -ne 0) { Die "scp failed (exit $LASTEXITCODE). Nothing was changed on the server." }
} finally { Remove-Item -LiteralPath $swapScript -Force -ErrorAction SilentlyContinue }
& ssh -o BatchMode=yes $Target "powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -File bruv-2-deploy.ps1"
if ($LASTEXITCODE -ne 0) { Die "The deploy failed on the server (exit $LASTEXITCODE). The previous program was put back if there was a backup." }

# --- 5. See the new build answering ----------------------------------------
Info "Asking $HealthUrl ..."
$confirmed = $false
for ($i = 0; $i -lt 4; $i++) {
  Start-Sleep -Seconds 2
  try {
    $v = Invoke-RestMethod -Uri $HealthUrl -TimeoutSec 5
    Ok "The server is up: version=$($v.version) build_date=$($v.build_date)"
    $confirmed = $true
    break
  } catch { }
}
if (-not $confirmed) {
  Warn "Deployed and started, but $HealthUrl did not answer."
  Warn "For a server behind TLS, pass -HealthUrl https://$RemoteHost/version"
}
if ($installerPushed) {
  Ok "BRUV Server's installer is at ${Target}:$installerPushed (the newest $KeepBuilds are kept)"
  if ($desktopPushed) { Ok "The desktop app's installer is at ${Target}:$desktopPushed" }
  if ($buildRecord) { Write-Output ($buildRecord | ConvertTo-Json -Compress) }
}
Ok "Done."
