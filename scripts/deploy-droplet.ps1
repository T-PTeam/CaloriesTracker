param(
  [string]$HostName = "68.183.77.29",
  [string]$User = "root",
  [string]$RemoteDir = "/opt/calories-tracker",
  [string]$SshKey = "$env:USERPROFILE\.ssh\id_rsa",
  [string]$EnvFile = ""
)

$ErrorActionPreference = "Stop"
$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
Set-Location $Root

if (-not $EnvFile) {
  if (Test-Path ".env.droplet") {
    $EnvFile = ".env.droplet"
  }
  elseif (Test-Path ".env") {
    $EnvFile = ".env"
  }
  else {
    throw "Missing .env.droplet or .env - create from .env.prod.example first."
  }
}

$envText = Get-Content $EnvFile -Raw
if ($envText -match "sk-your-openai-key|123456:replace-me|replace-with-strong") {
  throw "Refusing deploy: $EnvFile still has placeholder secrets."
}

if (-not (Test-Path $SshKey)) {
  throw "SSH key not found: $SshKey"
}

$sshOpts = @(
  "-i", $SshKey,
  "-o", "StrictHostKeyChecking=accept-new",
  "-o", "IdentitiesOnly=yes"
)

Write-Host "Deploying to ${User}@${HostName}:${RemoteDir}"
Write-Host "Leaving other projects (e.g. cashnove) untouched."

& ssh @sshOpts "${User}@${HostName}" "mkdir -p '$RemoteDir'"
if ($LASTEXITCODE -ne 0) { throw "ssh mkdir failed" }

$staging = Join-Path $env:TEMP ("calories-tracker-deploy-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $staging | Out-Null
$archive = $null

try {
  $skipNames = @(
    ".git",
    "web",
    ".cursor",
    ".env",
    ".env.droplet",
    ".env.local",
    ".env.prod",
    "node_modules",
    "dist"
  )

  Get-ChildItem -Force | ForEach-Object {
    if ($skipNames -contains $_.Name) {
      if ($_.Name -eq "web") {
        $webDest = Join-Path $staging "web"
        New-Item -ItemType Directory -Path $webDest | Out-Null
        Get-ChildItem (Join-Path $_.FullName "*") -Force | Where-Object {
          $_.Name -notin @("node_modules", "dist")
        } | ForEach-Object {
          Copy-Item $_.FullName -Destination (Join-Path $webDest $_.Name) -Recurse -Force
        }
      }
      return
    }
    if ($_.Name -like "*.test") { return }
    Copy-Item $_.FullName -Destination (Join-Path $staging $_.Name) -Recurse -Force
  }

  if (-not (Get-Command tar -ErrorAction SilentlyContinue)) {
    throw "tar is required (Windows 10+ usually has it)."
  }

  $archive = Join-Path $env:TEMP ("calories-tracker-" + [guid]::NewGuid().ToString("N") + ".tar")
  Push-Location $staging
  try {
    & tar -cf $archive *
    if ($LASTEXITCODE -ne 0) { throw "tar create failed" }
  }
  finally {
    Pop-Location
  }

  & scp @sshOpts $archive "${User}@${HostName}:/tmp/calories-tracker-deploy.tar"
  if ($LASTEXITCODE -ne 0) { throw "scp archive failed" }

  & scp @sshOpts $EnvFile "${User}@${HostName}:${RemoteDir}/.env"
  if ($LASTEXITCODE -ne 0) { throw "scp env failed" }

  $remoteScriptPath = Join-Path $env:TEMP ("calories-tracker-remote-" + [guid]::NewGuid().ToString("N") + ".sh")
  $remoteScript = @'
set -euo pipefail
mkdir -p __REMOTE_DIR__
tar -xf /tmp/calories-tracker-deploy.tar -C __REMOTE_DIR__
rm -f /tmp/calories-tracker-deploy.tar
cd __REMOTE_DIR__

if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sh
  systemctl enable --now docker
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "Docker Compose plugin is required"
  exit 1
fi

if [ ! -f /swapfile ]; then
  fallocate -l 2G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=2048
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
elif ! swapon --show | grep -q /swapfile; then
  swapon /swapfile || true
fi

docker compose -p calories-tracker -f docker-compose.prod.yml build web
docker compose -p calories-tracker -f docker-compose.prod.yml build api
docker compose -p calories-tracker -f docker-compose.prod.yml up -d --force-recreate
docker compose -p calories-tracker -f docker-compose.prod.yml ps
'@
  $remoteScript = $remoteScript.Replace("__REMOTE_DIR__", $RemoteDir)
  $remoteScript = ($remoteScript -replace "`r`n", "`n" -replace "`r", "`n").Trim() + "`n"
  $utf8NoBom = New-Object System.Text.UTF8Encoding $false
  [System.IO.File]::WriteAllText($remoteScriptPath, $remoteScript, $utf8NoBom)

  & scp @sshOpts $remoteScriptPath "${User}@${HostName}:/tmp/calories-tracker-remote.sh"
  if ($LASTEXITCODE -ne 0) { throw "scp remote script failed" }

  & ssh @sshOpts "${User}@${HostName}" "sed -i 's/\r$//' /tmp/calories-tracker-remote.sh && bash /tmp/calories-tracker-remote.sh && rm -f /tmp/calories-tracker-remote.sh"
  if ($LASTEXITCODE -ne 0) { throw "remote deploy failed" }

  Remove-Item $remoteScriptPath -Force -ErrorAction SilentlyContinue
}
finally {
  if ($archive) { Remove-Item $archive -Force -ErrorAction SilentlyContinue }
  Remove-Item $staging -Recurse -Force -ErrorAction SilentlyContinue
}

$webPort = "8088"
foreach ($line in Get-Content $EnvFile) {
  if ($line -match '^WEB_PORT=(.+)$') {
    $webPort = $Matches[1].Trim()
  }
}

Write-Host ""
Write-Host "App should be at http://${HostName}:${webPort}/"
Write-Host "Set Telegram webhook (HTTPS required)."
