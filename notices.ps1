# Rebuild dependency notices from the modules used by this executable.
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $notice = [System.Text.StringBuilder]::new()
    [void]$notice.AppendLine('# Third-party notices')
    [void]$notice.AppendLine('This distribution includes the following Go modules and the Go runtime. Their license notices are reproduced below.')
    $modules = go list -deps -f '{{if .Module}}{{.Module.Path}}|{{.Module.Version}}|{{.Module.Dir}}{{end}}' . | Sort-Object -Unique
    if ($LASTEXITCODE -ne 0) { throw 'Could not list dependencies' }
    foreach ($entry in $modules) {
        if (-not $entry) { continue }
        $parts = $entry.Split('|')
        if (-not $parts[1]) { continue }
        $license = Get-ChildItem -LiteralPath $parts[2] -Filter 'LICENSE*' -File | Select-Object -First 1
        if (-not $license) { throw "Missing license for $($parts[0])" }
        [void]$notice.AppendLine("`n## $($parts[0]) $($parts[1])`n")
        [void]$notice.AppendLine('```text')
        [void]$notice.AppendLine([System.IO.File]::ReadAllText($license.FullName).Trim())
        [void]$notice.AppendLine('```')
    }
    $runtimeRoot = go env GOROOT
    [void]$notice.AppendLine("`n## Go runtime`n")
    [void]$notice.AppendLine('```text')
    [void]$notice.AppendLine([System.IO.File]::ReadAllText((Join-Path $runtimeRoot 'LICENSE')).Trim())
    [void]$notice.AppendLine('```')
    [System.IO.File]::WriteAllText((Join-Path $PSScriptRoot 'THIRD_PARTY_NOTICES.md'), $notice.ToString(), [System.Text.UTF8Encoding]::new($false))
} finally {
    Pop-Location
}
