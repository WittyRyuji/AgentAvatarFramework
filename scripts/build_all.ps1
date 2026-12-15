param(
    [switch]$SkipTests,
    [switch]$WithChecksums
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $goExe = (Get-Command go -ErrorAction SilentlyContinue).Source
    if (-not $goExe -and (Test-Path 'C:\Users\Ryuji\go\go1.27.5\bin\go.exe')) {
        $goExe = 'C:\Users\Ryuji\go\go1.27.5\bin\go.exe'
    }
    if (-not $goExe) {
        throw 'Go toolchain not found on PATH'
    }

    if (-not $SkipTests) {
        Write-Host '[AAF] Running go vet + tests...'
        & $goExe vet ./...
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
        & $goExe test -count=1 ./...
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    }

    $binDir = Join-Path $root 'bin'
    New-Item -ItemType Directory -Force -Path $binDir | Out-Null

    Write-Host '[AAF] Building aaf.exe, aaf-runtime.exe, aaf-studio.exe...'
    & $goExe build -ldflags="-s -w" -o (Join-Path $binDir 'aaf.exe') ./apps/cli
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    & $goExe build -ldflags="-H windowsgui -s -w" -o (Join-Path $binDir 'aaf-runtime.exe') ./apps/runtime
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    & $goExe build -ldflags="-H windowsgui -s -w" -o (Join-Path $binDir 'aaf-studio.exe') ./apps/studio
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    if ($WithChecksums) {
        $sums = Get-ChildItem (Join-Path $binDir '*.exe') | ForEach-Object {
            $h = (Get-FileHash -Algorithm SHA256 $_.FullName).Hash.ToLowerInvariant()
            "$h  $($_.Name)"
        }
        Set-Content -Path (Join-Path $binDir 'SHA256SUMS.txt') -Value $sums -Encoding ascii
    }

    Write-Host "[AAF] Built cleanly into $binDir"
} finally {
    Pop-Location
}
