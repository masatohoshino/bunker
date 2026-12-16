@echo off
rem coord.cmd: how Codex starts bunker's MCP server on Windows. Codex
rem runs the command mcp.json names, ./skills/bunker-memory/scripts/coord, and
rem on Windows finds this file for it (PATHEXT); it runs the launcher beside
rem it, a bash script, with Git Bash. It takes mcp alone, so cmd.exe parses
rem no argument of anyone's. Git Bash is the one beside git on PATH, as
rem codex/setup takes the Git Bash it runs in, else Git for Windows'
rem default places.
setlocal
if not "%~1"=="mcp" (echo coord.cmd: only for bunker's MCP server ^(coord mcp^); run coord.ps1 1>&2
  exit /b 2)
set "b="
for /f "delims=" %%g in ('where git.exe 2^>nul') do if not defined b (
  if exist "%%~dpg..\bin\bash.exe" set "b=%%~dpg..\bin\bash.exe"
  if exist "%%~dpg..\..\bin\bash.exe" set "b=%%~dpg..\..\bin\bash.exe")
if not defined b set "b=%ProgramFiles%\Git\bin\bash.exe"
if not exist "%b%" set "b=%LOCALAPPDATA%\Programs\Git\bin\bash.exe"
if not exist "%b%" (echo coord.cmd: Git Bash is not installed 1>&2
  exit /b 2)
"%b%" "%~dp0coord" mcp
