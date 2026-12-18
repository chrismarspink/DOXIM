$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath $PSScriptRoot
try {
    foreach ($line in Get-Content -LiteralPath 'ASSETS.sha256' -Encoding UTF8) {
        if ($line -notmatch '^([a-f0-9]{64})  (.+)$') { throw 'Invalid hash manifest' }
        $expected = $Matches[1]
        $file = $Matches[2]
        if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $expected) { throw "Hash mismatch $file" }
    }
    Set-Location -LiteralPath 'src'
    go test ./content
    if ($LASTEXITCODE) { throw 'Unit tests failed' }
    go build -buildvcs=false -trimpath -ldflags '-s -w' -o ../engine/doxim.exe .
    if ($LASTEXITCODE) { throw 'Build failed' }
} finally {
    Pop-Location
}
