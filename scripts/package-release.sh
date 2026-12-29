#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <goos> <goarch> <version>" >&2
  exit 2
fi

goos="$1"
goarch="$2"
version="${3#v}"
slug="${APP_SLUG:-reqmocker}"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
build_dir="$root/backend/dist/$goos-$goarch"
release_dir="$root/release"

if [[ ! -d "$build_dir" ]]; then
  echo "missing build directory: $build_dir" >&2
  exit 1
fi

mkdir -p "$release_dir"

zip_app_entries() {
  local zip_file="$1"
  shift
  rm -f "$zip_file"
  (
    cd "$build_dir"
    local entry pattern skip
    local entries=()
    shopt -s nullglob
    for entry in *; do
      skip=0
      for pattern in "$@"; do
        case "$entry" in
          $pattern)
            skip=1
            break
            ;;
        esac
      done
      if [[ $skip -eq 0 ]]; then
        entries+=("$entry")
      fi
    done
    shopt -u nullglob

    if [[ ${#entries[@]} -eq 0 ]]; then
      echo "missing app files to archive in $build_dir" >&2
      exit 1
    fi
    zip -q -r "$zip_file" "${entries[@]}"
  )
}

case "$goos" in
  darwin)
    shopt -s nullglob
    packages=("$build_dir"/*.dmg "$build_dir"/*.pkg)
    apps=("$build_dir"/*.app)
    shopt -u nullglob
    if [[ ${#packages[@]} -eq 0 ]]; then
      echo "missing macOS installer in $build_dir" >&2
      exit 1
    fi
    for package in "${packages[@]}"; do
      cp -f "$package" "$release_dir/$slug-desktop-$version-macos-$goarch.${package##*.}"
    done
    if [[ ${#apps[@]} -eq 0 ]]; then
      echo "missing macOS app bundle in $build_dir" >&2
      exit 1
    fi
    zip_file="$release_dir/$slug-desktop-$version-macos-$goarch.zip"
    rm -f "$zip_file"
    if command -v ditto >/dev/null 2>&1; then
      ditto -c -k --sequesterRsrc --keepParent "${apps[0]}" "$zip_file"
    else
      (cd "$build_dir" && zip -q -r "$zip_file" "$(basename "${apps[0]}")")
    fi
    ;;
  windows)
    shopt -s nullglob
    installers=("$build_dir"/*-setup-*.exe)
    shopt -u nullglob
    if [[ ${#installers[@]} -gt 0 ]]; then
      cp -f "${installers[0]}" "$release_dir/$slug-desktop-$version-windows-$goarch-setup.exe"
    fi
    zip_file="$release_dir/$slug-desktop-$version-windows-$goarch.zip"
    zip_app_entries "$zip_file" "*-setup-*.exe" ".mygo-files" "install.ps1" "*.pdb"
    ;;
  linux)
    shopt -s nullglob
    packages=("$build_dir"/*.deb "$build_dir"/*.rpm)
    shopt -u nullglob
    if [[ ${#packages[@]} -eq 0 ]]; then
      echo "missing Linux package in $build_dir" >&2
      exit 1
    fi
    for package in "${packages[@]}"; do
      cp -f "$package" "$release_dir/$slug-desktop-$version-linux-$goarch.${package##*.}"
    done
    zip_file="$release_dir/$slug-desktop-$version-linux-$goarch.zip"
    zip_app_entries "$zip_file" "*.deb" "*.rpm" "*.tar.gz" "install.sh" "PKGBUILD" ".mygo-files"
    ;;
  *)
    echo "unsupported goos: $goos" >&2
    exit 2
    ;;
esac

if [[ ! -s "$zip_file" ]]; then
  echo "failed to create portable archive: $zip_file" >&2
  exit 1
fi

echo "Packaged $goos/$goarch $version into $release_dir"
