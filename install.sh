#!/bin/sh
set -eu
root=$(dirname "$(readlink -f "$0")")
make -C "$root" build
bin=${INSTALL_DIR:-"$HOME/.local/bin"}
mkdir -p "$bin"
ln -sfnT "$root/sidraCLI" "$bin/sidraCLI"
echo "Installed $bin/sidraCLI (uses $root)"
