#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE="$ROOT/docs/skills/xui-multi-agent-delivery/SKILL.md"
CODEX_HOME_DIR="${CODEX_HOME:-$HOME/.codex}"
TARGET_DIR="$CODEX_HOME_DIR/skills/xui-multi-agent-delivery"
mkdir -p "$TARGET_DIR"
cp "$SOURCE" "$TARGET_DIR/SKILL.md"
printf 'Installed XUI skill: %s\n' "$TARGET_DIR/SKILL.md"
