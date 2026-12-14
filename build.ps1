$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
$previousOS = $env:GOOS
$previousArch = $env:GOARCH
$previousCgo = $env:CGO_ENABLED
try {
    $env:CGO_ENABLED = '0'
    $targets = @(
        @{ OS = 'windows'; Arch = 'amd64'; Name = 'OllamaManager.exe' },
        @{ OS = 'linux'; Arch = 'amd64'; Name = 'ollama-manager-linux-amd64' },
        @{ OS = 'darwin'; Arch = 'arm64'; Name = 'ollama-manager-macos-arm64' }
    )
    foreach ($target in $targets) {
        $env:GOOS = $target.OS
        $env:GOARCH = $target.Arch
        go build -trimpath '-ldflags=-s -w' -o "dist/$($target.Name)" .
        if ($LASTEXITCODE -ne 0) { throw "Falló la compilación para $($target.OS)/$($target.Arch)" }
    }
} finally {
    $env:GOOS = $previousOS
    $env:GOARCH = $previousArch
    $env:CGO_ENABLED = $previousCgo
    Pop-Location
}
