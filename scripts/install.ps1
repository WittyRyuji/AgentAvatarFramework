param(
    [string]$SourceDir = '',
    [switch]$NoShortcuts,
    [switch]$LaunchRuntime,
    [switch]$InstallCodexPlugin
)

$ErrorActionPreference = 'Stop'
$repoRoot = Split-Path -Parent $PSScriptRoot
if (-not $SourceDir) {
    $candidates = @(
        $PSScriptRoot,
        (Join-Path $repoRoot 'bin')
    )
    foreach ($c in $candidates) {
        if ((Test-Path (Join-Path $c 'aaf.exe')) -and (Test-Path (Join-Path $c 'aaf-runtime.exe')) -and (Test-Path (Join-Path $c 'aaf-studio.exe'))) {
            $SourceDir = $c
            break
        }
    }
}
if (-not $SourceDir) {
    & (Join-Path $PSScriptRoot 'build_all.ps1') -SkipTests
    $SourceDir = Join-Path $repoRoot 'bin'
}

$installBin = Join-Path $env:LOCALAPPDATA 'AAF\bin'
New-Item -ItemType Directory -Force -Path $installBin | Out-Null

# Stop running binaries if updating in place.
Get-Process aaf-runtime, aaf-studio -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 300

foreach ($exe in @('aaf.exe', 'aaf-runtime.exe', 'aaf-studio.exe')) {
    $src = Join-Path $SourceDir $exe
    if (-not (Test-Path $src)) {
        throw "Missing required binary: $src"
    }
    Copy-Item -Force $src (Join-Path $installBin $exe)
}

# Register %LOCALAPPDATA%\AAF\bin on User PATH idempotently.
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$parts = @()
if ($userPath) {
    $parts = $userPath -split ';' | Where-Object { $_.Trim() -ne '' }
}
$already = $parts | Where-Object { $_.TrimEnd('\').Equals($installBin.TrimEnd('\'), [System.StringComparison]::OrdinalIgnoreCase) }
if (-not $already) {
    $newPath = (($parts + $installBin) -join ';')
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
    $env:Path = "$env:Path;$installBin"
    Write-Host "[AAF] Added $installBin to User PATH"
}

if (-not $NoShortcuts) {
    $smDir = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Agent Avatar Framework'
    New-Item -ItemType Directory -Force -Path $smDir | Out-Null
    $shell = New-Object -ComObject WScript.Shell
    foreach ($sc in @(
        @{ Name = 'AAF Studio.lnk'; Target = (Join-Path $installBin 'aaf-studio.exe'); Desc = 'Launch Agent Avatar Framework Studio' },
        @{ Name = 'AAF Runtime.lnk'; Target = (Join-Path $installBin 'aaf-runtime.exe'); Desc = 'Launch Agent Avatar Framework Desktop Companion' }
    )) {
        $lnk = $shell.CreateShortcut((Join-Path $smDir $sc.Name))
        $lnk.TargetPath = $sc.Target
        $lnk.WorkingDirectory = $installBin
        $lnk.Description = $sc.Desc
        $lnk.Save()
    }
}

if ($InstallCodexPlugin) {
    & (Join-Path $PSScriptRoot 'install_codex_plugin.ps1') -AafBinary (Join-Path $installBin 'aaf.exe')
}

if ($LaunchRuntime) {
    Start-Process explorer.exe -ArgumentList "`"$(Join-Path $installBin 'aaf-runtime.exe')`""
}

Write-Host "[AAF] Installed binaries to $installBin"
