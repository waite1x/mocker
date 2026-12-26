#!/usr/bin/env bash
set -euo pipefail
os=$1 arch=$2 version=$3
root=$(pwd)
name="reqmocker-desktop-$version-$os-$arch"
stage=$(mktemp -d)
mkdir -p release "$stage/$name"
out="$stage/$name/ReqMocker"
flags="-s -w"
export GOOS="$os" GOARCH="$arch" CGO_ENABLED=0
case "$os" in
  windows) out+=".exe"; flags+=" -H=windowsgui" ;;
  darwin)
    export CGO_ENABLED=1
    app="$out.app"
    out="$app/Contents/MacOS/ReqMocker"
    mkdir -p "$(dirname "$out")"
    cat > "$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.waite1x.reqmocker</string>
<key>CFBundleExecutable</key><string>ReqMocker</string>
<key>CFBundleName</key><string>ReqMocker</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>${version%%-*}</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
EOF
    ;;
  linux) ;;
  *) exit 2 ;;
esac
go -C backend build -trimpath -ldflags="$flags" -o "$out" ./cmd/desktop
test -s "$out"
if [[ "$os" == darwin ]]; then
  codesign --force --sign - "$app"
  codesign --verify "$app"
fi
touch "$stage/$name/portable"
cd "$stage"
if [[ "$os" == linux ]]; then
  archive="$root/release/$name.tar.gz"
  tar czf "$archive" "$name"
  entries=$(tar -tzf "$archive")
  binary="$name/ReqMocker"
else
  archive="$root/release/$name.zip"
  zip -qr "$archive" "$name"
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
