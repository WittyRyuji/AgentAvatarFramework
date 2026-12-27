param(
    [string]$AafBinary = '',
    [string]$CodexCommand = 'codex',
    [string]$CodexHome = $env:CODEX_HOME,
    [string]$OutputDir = ''
)

$ErrorActionPreference = 'Stop'
if (-not $AafBinary) { $AafBinary = Join-Path $env:LOCALAPPDATA 'AAF\bin\aaf.exe' }
if (-not $CodexHome) { $CodexHome = Join-Path $env:USERPROFILE '.codex' }
if (-not $OutputDir) { $OutputDir = Join-Path $env:LOCALAPPDATA 'AAF\adapters' }
if (-not (Test-Path -LiteralPath $AafBinary -PathType Leaf)) { throw "AAF CLI not found: $AafBinary" }
if (-not (Get-Command $CodexCommand -ErrorAction SilentlyContinue)) { throw "Codex CLI not found: $CodexCommand" }

$previousCodexHome = $env:CODEX_HOME
try {
    $env:CODEX_HOME = $CodexHome
    & $AafBinary install codex --out $OutputDir --bin $AafBinary
    if ($LASTEXITCODE -ne 0) { throw 'AAF plugin export failed; existing hooks were not changed.' }
    & $CodexCommand plugin marketplace add (Join-Path $OutputDir 'codex')
    if ($LASTEXITCODE -ne 0) { throw 'Codex marketplace registration failed; existing hooks were not changed.' }
    & $CodexCommand plugin add 'aaf-codex@agent-avatar-framework'
    if ($LASTEXITCODE -ne 0) { throw 'Codex plugin installation failed; existing hooks were not changed.' }

    # Remove only direct legacy AAF lifecycle commands, and only after installation succeeds.
    # Other handlers, matcher settings, CodeGraph, notify and hook trust are left alone.
    $hooksPath = Join-Path $CodexHome 'hooks.json'
    if (Test-Path -LiteralPath $hooksPath) {
        $original = Get-Content -Raw -LiteralPath $hooksPath | ConvertFrom-Json
        $removed = 0
        $legacyCommand = '(?i)^(?:&\s+)?(?:"[^"\r\n]*[\\/]aaf(?:\.exe)?"|''[^''\r\n]*[\\/]aaf(?:\.exe)?''|[^\s"'']*[\\/]aaf(?:\.exe)?|["'']?aaf(?:\.exe)?["'']?)\s+hook\s+codex\s+(?:SessionStart|UserPromptSubmit|PreToolUse|PostToolUse|PermissionRequest|Stop)\s*$'
        if ($original.hooks) {
            foreach ($event in @($original.hooks.PSObject.Properties)) {
                $groups = @()
                foreach ($group in @($event.Value)) {
                    $kept = @()
                    foreach ($handler in @($group.hooks)) {
                        $commands = @($handler.command, $handler.commandWindows) | Where-Object { $_ }
                        if ($handler.type -eq 'command' -and $commands.Count -gt 0 -and
                            @($commands | Where-Object { $_ -notmatch $legacyCommand }).Count -eq 0) {
                            $removed++
                        } else { $kept += $handler }
                    }
                    if ($kept.Count -gt 0) {
                        $group.hooks = @($kept)
                        $groups += $group
                    }
                }
                if ($groups.Count -gt 0) { $event.Value = @($groups) }
                else { $original.hooks.PSObject.Properties.Remove($event.Name) }
            }
        }
        if ($removed -gt 0) {
            $backupPath = "$hooksPath.before-aaf-plugin-$([Guid]::NewGuid().ToString('N')).bak"
            Copy-Item -LiteralPath $hooksPath -Destination $backupPath
            $json = $original | ConvertTo-Json -Depth 100
            [System.IO.File]::WriteAllText($hooksPath, $json + [Environment]::NewLine, [System.Text.UTF8Encoding]::new($false))
            Write-Host "[AAF] Migrated $removed legacy handlers; backup: $backupPath"
        }
    }
} finally {
    $env:CODEX_HOME = $previousCodexHome
}
Write-Host '[AAF] Plugin installed. Restart Codex Desktop and review AAF under Settings > Hooks.'
