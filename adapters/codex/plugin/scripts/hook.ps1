param(
    [Parameter(Mandatory = $true)]
    [ValidateSet('SessionStart', 'UserPromptSubmit', 'PreToolUse', 'PostToolUse', 'PermissionRequest', 'Stop')]
    [string]$EventName
)

# Hooks are fail-open: an absent/offline AAF must never block Codex.
$ErrorActionPreference = 'Stop'
try {
    [Console]::InputEncoding = [System.Text.UTF8Encoding]::new($false)
    $payload = [Console]::In.ReadToEnd()
    $pluginRoot = Split-Path -Parent $PSScriptRoot
    $settingsPath = Join-Path $pluginRoot 'settings.json'
    $aafBinary = ''
    if (Test-Path -LiteralPath $settingsPath) {
        $settings = Get-Content -Raw -LiteralPath $settingsPath | ConvertFrom-Json
        $aafBinary = $settings.aafBinary
    }
    if (-not $aafBinary -and $env:LOCALAPPDATA) {
        $aafBinary = Join-Path $env:LOCALAPPDATA 'AAF\bin\aaf.exe'
    }
    if (-not $aafBinary -or -not (Test-Path -LiteralPath $aafBinary -PathType Leaf)) {
        $aafCommand = Get-Command aaf -ErrorAction SilentlyContinue
        if (-not $aafCommand) { exit 0 }
        $aafBinary = $aafCommand.Source
    }
    # Explicit UTF-8 preserves Chinese prompts when Windows PowerShell pipes to Go.
    $OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    $payload | & $aafBinary hook codex $EventName | Out-Null
} catch {
    # No output is intentional: AAF diagnostics are not model context or hook decisions.
}
exit 0
