#!/usr/bin/env bash
set -euo pipefail

# Builds devkit and installs it to ~/.local/bin (default).
PREFIX="${PREFIX:-$HOME/.local/bin}"
mkdir -p "$PREFIX"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

go build -o devkit ./cmd/devkit
install -m 0755 devkit "$PREFIX/devkit"

echo "Installed: $PREFIX/devkit"
echo "Make sure $PREFIX is on your PATH."
