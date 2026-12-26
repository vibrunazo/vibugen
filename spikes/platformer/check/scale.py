#!/usr/bin/env python3
"""Does the level turn its units into a character's everywhere? Bola's scale is 1, so no scene can tell. Here a copy of the project declares him at 640 by 480,
twice as fine, and the copy's level is half as big in the stage's units. In his own units everything is as it was, so every scene's trace must have the
same bytes. The engine's own defaults that go by the scale (the speed at which friction stops him, a hit's gravity and fall) are held as they were.

    python check/scale.py <work folder>

build.sh and the kit's import come first; GODOT_BIN names Godot."""
import re
import subprocess
import sys
from pathlib import Path

RUNTIME = 'vibugen_runtime/core/'
F32 = 'Support.f32(Support.f32({}) / origin_ls)'
EDITS = { # in each file, what is written, what the copy has, and how often
    'chars/bola/constants.gd': [('Vector2i(320, 240)', 'Vector2i(640, 480)', 1)],
    'level/level_environment.gd': [
        ('const PIXELS := 3.0', 'const PIXELS := 6.0', 1), ('const STEP := 8.0', 'const STEP := 4.0', 1),
        ('const HALF_WIDTH := 10.0', 'const HALF_WIDTH := 5.0', 1), ('const RAY_SPACE := 10.0', 'const RAY_SPACE := 5.0', 1),
        ('Vector2(320, 50)', 'Vector2(160, 25)', 1), ('bottom := 300.0', 'bottom := 150.0', 1),
        ('Vector2(body.get_meta("way"))', '0.5 * Vector2(body.get_meta("way"))', 2), ('STEP if standing else 0.1', 'STEP if standing else 0.05', 1),
        ('absf(to.x - p.at.x) + 1.0', 'absf(to.x - p.at.x) + 0.5', 1), ('0.5 - by.y', '0.25 - by.y', 1), ('_place_of(e), 0.5)', '_place_of(e), 0.25)', 1),
        ('Vector2(0, 0.5)', 'Vector2(0, 0.25)', 1), ('at.y + 0.01', 'at.y + 0.005', 1), ('feet.y - 0.01', 'feet.y - 0.005', 1),
        ('by.y - 1.0, p.at.y + 1.0', 'by.y - 0.5, p.at.y + 0.5', 1)],
    'level/level.gd': [('environment.put(e, at)', 'environment.put(e, at * 0.5)', 1), ('environment.put(e, start)', 'environment.put(e, start * 0.5)', 1)],
    RUNTIME + 'entity.gd': [('Support.f32(1.0 / origin_ls)', '1.0', 3)],
    RUNTIME + 'get_hit_var.gd': [(F32.format(0.35), 'Support.f32(0.35)', 1), (F32.format(-4.5), '-4.5', 1)],
    RUNTIME + 'hit_def.gd': [(F32.format(0.35), 'Support.f32(0.35)', 1), (F32.format(-4.5), '-4.5', 1)]}


def twice_as_fine(project):
    """Changes a copy of the project"""
    for name, edits in EDITS.items():
        path = project / name
        text = path.read_text(encoding='utf-8')
        for old, new, count in edits:
            assert text.count(old) == count, (name, old, text.count(old))
            text = text.replace(old, new)
        path.write_text(text, encoding='utf-8', newline='\n')
    run = project / 'check/run.gd'
    text, n = re.subn(r'environment\.put\(hero, (Vector2\(.*?\)|at)\)', r'environment.put(hero, (\1) * 0.5)', run.read_text(encoding='utf-8'))
    assert n > 0
    run.write_text(text, encoding='utf-8', newline='\n')


def differ(a, b):
    """The scenes whose traces in two folders are not the same bytes"""
    names = sorted({f.name for folder in (a, b) for f in Path(folder).glob('*.trace')})
    return [n[:-6] for n in names if not all((Path(f) / n).exists() for f in (a, b)) or (Path(a) / n).read_bytes() != (Path(b) / n).read_bytes()]


def main():
    import plants
    work = Path(sys.argv[1]).resolve()
    projects = [plants.slot(work, n) for n in (0, 1)]
    twice_as_fine(projects[1])
    runs = [subprocess.Popen(plants.scenes_command(work / f't{n}'), cwd=p, stdout=subprocess.DEVNULL) for n, p in enumerate(projects)]
    for r in runs:
        r.wait()
    all_scenes, wrong = len(list((work / 't0').glob('*.trace'))), differ(work / 't0', work / 't1')
    print(f'{all_scenes - len(wrong)} of {all_scenes} scenes the same bytes at 640 by 480' + (f"; not: {' '.join(wrong)}" if wrong else ''))
    return 1 if wrong or all_scenes == 0 else 0


if __name__ == '__main__':
    sys.exit(main())
