$ErrorActionPreference = "Stop"

$Repo = "mrpunkdasilva/fulgur-cli"
$InstallDir = if ($env:FULGUR_INSTALL_DIR) { $env:FULGUR_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\fulgur" }
$BinaryName = "fulgur.exe"

$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "ARM64" { "arm64" }
    default { "amd64" }
}

function Add-ToUserPath($Dir) {
    $CurrentPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (-not $CurrentPath) { $CurrentPath = "" }
    $Parts = $CurrentPath -split ";" | Where-Object { $_ -ne "" }
    if ($Parts -notcontains $Dir) {
        $NewPath = ($Parts + $Dir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        Write-Host "Added $Dir to User PATH (restart terminal to apply)."
    }
    if (($env:Path -split ";") -notcontains $Dir) {
        $env:Path = "$env:Path;$Dir"
    }
}

Write-Host "Installing Fulgur (windows/$Arch)..."
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

$Asset = "fulgur_windows_$Arch.zip"
$Url = "https://github.com/$Repo/releases/latest/download/$Asset"
$TempDir = Join-Path $env:TEMP ("fulgur-" + [Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $TempDir | Out-Null

$Installed = $false
try {
    $ZipPath = Join-Path $TempDir $Asset
    Invoke-WebRequest -Uri $Url -OutFile $ZipPath -UseBasicParsing
    Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force
    Copy-Item (Join-Path $TempDir $BinaryName) (Join-Path $InstallDir $BinaryName) -Force
    Write-Host "Installed $BinaryName from GitHub Release to $InstallDir\$BinaryName"
    $Installed = $true
} catch {
    Write-Host "No prebuilt release archive found; trying 'go install'..."
} finally {
    Remove-Item -Recurse -Force -Path $TempDir -ErrorAction SilentlyContinue
}

if (-not $Installed) {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        Write-Error "No prebuilt release found and Go is not installed. Install Go 1.23+ or download from GitHub Releases."
        exit 1
    }
    & go install "github.com/$Repo@latest"
    $GoPathBin = Join-Path (& go env GOPATH) "bin"
    Copy-Item (Join-Path $GoPathBin $BinaryName) (Join-Path $InstallDir $BinaryName) -Force
    Write-Host "Installed $BinaryName via Go to $InstallDir\$BinaryName"
}

Add-ToUserPath $InstallDir
Write-Host ""
Write-Host "Done! Run: fulgur --help"
