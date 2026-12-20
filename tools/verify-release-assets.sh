#!/usr/bin/env bash
set -euo pipefail
cd "${1:?Usage: verify-release-assets.sh ARTIFACT_DIRECTORY}"
shopt -s nullglob
files=(*)
[ "${#files[@]}" -eq 14 ] || {
  echo "Expected 7 archives and 7 checksums; found ${#files[@]} files." >&2
  exit 1
}
for platform in amd64 arm64 armv7 armv6 386 armv5 s390x; do
  archive="x-ui-linux-$platform.tar.gz"
  [ -s "$archive" ] && [ -s "$archive.sha256" ] || {
    echo "Missing package or checksum: $archive" >&2
    exit 1
  }
  sha256sum -c "$archive.sha256"
  tar -tzf "$archive" >/dev/null
done
