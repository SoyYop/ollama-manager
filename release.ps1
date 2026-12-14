param([string]$Version = 'v1.1.0')

$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^v\d+\.\d+\.\d+$') { throw 'Expected a version such as v1.0.0' }
Push-Location $PSScriptRoot
try {
    & ./notices.ps1
    & ./build.ps1
    $releaseRoot = Join-Path $PSScriptRoot "release/$Version"
    New-Item -ItemType Directory -Path $releaseRoot -Force | Out-Null
    $targets = @(
        @{ Platform = 'windows_amd64'; Source = 'OllamaManager.exe'; Binary = 'OllamaManager.exe'; Extension = 'zip' },
        @{ Platform = 'linux_amd64'; Source = 'ollama-manager-linux-amd64'; Binary = 'ollama-manager'; Extension = 'tar.gz' },
        @{ Platform = 'macos_arm64'; Source = 'ollama-manager-macos-arm64'; Binary = 'ollama-manager'; Extension = 'tar.gz' }
    )
    $checksums = @()
    foreach ($target in $targets) {
        $stage = Join-Path $releaseRoot $target.Platform
        New-Item -ItemType Directory -Path $stage -Force | Out-Null
        Copy-Item -LiteralPath "dist/$($target.Source)" -Destination (Join-Path $stage $target.Binary) -Force
        foreach ($document in @('README.md', 'README.es.md', 'LICENSE', 'THIRD_PARTY_NOTICES.md')) {
            Copy-Item -LiteralPath $document -Destination $stage -Force
        }
        $name = "ollama-manager_${Version}_$($target.Platform).$($target.Extension)"
        $archive = Join-Path $releaseRoot $name
        if ($target.Extension -eq 'zip') {
            Compress-Archive -Path "$stage/*" -DestinationPath $archive -Force
        } else {
            tar -czf $archive -C $stage .
            if ($LASTEXITCODE -ne 0) { throw "Archive creation failed: $name" }
        }
        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        $checksums += "$hash  $name"
    }
    [System.IO.File]::WriteAllLines((Join-Path $releaseRoot 'SHA256SUMS.txt'), [string[]]$checksums, [System.Text.UTF8Encoding]::new($false))
    Write-Output "Release packages: $releaseRoot"
} finally {
    Pop-Location
}
