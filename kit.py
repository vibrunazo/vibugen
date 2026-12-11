#!/usr/bin/env python3
"""godot-agent-kit entry point. From the game's project root:

    python addons/godot_kit/kit.py --help
"""

import sys

# The kit is vendored into games: keep __pycache__ out of their trees.
sys.dont_write_bytecode = True
# Engine output is UTF-8 and can hold any character: pass it on as UTF-8, never
# through a narrow code page (a piped Windows stream defaults to cp1252).
for stream in (sys.stdout, sys.stderr):
    if hasattr(stream, "reconfigure"):
        stream.reconfigure(encoding="utf-8", errors="replace")

from cli.main import run  # noqa: E402

if __name__ == "__main__":
    sys.exit(run(sys.argv[1:]))
