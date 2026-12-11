#!/usr/bin/env python3
"""Does the golden image (probe 32, TestGoldenImage) see a wrong shader, a wrong blend or a wrong draw? Plants,
written for vibugen.

Each plant changes one line of a copy of the runtime (the sprite shader, the pass materials) or of the harness's
golden scene (the palette row, the atlas rectangle, a flip), and runs TestGoldenImage under the Compatibility
renderer on that copy (VG_RUNTIME_SRC, VG_HARNESS_SRC): a plant must take a tick past the tolerance. The unaltered
copy runs first and must pass. A run that fails for another reason (the capture did not run, Godot stopped) is an
error, not a catch, and fails the run.

    python runtimes/godot/harness/golden_plants.py <work folder>

Needs Go (cgo off, GOEXPERIMENT=arenas), Python and GODOT_BIN, the Godot 4.7.2 engine, through the owner's kit, with
a display and a GPU renderer (the kit's capture). One plant at a time: the captures share the GPU.
"""
import os
import re
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, '..', '..', '..'))
INC = 'vibugen_runtime/rendering/palette_palfx.gdshaderinc'
BLEND = 'vibugen_runtime/rendering/blend.gd'
SCENE = 'harness/golden.gd'

# (label, file, the text, what it becomes)
PLANTS = [
    ('the lookup one entry on', INC, 'int(round(index * 255.0))', 'int(round(index * 255.0)) + 1'),
    ('entry 0 opaque', INC, 'palette_row), 0);\n', 'palette_row), 0);\n\tc.a = 1.0;\n'),
    ("the pass's alpha left out", INC, 'c *= vec4(mult, alpha);', 'c *= vec4(mult, 1.0);'),
    ('the darkening pass not darkening', INC, 'if (dim) {', 'if (false) {'),
    ('add drawn as mix', BLEND, 'PASS_ADD: preload("res://vibugen_runtime/rendering/palette_palfx_add.gdshader")',
     'PASS_ADD: preload("res://vibugen_runtime/rendering/palette_palfx_mix.gdshader")'),
    ('subtract drawn as add', BLEND, 'PASS_SUB: preload("res://vibugen_runtime/rendering/palette_palfx_sub.gdshader")',
     'PASS_SUB: preload("res://vibugen_runtime/rendering/palette_palfx_add.gdshader")'),
    ('palette rows swapped', SCENE, 'int(d["row"])', '1 - int(d["row"])'),
    ('the atlas rectangle one texel right', SCENE, 'Rect2(sprite_set.rects[4 * i], ', 'Rect2(sprite_set.rects[4 * i] + 1, '),
    ('the vertical flip left out', SCENE, 's.flip_v = d["flip_v"]', 's.flip_v = false'),
]


def run(cmd, cwd, env):
    p = subprocess.run(cmd, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
                       encoding='utf-8', errors='replace')
    return p.returncode, p.stdout


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
    assert os.environ.get('GODOT_BIN'), 'GODOT_BIN must name the Godot 4.7.2 engine'
    env = dict(os.environ, CGO_ENABLED='0', GOEXPERIMENT='arenas')
    test = os.path.join(work, 'godot.test' + ('.exe' if os.name == 'nt' else ''))
    code, out = run(['go', 'test', '-c', '-o', test, './backend-godot'], os.path.join(REPO, 'compiler'), env)
    if code != 0:
        sys.exit('the test binary did not build:\n' + out)

    def golden(label, plant):
        slot = os.path.join(work, 'copy')
        if os.path.exists(slot):
            shutil.rmtree(slot)
        shutil.copytree(os.path.join(REPO, 'runtimes', 'godot', 'vibugen_runtime'), os.path.join(slot, 'vibugen_runtime'))
        shutil.copytree(HERE, os.path.join(slot, 'harness'), ignore=shutil.ignore_patterns('oracle', '__pycache__'))
        if plant:
            path, old, new = plant
            p = os.path.join(slot, path)
            text = open(p, encoding='utf-8').read()
            assert text.count(old) == 1, (label, text.count(old))
            open(p, 'w', encoding='utf-8', newline='\n').write(text.replace(old, new))
        tenv = dict(env, VG_RUNTIME_SRC=os.path.join(slot, 'vibugen_runtime'), VG_HARNESS_SRC=os.path.join(slot, 'harness'))
        code, out = run([test, '-test.run', '^TestGoldenImage$/^gl_compatibility$', '-test.count', '1', '-test.v'],
                        os.path.join(REPO, 'compiler', 'backend-godot'), tenv)
        past = [int(n) for n in re.findall(r'(\d+) ticks past the tolerance', out)]  # one a probe, in order
        if code == 0 and len(past) == 2 and sum(past) == 0:
            return 'not caught', past
        if code != 0 and len(past) == 2 and sum(past) > 0:
            return 'caught', past
        return 'error', out[-2000:]

    verdict, n = golden('unaltered', None)
    if verdict != 'not caught':
        sys.exit(f'the unaltered copy does not pass: {verdict}\n{n}')
    print('unaltered: passes')
    caught, failed = 0, False
    for label, path, old, new in PLANTS:
        verdict, n = golden(label, (path, old, new))
        if verdict == 'error':
            print(f'{label}: the run failed otherwise\n{n}')
            failed = True
        elif verdict == 'caught':
            caught += 1
            print(f'{label}: caught, ticks past the tolerance: vggold {n[0]} of 11, Bola {n[1]} of 13')
        else:
            print(f'{label}: NOT CAUGHT')
            failed = True
    print(f'{len(PLANTS)} plants, {caught} caught')
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    main()
