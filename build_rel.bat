@echo off
setlocal

if not exist bin mkdir bin

@REM build i386 release
set GOARCH=386
go build -o bin\access-mcp-server-i386.exe -ldflags="-s -w" ./cmd/access-mcp-server
if %ERRORLEVEL% NEQ 0 (
    echo Failed to build access-mcp-server-i386.exe.
    exit /b %ERRORLEVEL%
)
echo Built bin\access-mcp-server-i386.exe successfully.

@REM build amd64 release
set GOARCH=amd64
go build -o bin\access-mcp-server-amd64.exe -ldflags="-s -w" ./cmd/access-mcp-server
if %ERRORLEVEL% NEQ 0 (
    echo Failed to build access-mcp-server-amd64.exe.
    exit /b %ERRORLEVEL%
)
echo Built bin\access-mcp-server-amd64.exe successfully.
pause