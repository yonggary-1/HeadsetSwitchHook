#!/bin/sh
# HeadsetSwitchHook 빌드 스크립트 (Linux/WSL/macOS에서 Windows exe 교차 빌드)
# 필요: Go 1.21+, llvm-rc, llvm-cvtres (리소스 재생성 시에만)
set -e
cd "$(dirname "$0")"
if command -v llvm-rc >/dev/null 2>&1 && command -v llvm-cvtres >/dev/null 2>&1; then
  (cd res && llvm-rc -no-preprocess -fo app.res app.rc && llvm-cvtres /machine:x64 /out:../rsrc_windows_amd64.syso app.res && rm -f app.res)
fi
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o dist/HeadsetSwitchHook.exe .
echo "dist/HeadsetSwitchHook.exe 빌드 완료"
