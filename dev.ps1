param(
    [ValidateSet('run','build','test','demo')]
    [string]$Action = 'run',
    [string]$Nsh = 'nsh'
)
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    switch ($Action) {
        'test' { & node --experimental-strip-types --test client.test.ts }
        'demo' { & node demo.mjs }
        'build' { & $Nsh build App.tsx }
        'run' { & $Nsh run App.tsx }
    }
    if ($LASTEXITCODE -ne 0) { throw "$Action failed ($LASTEXITCODE)" }
} finally {
    Pop-Location
}
