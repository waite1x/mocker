#!/usr/bin/env bash
set -euo pipefail
os=$1 arch=$2 version=$3
root=$(pwd)
name="reqmocker-desktop-$version-$os-$arch"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p release "$stage/$name"
target_os=$os
target_arch=$arch
case "$os" in
  darwin) target_os=macos ;;
  linux) ;;
  windows) ;;
  *) exit 2 ;;
esac
if [[ "$arch" == amd64 ]]; then
  target_arch=x64
fi
source_dir="$root/backend/dist/ReqMocker-$version-${target_os}_${target_arch}"
test -d "$source_dir" || { echo "NSGo package not found: $source_dir" >&2; exit 1; }
if [[ "$os" == darwin ]]; then
  app="$source_dir/ReqMocker.app"
  test -d "$app" || { echo "NSGo app bundle not found: $app" >&2; exit 1; }
  cp -R "$app" "$stage/$name/ReqMocker.app"
  if [[ -f "$source_dir/THIRD_PARTY_NOTICES.txt" ]]; then
    cp "$source_dir/THIRD_PARTY_NOTICES.txt" "$stage/$name/"
  fi
  codesign --force --sign - "$stage/$name/ReqMocker.app"
  codesign --verify "$stage/$name/ReqMocker.app"
else
  cp -R "$source_dir/." "$stage/$name/"
fi
touch "$stage/$name/portable"
if [[ "$os" == linux ]]; then
  archive="$root/release/$name.tar.gz"
  tar czf "$archive" -C "$stage" "$name"
  entries=$(tar -tzf "$archive")
  binary="$name/ReqMocker"
else
  archive="$root/release/$name.zip"
  (cd "$stage" && zip -qr "$archive" "$name")
  unzip -tq "$archive" >/dev/null
  entries=$(unzip -Z1 "$archive")
  binary="$name/ReqMocker.exe"
  if [[ "$os" == darwin ]]; then
    binary="$name/ReqMocker.app/Contents/MacOS/ReqMocker"
  fi
fi
for item in "$name/portable" "$binary"; do
  if ! grep -Fxq "$item" <<< "$entries"; then
    echo "Portable archive is missing $item: $archive" >&2
    exit 1
  fi
done
if [[ "$os" == darwin ]] && ! grep -Fxq "$name/ReqMocker.app/Contents/Info.plist" <<< "$entries"; then
  echo "Portable archive is missing the macOS app metadata: $archive" >&2
  exit 1
fi
