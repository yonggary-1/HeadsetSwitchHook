@echo off
rem HeadsetSwitchHook 빌드 스크립트 (Windows) - Go 1.21+ 필요
rem 리소스(rsrc_windows_amd64.syso)는 저장소에 포함되어 있으므로 Go만 있으면 됩니다.
cd /d "%~dp0"
if not exist dist mkdir dist
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-H windowsgui -s -w" -o dist\HeadsetSwitchHook.exe .
if errorlevel 1 (echo 빌드 실패 & pause & exit /b 1)
echo dist\HeadsetSwitchHook.exe 빌드 완료
pause
