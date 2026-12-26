#!/usr/bin/env bash
# Fetches the Godot 4.8 engine from its official release and prints the path GODOT_BIN needs, for a machine that has
# none (a build server).
#
#   GODOT_BIN="$(bash tests/get-godot.sh <folder>)"
#
# The archive must have the SHA-256 the release's own page gives for it, written here; any other is deleted, and
# nothing of it is unpacked or run. Needs curl and Python. Windows and Linux, 64 bits.
set -euo pipefail
BASE=https://github.com/godotengine/godot/releases/download/4.8-stable
case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*)
    zip=Godot_v4.8-stable_win64.exe.zip bin=Godot_v4.8-stable_win64_console.exe
    want=a7e86c1dcbf8a1846f5f26c3d35a2bdd222459b5fc74c52f13f4422941e38001 ;;
  Linux)
    zip=Godot_v4.8-stable_linux.x86_64.zip bin=Godot_v4.8-stable_linux.x86_64
    want=df6cc1aa1dab73ae61bfe9607a4cbcd8e9d8312f1c2792bc7234c2c3bb3b8893 ;;
  *) echo "no engine named here for $(uname -s)" >&2; exit 1 ;;
esac
mkdir -p "$1"
DIR="$(cd "$1" && pwd)"
curl -fsSL --retry 3 -o "$DIR/$zip" "$BASE/$zip"
got="$(sha256sum < "$DIR/$zip" | cut -d' ' -f1)"
if [ "$got" != "$want" ]; then
  rm -f "$DIR/$zip"
  echo "$zip has the SHA-256 $got, not the release's $want" >&2
  exit 1
fi
( cd "$DIR" && python -m zipfile -e "$zip" . )
chmod +x "$DIR/$bin"
echo "$DIR/$bin"
