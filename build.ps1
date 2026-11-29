# Build the standalone git-picker binary.
#
#   .\build.ps1
#
# The result is bin\git-picker.exe: a single file with no runtime
# dependencies, which is what makes it start in tens of milliseconds.
# That is the folder git-picker.cmd looks in, so the launcher finds it.

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$bin = Join-Path $PSScriptRoot 'bin'
if (-not (Test-Path $bin)) {
	New-Item -ItemType Directory -Path $bin | Out-Null
}

# -s -w drop the symbol table and the debug info. The program gets no
# smaller in any way that matters, but the file does.
go build -ldflags "-s -w" -o (Join-Path $bin 'git-picker.exe') .

Write-Host ("Built {0} ({1:N1} KB)" -f (Join-Path $bin 'git-picker.exe'), ((Get-Item (Join-Path $bin 'git-picker.exe')).Length / 1KB))
