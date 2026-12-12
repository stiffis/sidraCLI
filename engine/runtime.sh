#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
version='45.2.1+wvcus'
case "$(uname -sm)" in
  'Linux x86_64') arch=x64; digest=18953cdab1cdc2499f9b0089f85d069559bf992145008a40aacd0d7714b97960 ;;
  'Linux aarch64') arch=arm64; digest=4eaa98ae93b98377f1fb3b8ab403a2132a301cd04f05322fcf4a90d29ac68ce1 ;;
  *) echo "sidraCLI requires Linux x86_64 or aarch64" >&2; exit 1 ;;
esac
mkdir -p build
exec 9>build/runtime.lock
flock 9
dest=build/runtime-$version-$arch
if [ -x "$dest/electron" ] && [ -f "$dest/.ready" ]; then exit 0; fi
stage=$(mktemp -d build/runtime.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
archive=build/runtime-$arch.zip
verify() { printf '%s  %s\n' "$digest" "$1" | sha256sum -c --status; }
if ! [ -f "$archive" ] || ! verify "$archive"; then
  curl -fL --retry 2 -o "$stage/runtime.zip" "https://github.com/castlabs/electron-releases/releases/download/v$version/electron-v$version-linux-$arch.zip"
  verify "$stage/runtime.zip" || { echo "Runtime checksum mismatch" >&2; exit 1; }
  mv "$stage/runtime.zip" "$archive"
fi
unzip -q "$archive" -d "$stage/runtime"
touch "$stage/runtime/.ready"
mv -T "$stage/runtime" "$dest"
