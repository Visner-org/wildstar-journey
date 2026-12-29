#!/usr/bin/env bash
# Builds dist/: one zip per system, the source, and SHA256SUMS. ./build.sh [--no-tests]
set -euo pipefail
cd "$(dirname "$0")"
if [ -d ../addon/FightNotes ]; then
  mkdir -p addon
  cp ../addon/FightNotes/FightNotes.lua ../addon/FightNotes/toc.xml addon/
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
for system in windows macos linux; do
  cat docs/what.txt "docs/$system.txt" docs/end.txt > "$work/$system/README.txt"
  cp LICENSE "$work/$system/LICENSE.txt"
  if [ $system = windows ]; then sed -i 's/$/\r/' "$work/$system"/*.txt; fi
  (cd "$work/$system" && zip -qX "$OLDPWD/dist/journey-uploader-$system.zip" -- *)
done
zip -qrX dist/journey-uploader-source.zip . -x 'dist/*' 'testing/__pycache__/*' '.git/*'
cp -r ../addon/FightNotes "$work/FightNotes"
cp LICENSE "$work/FightNotes/LICENSE.txt"
(cd "$work" && zip -qrX "$OLDPWD/dist/FightNotes-addon.zip" FightNotes)
(cd dist && sha256sum -- *.zip > SHA256SUMS)
ls -l dist
