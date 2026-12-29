#!/usr/bin/env bash
# Builds dist/: the add-on zip, one uploader per system, and SHA256SUMS. ./build.sh [--no-tests]
# The add-on is the only .zip: DRED's webhook takes a release only if it has exactly one.
set -euo pipefail
cd "$(dirname "$0")"
if [ -d ../addon/Journey ]; then
  mkdir -p addon
  cp ../addon/Journey/Journey.lua ../addon/Journey/toc.xml addon/
  cp ../LICENSE addon/LICENSE.txt   # DRED's add-on manager only takes over a folder that has every file of the release
fi
export CGO_ENABLED=0
[ "${1:-}" = --no-tests ] || go test .

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work"/{windows,macos,linux}
build() {   # os arch output [extra linker flags]
  GOOS=$1 GOARCH=$2 go build -trimpath -buildvcs=false -ldflags "-s -w ${4:-}" -o "$3" .
}
build windows amd64 "$work/windows/journey-uploader.exe" "-H=windowsgui" &
build linux amd64 "$work/linux/journey-uploader" &
build darwin amd64 "$work/mac-amd64" &
build darwin arm64 "$work/mac-arm64" &
for job in $(jobs -p); do wait "$job"; done
go run ./tools/fatmac "$work/macos/journey-uploader" "$work/mac-amd64" "$work/mac-arm64"

rm -rf dist
mkdir dist
cp "$work/windows/journey-uploader.exe" dist/journey-uploader-windows.exe
for system in macos linux; do
  cat docs/what.txt "docs/$system.txt" docs/end.txt > "$work/$system/README.txt"
  cp LICENSE "$work/$system/LICENSE.txt"
  tar -czf "dist/journey-uploader-$system.tar.gz" --owner=0 --group=0 -C "$work/$system" journey-uploader README.txt LICENSE.txt
done
cp -r ../addon/Journey "$work/Journey"
cp LICENSE "$work/Journey/LICENSE.txt"
(cd "$work" && zip -qrX "$OLDPWD/dist/Journey-addon.zip" Journey)
(cd dist && sha256sum -- *.zip *.tar.gz *.exe > SHA256SUMS)
ls -l dist
