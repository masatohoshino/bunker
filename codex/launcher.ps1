# bunker's launcher for Codex on Windows. Codex runs a command in
# PowerShell, which cannot run the launcher beside this, a bash script; so
# on Windows codex/setup writes this, with Git Bash's path below filled in,
# as coord.ps1 and lead-digest.ps1, the paths bunker's Codex rules name
# there. It runs the launcher of its own name with Git Bash and hands it
# the arguments: unlike a .cmd, which cmd.exe parses again, it lets no
# argument run another program. noglob keeps Git Bash from expanding a
# *, {a,b} or ~ in an argument, which PowerShell 5.1 passes unquoted.
$env:MSYS = "noglob $env:MSYS"
if (-not (Test-Path -LiteralPath '@BASH@')) { [Console]::Error.WriteLine((Split-Path -Leaf $PSCommandPath) + ': Git Bash is not at @BASH@, where it was at setup: type "Repair Bunker memory"'); exit 2 }
& '@BASH@' ($PSCommandPath -replace '\.ps1$', '' -replace '\\', '/') @args
exit $LASTEXITCODE
