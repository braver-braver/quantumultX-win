# Integration test for a disposable GitHub-hosted Windows runner only.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') {
    throw 'This check requires an isolated GitHub-hosted runner.'
}
$name = 'SingDeskCore'
if (Get-Service -Name $name -ErrorAction SilentlyContinue) {
    throw 'A SingDesk service already exists.'
}
$dir = Join-Path $env:ProgramData ("SingDesk-CI-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $dir | Out-Null
$exe = Join-Path $dir 'singdesk-core.exe'
$core = Join-Path $dir 'sing-box.exe'
$profilePath = Join-Path $dir 'loopback.json'
$owner = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
$created = $false
try {
    Copy-Item -LiteralPath .\singdesk-core.exe -Destination $exe
    Copy-Item -LiteralPath $env:SING_BOX -Destination $core
    Copy-Item -LiteralPath .\testdata\loopback.json -Destination $profilePath
    $command = '"{0}" service -core "{1}" -config "{2}" -owner-sid {3}' -f $exe, $core, $profilePath, $owner
    sc.exe create $name binPath= $command start= demand obj= 'NT AUTHORITY\LocalService'
    if ($LASTEXITCODE -ne 0) { throw 'Cannot create test service' }
    $created = $true
    Start-Service -Name $name
    $initial = & $exe ctl status | ConvertFrom-Json
    if ($initial.state -ne 'stopped') { throw 'Expected an idle controller' }
    $running = & $exe ctl start | ConvertFrom-Json
    if ($running.state -ne 'running' -or !$running.pid) { throw 'Core failed to start' }
    $child = Get-Process -Id $running.pid
    $ready = $false
    for ($i=0; $i -lt 40; $i++) {
        try {
            $v = Invoke-RestMethod -Uri 'http://127.0.0.1:19097/version' -Headers @{ Authorization = 'Bearer demo' } -TimeoutSec 2 -MaximumRedirection 0 -NoProxy
            if ($v.version -like 'sing-box *') { $ready = $true; break }
        } catch { Start-Sleep -Milliseconds 150 }
    }
    if (!$ready) { throw 'No Clash API response from the service' }
    Stop-Service -Name $name
    if (!$child.WaitForExit(5000)) { throw 'SCM stop left the core running' }
    Write-Output 'LocalService started, accepted user control and reaped the core on SCM stop.'
} finally {
    if ($created) {
        Stop-Service -Name $name -ErrorAction SilentlyContinue
        sc.exe delete $name
    }
    foreach ($file in @($exe, $core, $profilePath)) {
        if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file }
    }
    Remove-Item -LiteralPath $dir
}
