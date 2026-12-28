# Install just the CLI for the current Windows user from a TermKit checkout.
$ErrorActionPreference = 'Stop'
$bin = Join-Path $env:LOCALAPPDATA 'Programs\TermKit\bin'
$exe = Join-Path $bin 'termkit.exe'
$go = Join-Path $PSScriptRoot '.tools\go\bin\go.exe'
if (!(Test-Path -LiteralPath $go)) { $go = (Get-Command go.exe).Source }
New-Item -ItemType Directory -Path $bin -Force | Out-Null
Push-Location $PSScriptRoot
try {
    & $go build -ldflags "-X 'main.localGo=$go'" -o $exe ./cmd/termkit
    if ($LASTEXITCODE) { throw 'TermKit build failed.' }
} finally { Pop-Location }

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($bin -notin ($userPath -split ';')) {
    [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $bin), 'User')
}
if ($bin -notin ($env:Path -split ';')) { $env:Path += ';' + $bin }
Write-Output "Installed $exe"
& $exe list
