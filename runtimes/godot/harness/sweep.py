#!/usr/bin/env python3
"""Which runtime lines does no test catch? A statement-deletion sweep, written for vibugen.

Each mutant changes one line of the runtime's GDScript files (every one but the generated opcode table): a statement
becomes pass, an if, elif or while condition becomes false, a bool field's default flips, a number field's default
changes, and a return's value changes as its function's type allows (a bool is negated, a number gets 1 added, an
object becomes null, a bare return becomes pass). Each mutant runs against the checks that cover the runtime, cheapest
first, and stops at the first that catches it:
  blend: the harness's blend and palette-effect cases as tests (TestBlendCases, TestPalfxCases), against
    rendering/blend.gd and rendering/palfx.gd;
  golden: probe 32's golden image under the Compatibility renderer (TestGoldenImage), last, for the files of
    vibugen_runtime/rendering only (it needs a display and a GPU renderer);
  trace: the ops trace (compiler/backend-godot, TestOpsTrace, all three forms), probe 28 (TestNonFiniteProbe),
    probe 29 (TestBlockProbe), probe 30 (TestCommandProbe), probe 35 (TestAnimProbe, and TestAnimSeedStop's stop for a
    seeded clock) and the early stops of vglogic's controllers (TestLogicForms);
  char: the harness's Char cases (run.sh <work> char);
  cam: the harness's camera and screen-bound cases (run.sh <work> cam), first for core/camera.gd;
  cmd: the harness's command matcher cases (run.sh <work> cmd), first for a file in vibugen_runtime/input;
  fourway: the four-way expression check (TestExprsFourWay, without its plants);
  ops: the harness's operator cases (run.sh <work> ops);
  halt: the halt in a release and a debug export (TestHalt), last for every file, as it exports twice.
A mutant none catches is a line nothing checks yet.
A check that could not run (the kit did not start or run Godot, a test skipped, a harness run wrote nothing) is an
error, not a catch: the mutant runs once more, and one that errs twice is reported as not judged and fails the run. A
hang the kit's timeout ends is a catch, named with (timeout).

    python runtimes/godot/harness/sweep.py <work folder> [--only <text>] [--jobs <n>]

--only sweeps the files whose path holds the text, given more than once for several; <text>:<first>-<last> sweeps
only those lines of them. --jobs runs n mutants at once,
each in a slot folder of its own (<work>/w0, w1, ...): its runtime copy, its results, its temporary folder and its
Godot user folder. The table is the same for any n.

Needs Go (cgo off, GOEXPERIMENT=arenas for the compiler), Python, GODOT_BIN, the Godot 4.7.2 engine, which runs only
through the owner's kit (addons/godot_kit), and VG_EXPRS_DRIVER, the expression driver oracle/exprs/build.sh builds.
Slow: up to twenty seconds a mutant. It writes <work>/sweep.md, one row per mutant, prints the ones nothing
caught, and fails if kit.py leftovers then finds a Godot that names the work folder.
"""
import concurrent.futures
import site
import os
import queue
import re
import shutil
import subprocess
import sys
import threading

HERE = os.path.dirname(os.path.abspath(__file__))
GODOT_ROOT = os.path.dirname(HERE)
REPO = os.path.dirname(os.path.dirname(GODOT_ROOT))
KIT = os.path.join(GODOT_ROOT, 'addons', 'godot_kit', 'kit.py')
FILES = sorted(os.path.relpath(os.path.join(d, f), GODOT_ROOT).replace(os.sep, '/')
               for d, _, fs in os.walk(os.path.join(GODOT_ROOT, 'vibugen_runtime')) for f in fs
               if f.endswith('.gd') and f != 'opcodes.gd')
SKIP = re.compile(r'^\s*(#|$|func |static func |else:|extends |class_name |const |var \w+ *(:=|:|=)|return\b|for |match |pass\b)')
FUNC = re.compile(r'^\s*(static )?func \w+\(.*\)\s*(-> *([\w.]+))?\s*:')
TIMEOUT = 180


def mutants(path):
    """Each (line number, original, mutated) for one file: whole statements only, never part of one."""
    lines = open(path, encoding='utf-8').read().split('\n')
    depth = 0
    out = []
    ret = 'void'
    for i, l in enumerate(lines):
        start_depth = depth
        depth += l.count('(') + l.count('[') + l.count('{') - l.count(')') - l.count(']') - l.count('}')
        s = l.strip()
        indent = l[:len(l) - len(l.lstrip())]
        f = FUNC.match(l)
        if f:
            ret = f.group(3) or 'void'
        m = re.match(r'^return\b ?(.*)$', s)
        if m and start_depth == 0 and depth == 0:
            new = returned(ret, m.group(1).split(' #')[0].strip())
            if new is not None:
                out.append((i + 1, l, indent + new))
            continue
        m = re.match(r'^var (\w+) := (true|false|-?\d+(\.\d+)?)\s*(#.*)?$', l)
        if m:  # a field's default
            v = m.group(2)
            new = {'true': 'false', 'false': 'true'}.get(v, '1' if v in ('0', '0.0') else '0')
            if '.' in v and new == '1':
                new = '1.0'
            out.append((i + 1, l, l.replace(':= ' + v, ':= ' + new, 1)))
            continue
        if not indent or SKIP.match(l):
            continue
        if re.match(r'^(if|elif|while) .*:$', s):
            kw = s.split()[0]
            out.append((i + 1, l, f'{indent}{kw} false:'))
            continue
        if start_depth != 0 or depth != 0 or s.endswith(':'):
            continue  # part of a longer statement, or a block header
        out.append((i + 1, l, indent + 'pass'))
    return out


def returned(ret, x):
    """A return statement that gives another value than return x, in a function returning ret; None for none."""
    if x == '':
        return 'pass'  # the function goes on past where it returned
    if x in ('true', 'false'):
        return 'return ' + {'true': 'false', 'false': 'true'}[x]
    if ret == 'bool':
        return f'return not ({x})'
    if ret == 'int':
        return f'return ({x}) + 1'
    if ret == 'float':
        return f'return ({x}) + 1.0'
    if ret == 'String':
        return 'return "x"' if x != '"x"' else 'return ""'
    if ret in ('Array', 'Dictionary', 'PackedByteArray', 'void'):
        return None
    return 'return null' if x != 'null' else None


def jobs():
    """The --jobs count: how many mutants run at once."""
    return int(sys.argv[sys.argv.index('--jobs') + 1]) if '--jobs' in sys.argv else 1


def slot_env(env, slot):
    """env with the slot's own temporary folder (Go's t.TempDir, so each test project) and Godot user folder (Godot
    writes its log there, by project name, and every test project has the same name). Python's user packages stay
    where they are (PYTHONUSERBASE): on Windows they sit under APPDATA, and the golden image's scripts need numpy."""
    tmp, data = os.path.join(slot, 'tmp'), os.path.join(slot, 'appdata')
    os.makedirs(tmp, exist_ok=True)
    os.makedirs(data, exist_ok=True)
    return dict(env, TMP=tmp, TEMP=tmp, TMPDIR=tmp, APPDATA=data, XDG_DATA_HOME=data,
                PYTHONUSERBASE=env.get('PYTHONUSERBASE') or site.getuserbase())


def in_slots(work, items, n, do):
    """do(slot folder, item) for each item, n at a time, each call in a slot folder no running call shares. Gives the
    results in the items' order."""
    free = queue.Queue()
    for k in range(n):
        free.put(os.path.join(work, f'w{k}'))

    def one(item):
        slot = free.get()
        try:
            return do(slot, item)
        finally:
            free.put(slot)
    with concurrent.futures.ThreadPoolExecutor(n) as pool:
        return list(pool.map(one, items))


_said = threading.Lock()


def say(line):
    """Print one line whole, whichever thread prints it."""
    with _said:
        print(line, flush=True)


def leftovers(work):
    """Exits with 1 when a headless Godot whose command line names the work folder still runs (kit.py leftovers):
    every run here tags its Godot with a path inside it."""
    code, out = run([sys.executable, KIT, 'leftovers', '--needle=' + work], work)
    if code == 3:
        sys.exit('kit.py leftovers: the listing failed, so whether a Godot is left is unknown:\n' + out)
    if code != 0:
        sys.exit('Godot processes left after the run:\n' + out)


# Lines that say the harness itself failed, not a check: a run that prints one is an error, never a catch.
HARNESS_FAILED = re.compile(r'the kit did not (start|run)|kit\.py leftovers:|is not set|no Python for the kit')


def verdict(code, out):
    """A test binary's run: 'pass'; 'fail', a check failed; 'timeout', it hung; or 'error', the harness failed (a
    harness line, or a test that skipped instead of running)."""
    if code == 'timeout':
        return 'timeout'
    if HARNESS_FAILED.search(out):
        return 'error'
    if code != 0:
        return 'fail'
    return 'error' if 'SKIP' in out else 'pass'


def run(cmd, cwd, env=None):
    try:
        p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=TIMEOUT)
        return p.returncode, p.stdout + p.stderr
    except subprocess.TimeoutExpired:
        return 'timeout', ''


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
    assert os.environ.get('GODOT_BIN'), 'GODOT_BIN must name the Godot 4.7.2 engine'
    env = dict(os.environ, CGO_ENABLED='0', GOEXPERIMENT='arenas')
    exe = '.exe' if os.name == 'nt' else ''
    oracle = os.path.join(work, 'oracle' + exe)
    test = os.path.join(work, 'backend.test' + exe)
    assert run(['go', 'build', '-o', oracle, '.'], os.path.join(HERE, 'oracle'), env)[0] == 0
    assert run([oracle, '-gen', work], work)[0] == 0
    assert run(['go', 'test', '-c', '-o', test, './backend-godot'], os.path.join(REPO, 'compiler'), env)[0] == 0

    def harness(slot, kind, adapter):
        res = os.path.join(slot, kind + '.results')
        if os.path.exists(res):
            os.remove(res)
        code, _ = run([sys.executable, KIT, 'scratch', 'harness/runner.gd', '--project', os.path.join(slot, 'rt'),
                       '--no-import', '--strict', '--follow-parent', '--timeout', '120', '--', adapter, kind,
                       os.path.join(work, kind + '.cases'), res, 'vg-work=' + slot], work, slot_env(env, slot))
        if code in ('timeout', 124):
            return 'timeout'
        if code == 3:
            return 'fail'  # a script error
        if code == 2 or not os.path.exists(res):
            return 'error'  # the kit never ran Godot, or Godot wrote nothing
        return 'fail' if run([oracle, '-compare', os.path.join(work, kind + '.expected'), res], work)[0] != 0 else 'pass'

    def test_caught(slot, pattern, own_appdata=False):
        """own_appdata keeps the user's APPDATA, where the editor finds its export templates: for a test that exports,
        and gives its projects names of their own instead."""
        tenv = slot_env(dict(env, VG_RUNTIME_SRC=os.path.join(slot, 'rt', 'vibugen_runtime')), slot)
        if own_appdata and 'APPDATA' in env:
            tenv['APPDATA'] = env['APPDATA']
        code, out = run([test, '-test.run', pattern, '-test.count', '1'], os.path.join(REPO, 'compiler', 'backend-godot'),
                        tenv)
        return verdict(code, out)

    checks = [('blend', lambda s: test_caught(s, '^(TestBlendCases|TestPalfxCases)$')),
              ('trace', lambda s: test_caught(s, '^(TestOpsTrace|TestNonFiniteProbe|TestBlockProbe|TestCommandProbe|TestAnimProbe|TestAnimSeedStop|TestPhysProbe|TestPhysProbe40|TestAttackStop|TestLogicForms|TestCommonProbe|TestCommonProbe640|TestBolaWorld|TestBolaWorld46|TestCameraProbe|TestCameraProbe640|TestCameraSeedMoved)$')),
              ('probe', lambda s: test_caught(s, '^(TestPushProbe|TestVarRandomProbe|TestEdgeProbe)$')),  # apart: the time limit
              ('char', lambda s: harness(s, 'char', 'res://harness/char_adapter.gd')),
              ('cam', lambda s: harness(s, 'cam', 'res://harness/camera_adapter.gd')),
              ('cmd', lambda s: harness(s, 'cmd', 'res://harness/cmd_adapter.gd')),
              ('fourway', lambda s: test_caught(s, '^TestExprsFourWay$/none')),
              ('ops', lambda s: harness(s, 'ops', 'res://harness/value_adapter.gd'))]

    def check(slot, all_checks=False, path=''):
        """The first check that catches the slot's runtime copy, or every one that does with all_checks, each named
        with (timeout) when it caught a hang; None when one could not run (the harness failed). The command matcher's
        files run the command cases first: nothing else loads them."""
        caught = []
        order = sorted(checks, key=lambda c: c[0] != 'cmd') if '/input/' in path else checks
        if path.endswith('/camera.gd'):  # the camera's own file: its harness cases first
            order = sorted(checks, key=lambda c: c[0] != 'cam')
        if '/rendering/' in path:  # the drawing's own files: the golden image last, as it costs most
            order = order + [('golden', lambda s: test_caught(s, '^TestGoldenImage$/^gl_compatibility$'))]
        order = order + [('halt', lambda s: test_caught(s, '^TestHalt$', own_appdata=True))]
        for name, c in order:
            v = c(slot)
            if v == 'error':
                say(f'{os.path.basename(slot)}: the check {name} could not run')
                return None
            if v != 'pass':
                caught.append(name + (' (timeout)' if v == 'timeout' else ''))
                if not all_checks:
                    break
        return caught

    def fresh(slot):
        rt = os.path.join(slot, 'rt')
        if os.path.exists(rt):
            shutil.rmtree(rt)
        shutil.copytree(GODOT_ROOT, rt, ignore=shutil.ignore_patterns('.godot', 'oracle'))

    def baseline(slot):
        fresh(slot)
        return check(slot, all_checks=True)

    with concurrent.futures.ThreadPoolExecutor(jobs()) as pool:  # in every slot, so each slot's set-up is checked too
        base = list(pool.map(baseline, [os.path.join(work, f'w{k}') for k in range(jobs())]))
        if any(c is None or c for c in base):
            sys.exit('the unaltered runtime does not pass every check: ' +
                     '; '.join(f'w{k}: ' + ('a check could not run' if c is None else ', '.join(c) or 'none')
                               for k, c in enumerate(base)))
    only = [sys.argv[i + 1] for i, a in enumerate(sys.argv) if a == '--only']

    def wanted(f, n):
        for o in only:
            text, _, lines = o.partition(':')
            if text in f:
                if not lines:
                    return True
                first, _, last = lines.partition('-')
                if int(first) <= n <= int(last or first):
                    return True
        return not only
    todo = [(f, n, old, new) for f in FILES for n, old, new in mutants(os.path.join(GODOT_ROOT, f)) if wanted(f, n)]

    def one(slot, m):
        f, n, old, new = m
        fresh(slot)
        p = os.path.join(slot, 'rt', f)
        lines = open(p, encoding='utf-8').read().split('\n')
        assert lines[n - 1] == old
        lines[n - 1] = new
        open(p, 'w', encoding='utf-8', newline='\n').write('\n'.join(lines))
        caught = check(slot, path=f)
        if caught is None:  # the harness failed, not a check: once more
            caught = check(slot, path=f)
        by = 'error: the harness failed twice' if caught is None else ', '.join(caught) or 'nothing'
        say(f'{f}:{n} {by}')
        return by

    catchers = in_slots(work, todo, jobs(), one)
    rows = [f'| `{f}:{n}` | `{old.strip()}` | `{new.strip()}` | {by} |' for (f, n, old, new), by in zip(todo, catchers)]
    missed = [f'{f}:{n}  {old.strip()}' for (f, n, old, _), by in zip(todo, catchers) if by == 'nothing']
    with open(os.path.join(work, 'sweep.md'), 'w', encoding='utf-8', newline='\n') as w:
        w.write('| Line | Original | Mutant | Caught by |\n|---|---|---|---|\n' + '\n'.join(rows) + '\n')
    first = {}
    for by in catchers:
        first[by] = first.get(by, 0) + 1
    errors = sum(1 for by in catchers if by.startswith('error'))
    print(f'{len(rows)} mutants, {len(rows) - len(missed) - errors} caught, {len(missed)} caught by nothing, {errors} not '
          'judged (the harness failed); first caught by: ' + ', '.join(f'{k} {n}' for k, n in sorted(first.items())))
    for m in missed:
        print('  ' + m)
    errors = [f'{f}:{n}' for (f, n, _, _), by in zip(todo, catchers) if by.startswith('error')]
    if errors:
        sys.exit(f'{len(errors)} mutants not judged, the harness failed twice on each: ' + ', '.join(errors))
    leftovers(work)


if __name__ == '__main__':
    main()
