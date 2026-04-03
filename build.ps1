param(
    [string]$Version
)

$ErrorActionPreference = "Stop"

$App = "flac2mp3"
$BuildDir = "build"

if (-not $Version) {
    try {
        $Version = git describe --tags --always --dirty 2>$null
    } catch {}
    if (-not $Version) { $Version = "dev" }
}

if (Test-Path $BuildDir) { Remove-Item -Recurse -Force $BuildDir }
New-Item -ItemType Directory -Path $BuildDir | Out-Null

$LdFlags = "-s -w -X main.version=$Version"

$Targets = @(
    @{ OS = "windows"; Arch = "amd64" },
    @{ OS = "windows"; Arch = "arm64" }
)

foreach ($Target in $Targets) {
    $os = $Target.OS
    $arch = $Target.Arch
    $output = Join-Path $BuildDir "$App-$os-$arch"
    if ($os -eq "windows") { $output += ".exe" }

    Write-Host "Building $os/$arch..."
    $env:GOOS = $os
    $env:GOARCH = $arch
    go build -ldflags $LdFlags -o $output .
    if ($LASTEXITCODE -ne 0) { throw "Build failed for $os/$arch" }
}

Remove-Item Env:GOOS
Remove-Item Env:GOARCH

Write-Host ""
Write-Host "Build complete:"
Get-ChildItem $BuildDir | Format-Table Name, @{Name="Size"; Expression={"{0:N0} KB" -f ($_.Length / 1KB)}} -AutoSize
