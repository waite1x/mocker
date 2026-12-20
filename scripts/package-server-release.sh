#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <goos> <goarch> <version>" >&2
  exit 2
fi

goos="$1"
goarch="$2"
version="${3#v}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
release_dir="$root/release"
dist_dir="$root/backend/dist"
binary="reqmocker"
if [[ "$goos" == windows ]]; then binary="reqmocker.exe"; fi
if [[ ! -s "$dist_dir/$binary" ]]; then
  echo "missing server binary: $dist_dir/$binary" >&2
  exit 1
fi
mkdir -p "$release_dir"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

case "$goos" in
  darwin)
    archive="$release_dir/reqmocker-$version-macos-$goarch.tar.gz"
    tar -C "$dist_dir" -czf "$archive" "$binary"
    pkg_root="$stage/pkg-root"
    mkdir -p "$pkg_root/usr/local/bin"
    cp "$dist_dir/$binary" "$pkg_root/usr/local/bin/reqmocker"
    chmod 0755 "$pkg_root/usr/local/bin/reqmocker"
    pkgbuild --root "$pkg_root" --identifier com.waite1x.mocker.server \
      --version "$version" --install-location / \
      "$release_dir/reqmocker-$version-macos-$goarch.pkg"
    ;;
  windows)
    archive="$release_dir/reqmocker-$version-windows-$goarch.zip"
    (cd "$dist_dir" && zip -q "$archive" "$binary")
    nsi="$stage/reqmocker.nsi"
    cat > "$nsi" <<EOF
Unicode true
Name "ReqMocker Server $version"
OutFile "$release_dir/reqmocker-$version-windows-$goarch-setup.exe"
InstallDir "\$PROGRAMFILES64\ReqMocker Server"
RequestExecutionLevel admin
Section "Install"
  SetOutPath \$INSTDIR
  File "$dist_dir/$binary"
SectionEnd
Section "Uninstall"
  Delete \$INSTDIR\\reqmocker.exe
  RMDir \$INSTDIR
SectionEnd
EOF
    makensis "$nsi"
    ;;
  linux)
    archive="$release_dir/reqmocker-$version-linux-$goarch.tar.gz"
    tar -C "$dist_dir" -czf "$archive" "$binary"
    ;;
  *)
    echo "unsupported goos: $goos" >&2
    exit 2
    ;;
esac

echo "Packaged server $goos/$goarch $version into $release_dir"
