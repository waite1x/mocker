#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "usage: $0 <goos> <goarch> <version>" >&2
  exit 2
fi

goos="$1"
goarch="$2"
version="${3#v}"
slug="${APP_SLUG:-mock-api-studio}"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
build_dir="$root/backend/dist/$goos-$goarch"
release_dir="$root/release"

if [[ ! -d "$build_dir" ]]; then
  echo "missing build directory: $build_dir" >&2
  exit 1
fi

mkdir -p "$release_dir"

copy_matching() {
  local dir="$1"
  shift
  local pattern file
  local files=()

  shopt -s nullglob
  for pattern in "$@"; do
    for file in "$dir"/$pattern; do
      files+=("$file")
    done
  done
  shopt -u nullglob

  if [[ ${#files[@]} -eq 0 ]]; then
    echo "missing expected release artifact in $dir: $*" >&2
    exit 1
  fi

  for file in "${files[@]}"; do
    cp -f "$file" "$release_dir/"
  done
}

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
    copy_matching "$build_dir" "*.dmg" "*.pkg"
    shopt -s nullglob
    apps=("$build_dir"/*.app)
    shopt -u nullglob
    if [[ ${#apps[@]} -eq 0 ]]; then
      echo "missing macOS app bundle in $build_dir" >&2
      exit 1
    fi
    zip_file="$release_dir/$slug-$version-macos-$goarch.zip"
    rm -f "$zip_file"
    if command -v ditto >/dev/null 2>&1; then
      ditto -c -k --sequesterRsrc --keepParent "${apps[0]}" "$zip_file"
    else
      (cd "$build_dir" && zip -q -r "$zip_file" "$(basename "${apps[0]}")")
    fi
    ;;
  windows)
    copy_matching "$build_dir" "*-setup-*.exe"
    zip_file="$release_dir/$slug-$version-windows-$goarch.zip"
    zip_app_entries "$zip_file" "*-setup-*.exe" ".mygo-files" "install.ps1" "*.pdb"
    ;;
  linux)
    copy_matching "$build_dir" "*.deb"
    copy_matching "$build_dir" "*.rpm"
    copy_matching "$build_dir" "*.tar.gz"
    zip_file="$release_dir/$slug-$version-linux-$goarch.zip"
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
