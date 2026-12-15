param(
    [switch]$PurgeData
)

$ErrorActionPreference = 'Stop'
$aafRoot = Join-Path $env:LOCALAPPDATA 'AAF'
$installBin = Join-Path $aafRoot 'bin'

Get-Process aaf-runtime, aaf-studio -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 300

# Remove Start Menu shortcuts.
$smDir = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Agent Avatar Framework'
if (Test-Path $smDir) {
    Remove-Item -Recurse -Force $smDir
}

# Remove User PATH entry.
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath) {
    $kept = ($userPath -split ';') | Where-Object {
        $_.Trim() -ne '' -and -not $_.TrimEnd('\').Equals($installBin.TrimEnd('\'), [System.StringComparison]::OrdinalIgnoreCase)
    }
    [Environment]::SetEnvironmentVariable('Path', ($kept -join ';'), 'User')
}

if ($PurgeData) {
    if (Test-Path $aafRoot) {
        Remove-Item -Recurse -Force $aafRoot
        Write-Host "[AAF] Removed binaries and user data at $aafRoot"
    }
} elseif (Test-Path $installBin) {
    Remove-Item -Recurse -Force $installBin
    Write-Host "[AAF] Removed binaries at $installBin (kept packs & config)"
}
