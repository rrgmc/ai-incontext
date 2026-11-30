@echo off
rem Finds the ai-incontext binary and runs it with the given arguments: the
rem Windows twin of the "ai-incontext" sh script beside it. Claude Code starts
rem the plugin's MCP server without Git Bash, and "sh" is often not on the PATH,
rem so on Windows it runs this file instead of the sh script. Hooks still run the
rem sh script through Git Bash. AI_INCONTEXT_BIN overrides the search.
setlocal

if defined AI_INCONTEXT_BIN if exist "%AI_INCONTEXT_BIN%" (
	"%AI_INCONTEXT_BIN%" %*
	exit /b
)
for %%I in (ai-incontext.exe) do if not "%%~$PATH:I"=="" (
	"%%~$PATH:I" %*
	exit /b
)
if defined GOBIN if exist "%GOBIN%\ai-incontext.exe" (
	"%GOBIN%\ai-incontext.exe" %*
	exit /b
)
rem GOPATH may list several folders, separated by ";": take the first.
if defined GOPATH for /f "tokens=1 delims=;" %%G in ("%GOPATH%") do if exist "%%G\bin\ai-incontext.exe" (
	"%%G\bin\ai-incontext.exe" %*
	exit /b
)
if exist "%USERPROFILE%\go\bin\ai-incontext.exe" (
	"%USERPROFILE%\go\bin\ai-incontext.exe" %*
	exit /b
)
rem Run go by its full path from the PATH: a bare "go" would make cmd look in
rem the current folder (the project) first, where a cloned repository could
rem have planted a go.bat.
set "AIIC_GO="
for %%I in (go.exe) do set "AIIC_GO=%%~$PATH:I"
if not defined AIIC_GO goto notfound
for /f "delims=" %%G in ('""%AIIC_GO%" env GOPATH 2^>nul"') do for /f "tokens=1 delims=;" %%H in ("%%G") do if exist "%%H\bin\ai-incontext.exe" (
	"%%H\bin\ai-incontext.exe" %*
	exit /b
)
:notfound
echo ai-incontext: binary not found. Install it as https://github.com/rrgmc/ai-incontext#install describes (or set AI_INCONTEXT_BIN) 1>&2
exit /b 1
