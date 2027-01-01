#!/usr/bin/env python3
"""Which runtime lines does no test catch? A statement-deletion sweep, written for vibugen.

Each mutant changes one line of the runtime's GDScript files (every one but the generated opcode table): a statement
becomes pass, an if, elif or while condition becomes false, a bool field's default flips, a number field's default
changes, and a return's value changes as its function's type allows (a bool is negated, a number gets 1 added, an
object becomes null, a bare return becomes pass). Each mutant runs against the checks that cover the runtime, cheapest
first, and stops at the first that catches it:
  blend: the harness's blend and palette-effect cases as tests (TestBlendCases, TestPalfxCases), against
    rendering/blend.gd and rendering/palfx.gd;
  golden: the golden images under the Compatibility renderer (TestGoldenImage, TestTurnedImage), last, for the files of
    vibugen_runtime/rendering only (it needs a display and a GPU renderer);
  trace: the ops trace (compiler/backend-godot, TestOpsTrace, all three forms), probe 28 (TestNonFiniteProbe),
    probe 29 (TestBlockProbe), probe 30 (TestCommandProbe), probe 35 (TestAnimProbe, and TestAnimSeedStop's stop for a
    seeded clock) and the early stops of vglogic's controllers (TestLogicForms);
  char: the harness's Char cases (run.sh <work> char);
  cam: the harness's camera and screen-bound cases (run.sh <work> cam), first for core/camera.gd;
  own, turns, drawn, shots: the harness's cases of a character in another's states, step after step, of what is drawn, and of projectiles (run.sh <work> own, ...);
  cmd: the harness's command matcher cases (run.sh <work> cmd), first for a file in vibugen_runtime/input;
  fourway: the four-way expression check (TestExprsFourWay, without its plants);
  ops: the harness's operator cases (run.sh <work> ops);
  halt: the halt in a release and a debug export (TestHalt), last for every file, as it exports twice.
A mutant none catches is a line nothing checks yet.
A check that could not run (the kit did not start or run Godot, Godot died, a test skipped, a harness run wrote
nothing) is an error, not a catch: the mutant runs once more, and one that errs twice is reported as not judged and
fails the run. A timeout among other runs is not judged there: the mutant runs again at the end alone, one job, nothing else running,
and a timeout there is a catch, named with (timeout, alone); a pass or a fail there is taken as it is. A timeout is the
run's own limit (TIMEOUT), the kit's watchdog, or a Go test's report of either (WATCHDOG).

    python runtimes/godot/harness/sweep.py <work folder> [--only <text>] [--jobs <n>] [--first edge|push|random|guard|ko|spark|custom|bind|pause|explod|override|reversal|ground|shots] [--failfast]

--first separates one probe from its group and tries it early; shots, the projectiles' four groups. --failfast stops a mutant's Go test group after
its first failure. Baselines always run without fail-fast. Each group writes its elapsed seconds and outcome to
<work>/sweep-timings.jsonl, replaced on each run. Concurrent groups overlap. A group that does not pass keeps, in its
row's "first", the first line of its output that says what failed and a few around it (excerpt below), so that a
failure seen once can be named afterwards.

--only sweeps the files whose path holds the text, given more than once for several; <text>:<first>-<last> sweeps
only those lines of them. --jobs runs n mutants at once,
each in a slot folder of its own (<work>/w0, w1, ...): its runtime copy, its results, its temporary folder and its
Godot user folder. The table is the same for any n.

Needs Go (cgo off, GOEXPERIMENT=arenas for the compiler), Python, GODOT_BIN, the Godot 4.8 engine, which runs only
through the owner's kit (addons/godot_kit), and VG_EXPRS_DRIVER, the expression driver oracle/exprs/build.sh builds.
The duration depends on the checks each mutant reaches. It writes <work>/sweep.md, one row per mutant, prints the ones nothing
caught, and fails if kit.py leftovers then finds a Godot that names the work folder.
"""
import concurrent.futures
import site
import json
import time
import os
from pathlib import Path
import queue
import re
import shutil
import subprocess
import sys
import threading
import traceback

HERE = os.path.dirname(os.path.abspath(__file__))
GODOT_ROOT = os.path.dirname(HERE)
REPO = os.path.dirname(os.path.dirname(GODOT_ROOT))
KIT = os.path.join(GODOT_ROOT, 'addons', 'godot_kit', 'kit.py')
FILES = sorted(os.path.relpath(os.path.join(d, f), GODOT_ROOT).replace(os.sep, '/')
               for d, _, fs in os.walk(os.path.join(GODOT_ROOT, 'vibugen_runtime')) for f in fs
               if f.endswith('.gd') and f != 'opcodes.gd')
SKIP = re.compile(r'^\s*(#|$|func |static func |else:|extends |class_name |const |var \w+ *(:=|:|=)|return\b|for |match |pass\b)')
FUNC = re.compile(r'^\s*(static )?func \w+\(.*\)\s*(-> *([\w.]+))?\s*:')
TIMEOUT = 300  # seconds a check may take: a hang's limit, not a slow machine's (at 180 a busy one timed out unaltered code)


def mutants(path):
    """Each (line number, original, mutated) for one file: whole statements only, never part of one."""
    lines = Path(path).read_text(encoding='utf-8').split('\n')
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
HARNESS_FAILED = re.compile(r'the kit did not (start|run)|Godot died |kit\.py leftovers:|is not set|no Python for the kit')
# Lines that say a Godot run inside a Go test hit a watchdog: the kit's own message when it kills a run
# (addons/godot_kit/cli/scratch.py, "Godot timed out after N seconds and was killed"), its exit code 124 as Go's exec
# reports it, the trace tests' own message for that code (trace_test.go, "the run did not finish in time"), and Go's
# own -test.timeout panic (10 minutes by default, never reached under TIMEOUT; kept so that a raised limit cannot make
# it a catch). A run that prints one is a timeout, judged as one below, never a catch on its own.
WATCHDOG = re.compile(r'Godot timed out after \d+ seconds|exit status 124\b|the run did not finish in time|'
                      r'panic: test timed out after')


def verdict(code, out):
    """A test binary's run: 'pass'; 'fail', a check failed or a test panicked; 'timeout', it or a Godot run inside it
    hung; or 'error', the harness failed (a harness line, a test that skipped instead of running, no test run)."""
    if code == 'timeout':
        return 'timeout'
    if HARNESS_FAILED.search(out) or re.search(r'(?m)^\s*--- SKIP:|VG_REQUIRE=1, and this check cannot run', out):
        return 'error'
    # FourWay checks in the parent and deliberately filters out every plant subtest.
    if 'no tests to run' in out and not re.search(r'(?m)^=== RUN +TestExprsFourWay$', out):
        return 'error'
    if code and WATCHDOG.search(out):
        return 'timeout'
    if code and re.search(r'(?m)^\s*--- FAIL:|^panic: ', out):  # a panicking test binary exits 2: a catch
        return 'fail'
    if not re.search(r'(?m)^=== RUN ', out):
        return 'error'
    return 'pass' if code == 0 and re.search(r'(?m)^PASS$', out) else 'error'


def probe_order():
    # Partition probes without duplication.
    probes = {'push': 'TestPushProbe', 'random': 'TestVarRandomProbe', 'edge': 'TestEdgeProbe',
              'guard': 'TestGuardDistProbe'}
    if '--first' not in sys.argv:
        return None, '^(' + '|'.join(probes.values()) + ')$'
    arg = sys.argv[sys.argv.index('--first') + 1:][:1]
    if arg == ['ko']:  # some of the KO's runs, before everything: they reach most of its lines
        return ('ko first', '^TestKOProbe$/^p59(a|c|h2|o|q)$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['guard']:
        return ('guard first', '^(TestGuardProbe|TestGuardDistProbe)$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['spark']:
        return ('spark first', '^(TestSparkProbe|TestOffsetProbe)$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['custom']:
        return ('custom first', '^TestCustomStateProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['bind']:
        return ('bind first', '^TestBindProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['pause']:
        return ('pause first', '^TestPauseProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['explod']:
        return ('explod first', '^TestExplodProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['override']:
        return ('override first', '^TestHitOverrideProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['reversal']:
        return ('reversal first', '^TestReversalDefProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['ground']:
        return ('ground first', '^TestGroundShift$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['shots']:  # several groups go first: main puts them there
        return None, '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['sprpriority']:
        return ('sprpriority first', '^TestSprPriorityProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if arg == ['persist']:
        return ('persist first', '^TestHitDefPersistProbe$'), '^(' + '|'.join(probes.values()) + ')$'
    if not arg or arg[0] not in probes:
        sys.exit('--first needs push, random, edge, guard, ko, spark, custom, bind, pause, explod, override, reversal, ground, shots, sprpriority or persist')
    first = probes.pop(arg[0])
    return (arg[0], '^' + first + '$'), '^(' + '|'.join(probes.values()) + ')$'


def test_args(binary, pattern, baseline):
    args = [binary, '-test.run', pattern, '-test.count', '1', '-test.v']
    if not baseline and '--failfast' in sys.argv:
        args.append('-test.failfast')
    return args


# The output of the check a thread ran last (keep), for the timings row of a check that does not pass.
_seen = threading.local()


def keep(out):
    _seen.out = out


def kept():
    return _seen.out


# The lines that say what failed, in the order they are looked for. A harness line or a watchdog anywhere; then, in the
# first failing test's own lines (from its === RUN to its --- FAIL, as a passing test may log a count of differences it
# expects), a panic, a script error, a stop by name, a count of differences that is not 0, a skip; then that
# test's first message line (file.go:line:, above its --- FAIL); with no --- FAIL (a binary that died), the same looked for in the whole output.
SAYS_WHAT_FAILED_ANYWHERE = [HARNESS_FAILED, WATCHDOG]
SAYS_WHAT_FAILED_IN_TEST = [re.compile(p) for p in (
    r'^panic: ', r'SCRIPT ERROR|Parse Error', r'the run (stopped|should stop)',
    r'\b[1-9]\d* (runs )?differ\b', r'--- SKIP:|VG_REQUIRE=1')]
GO_FAIL = re.compile(r'^\s*--- FAIL: (\S+)')
GO_MESSAGE = re.compile(r'^\s+\S+\.go:\d+: ')


def excerpt(out, n=10, width=200):
    """About n lines of a failing run's output, each cut to width, from the first line that says what failed
    (SAYS_WHAT_FAILED_ANYWHERE, then SAYS_WHAT_FAILED_IN_TEST in the first failing test's lines, then its first message),
    or the last n when no line says."""
    if not out:
        return '(no output: the run was killed at the time limit, or printed nothing)'
    lines = out.splitlines()

    def window(k):
        return '\n'.join(l.rstrip()[:width] for l in lines[k:k + n])
    for pattern in SAYS_WHAT_FAILED_ANYWHERE:
        k = next((i for i, l in enumerate(lines) if pattern.search(l)), None)
        if k is not None:
            return window(k)
    first, last = 0, len(lines)
    f = next((i for i, l in enumerate(lines) if GO_FAIL.search(l)), None)
    if f is not None:
        top = re.escape(GO_FAIL.search(lines[f]).group(1).split('/')[0])
        first = max((i for i in range(f) if re.match(r'^=== RUN\s+' + top + r'\s*$', lines[i])), default=0)
        last = f + 1
    for pattern in SAYS_WHAT_FAILED_IN_TEST:
        k = next((i for i in range(first, last) if pattern.search(lines[i])), None)
        if k is not None:
            return window(k)
    if f is not None:
        k = next((i for i in range(first, last) if GO_MESSAGE.search(lines[i])), f)
        return window(k)
    return window(max(0, len(lines) - n))


class Timings:
    # Include retries and slot baselines.
    def __init__(self, work, name):
        self.path = os.path.join(work, name + '-timings.jsonl')
        with open(self.path, 'w', encoding='utf-8'):
            pass

    def measure(self, slot, item, group, fn, *args):
        """fn(*args) timed, in a row of the timings file. fn gives a verdict, or a tuple whose first item is one and
        whose third, if it has one, is the output; else the output is what fn last passed to keep. A row whose verdict
        is not pass keeps its excerpt as "first"."""
        keep('')
        start = time.perf_counter()
        result = fn(*args)
        v = result[0] if isinstance(result, tuple) else result
        row = dict(slot=os.path.basename(slot), item=item, group=group,
                   seconds=round(time.perf_counter() - start, 4), verdict=v)
        if v != 'pass':
            row['first'] = excerpt(result[2] if isinstance(result, tuple) and len(result) > 2 else _seen.out)
        with _said, open(self.path, 'a', encoding='utf-8') as log:
            print(json.dumps(row), file=log)
        return result


def run(cmd, cwd, env=None):
    try:
        p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=TIMEOUT)
        return p.returncode, p.stdout + p.stderr
    except subprocess.TimeoutExpired:
        return 'timeout', ''


def cases_verdict(work, oracle, env, slot, kind, adapter):
    """A kind of the harness's cases (<work>/<kind>.cases and .expected, the oracle's), run on the slot's runtime copy
    through the kit and compared by the oracle. swaps.py runs one kind of them too."""
    res = os.path.join(slot, kind + '.results')
    if os.path.exists(res):
        os.remove(res)
    code, out = run([sys.executable, KIT, 'scratch', 'harness/runner.gd', '--project', os.path.join(slot, 'rt'),
                     '--no-import', '--strict', '--follow-parent', '--timeout', '120', '--', adapter, kind,
                     os.path.join(work, kind + '.cases'), res, 'vg-work=' + slot], work, slot_env(env, slot))
    keep(out)
    if code in ('timeout', 124):
        return 'timeout'
    if code == 3:
        return 'fail'  # a script error
    if code == 2 or not os.path.exists(res):
        return 'error'  # the kit never ran Godot, or Godot wrote nothing
    if code != 0:
        return 'error'
    compare, cout = run([oracle, '-compare', os.path.join(work, kind + '.expected'), res], work)
    keep(cout)
    return {0: 'pass', 1: 'fail'}.get(compare, 'error')


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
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

    if not todo:
        sys.exit('no mutations selected')

    first_group, probe = probe_order()
    assert os.environ.get('GODOT_BIN'), 'GODOT_BIN must name the Godot 4.8 engine'
    env = dict(os.environ, CGO_ENABLED='0', GOEXPERIMENT='arenas')
    exe = '.exe' if os.name == 'nt' else ''
    oracle = os.path.join(work, 'oracle' + exe)
    test = os.path.join(work, 'backend.test' + exe)
    assert run(['go', 'build', '-o', oracle, '.'], os.path.join(HERE, 'oracle'), env)[0] == 0
    assert run([oracle, '-gen', work], work)[0] == 0
    assert run(['go', 'test', '-c', '-o', test, './backend-godot'], os.path.join(REPO, 'compiler'), env)[0] == 0

    def harness(slot, kind, adapter):
        return cases_verdict(work, oracle, env, slot, kind, adapter)

    def test_caught(slot, pattern, baseline, own_appdata=False):
        """own_appdata keeps the user's APPDATA, where the editor finds its export templates: for a test that exports,
        and gives its projects names of their own instead."""
        tenv = slot_env(dict(env, VG_RUNTIME_SRC=os.path.join(slot, 'rt', 'vibugen_runtime')), slot)
        if own_appdata and 'APPDATA' in env:
            tenv['APPDATA'] = env['APPDATA']
        code, out = run(test_args(test, pattern, baseline), os.path.join(REPO, 'compiler', 'backend-godot'),
                        tenv)
        keep(out)
        return verdict(code, out)

    times = Timings(work, 'sweep')
    checks = [('blend', lambda s, b: test_caught(s, '^(TestBlendCases|TestPalfxCases)$', b)),
              ('trace', lambda s, b: test_caught(s, '^(TestOpsTrace|TestNonFiniteProbe|TestBlockProbe|TestCommandProbe|TestAnimProbe|TestAnimSeedStop|TestPhysProbe|TestPhysProbe40|TestAttackStop|TestLogicForms|TestIntroSkipHalt|TestVarRangeSetProbe|TestGlobalFlags)$', b)),
              # apart: with the common states grown, the trace group passed the time limit (231 s, 2026-12-20)
              # and trace3 apart too: trace passed it again with six jobs, 2026-12-22
              ('trace2', lambda s, b: test_caught(s, '^(TestRoundStartProbe|TestTimeOverProbe)$', b)),
              ('trace3', lambda s, b: test_caught(s, '^(TestCommonProbe|TestCommonProbe640|TestBolaWorld|TestBolaWorld46|TestCameraProbe|TestCameraProbe640|TestCameraSeedMoved)$', b)),
              ('hitdef', lambda s, b: test_caught(s, '^TestHitDefStorage$', b)),
              ('fall', lambda s, b: test_caught(s, '^TestFallProbe$', b)),  # apart: the time limit
              # probe 58i's twenty runs in two groups: together they come near the time limit
              ('fall58i', lambda s, b: test_caught(s, '^TestFallProbe58i$/^p58i(a|b|b09|r2|c|d|e|f|g|o)$', b)),
              ('fall58i2', lambda s, b: test_caught(s, '^TestFallProbe58i$/^p58i(h|i|j|k|l|m|mik|n|p|q)$', b)),
              ('ko', lambda s, b: test_caught(s, '^TestKOProbe$/^p59(a|b|c|d|e|f|g|v)$', b)),  # apart, in two: the same
              ('ko2', lambda s, b: test_caught(s, '^TestKOProbe$/^p59(h1|h2|k1|k2|l1|l2|n|o|p|q|r|s|t|u|w)$', b)),
              ('hit', lambda s, b: test_caught(s, '^TestHitProbe$', b)),  # apart: the time limit
              ('spark', lambda s, b: test_caught(s, '^(TestSparkProbe|TestOffsetProbe)$', b)),
              ('guard', lambda s, b: test_caught(s, '^TestGuardProbe$', b)),
              ('custom', lambda s, b: test_caught(s, '^TestCustomStateProbe$', b)),
              ('bind', lambda s, b: test_caught(s, '^TestBindProbe$', b)),
              ('pause', lambda s, b: test_caught(s, '^TestPauseProbe$', b)),
              ('explod', lambda s, b: test_caught(s, '^TestExplodProbe$', b)),
              ('override', lambda s, b: test_caught(s, '^TestHitOverrideProbe$', b)),
              ('reversal', lambda s, b: test_caught(s, '^TestReversalDefProbe$', b)),
              ('ground', lambda s, b: test_caught(s, '^TestGroundShift$', b)),
              ('sprpriority', lambda s, b: test_caught(s, '^TestSprPriorityProbe$', b)),
              ('persist', lambda s, b: test_caught(s, '^TestHitDefPersistProbe$', b)),
              ('probe', lambda s, b: test_caught(s, probe, b)),  # apart: the time limit
              ('bola53', lambda s, b: test_caught(s, '^(TestBolaWorld53a|TestBolaWorld53b)$', b)),  # apart: the same
              ('bola65', lambda s, b: test_caught(s, '^(TestBolaWorld65a|TestBolaWorld65b)$', b)),  # the throw, a KO and the next round
              ('bola68', lambda s, b: test_caught(s, '^(TestBolaWorld68a|TestBolaWorld68b)$', b)),  # the supers and their effects
              ('bola74', lambda s, b: test_caught(s, '^(TestBolaWorld74a|TestBolaWorld74c)$', b)),  # generated fights
              ('bola74b', lambda s, b: test_caught(s, '^(TestBolaWorld74b|TestBolaWorld74d)$', b)),
              ('char', lambda s, b: harness(s, 'char', 'res://harness/char_adapter.gd')),
              ('cam', lambda s, b: harness(s, 'cam', 'res://harness/camera_adapter.gd')),
              ('own', lambda s, b: harness(s, 'own', 'res://harness/camera_adapter.gd')),
              ('turns', lambda s, b: harness(s, 'turns', 'res://harness/camera_adapter.gd')),
              ('drawn', lambda s, b: harness(s, 'drawn', 'res://harness/camera_adapter.gd')),
              ('shots', lambda s, b: harness(s, 'shots', 'res://harness/camera_adapter.gd')),
              ('shotset', lambda s, b: test_caught(s, '^TestProjectileParams$', b)),
              ('shot78', lambda s, b: test_caught(s, '^(TestProjectileProbe|TestProjectileProbesFirst)$', b)),
              ('bola79', lambda s, b: test_caught(s, '^(TestBolaWorld79a|TestBolaWorld79b|TestBolaWorld79c)$', b)),
              ('placed', lambda s, b: test_caught(s, '^TestPlacedBy$', b)),
              ('helper', lambda s, b: test_caught(s, '^(TestHelperProbe|TestHelperProbeFirst)$', b)),
              ('bola81', lambda s, b: test_caught(s, '^(TestBolaWorld81a|TestBolaWorld81b|TestBolaWorld81c|TestBolaWorld81d)$', b)),
              ('helperhit', lambda s, b: test_caught(s, '^TestHelperHitProbe$', b)),
              ('helpershot', lambda s, b: test_caught(s, '^TestHelperShotProbe$', b)),
              ('team', lambda s, b: test_caught(s, '^(TestTeamProbe|TestSmallProbe|TestStoredParams)$', b)),
              ('pictures', lambda s, b: test_caught(s, '^(TestPictureProbe|TestBlowAtShotProbe)$', b)),
              ('bola83', lambda s, b: test_caught(s, '^(TestBolaWorld83a|TestBolaWorld83b|TestBolaWorld83c)$', b)),
              ('bola83b', lambda s, b: test_caught(s, '^(TestBolaWorld83d|TestBolaWorld83e)$', b)),
              ('cmd', lambda s, b: harness(s, 'cmd', 'res://harness/cmd_adapter.gd')),
              ('fourway', lambda s, b: test_caught(s, '^TestExprsFourWay$/none', b)),
              ('ops', lambda s, b: harness(s, 'ops', 'res://harness/value_adapter.gd'))]

    if '--first' in sys.argv and sys.argv[sys.argv.index('--first') + 1] == 'shots':
        checks.sort(key=lambda c: c[0] not in ('shots', 'shotset', 'shot78', 'bola79'))
    if first_group:
        checks.insert(0, (first_group[0], lambda s, b: test_caught(s, first_group[1], b)))

    def check(slot, all_checks=False, path='', item='baseline'):
        """The first check that catches the slot's runtime copy, or every one that does with all_checks; a tuple of
        the check's name when one timed out; None when one could not run (the harness failed). The command matcher's
        files run the command cases first: nothing else loads them."""
        caught = []
        order = sorted(checks, key=lambda c: c[0] != 'cmd') if '/input/' in path else checks
        if path.endswith('/camera.gd'):  # the camera's own file: its harness cases first
            order = sorted(checks, key=lambda c: c[0] != 'cam')
        if '/rendering/' in path:  # the drawing's own files: the golden image last, as it costs most
            order = order + [('golden', lambda s, b: test_caught(s, '^(TestGoldenImage|TestTurnedImage)$/^gl_compatibility$', b))]
        order = order + [('halt', lambda s, b: test_caught(s, '^TestHalt$', b, own_appdata=True))]
        for name, c in order:
            v = times.measure(slot, item, name, c, slot, all_checks)
            if v == 'error' and item == 'baseline':  # the harness failed, not a check: once more, as for a mutant
                say(f'{os.path.basename(slot)}: {item} {name} error, run again')
                v = times.measure(slot, item, name, c, slot, all_checks)
            if v in ('error', 'timeout'):
                say(f'{os.path.basename(slot)}: {item} {name} {v}')
                return (name,) if v == 'timeout' else None
            if v != 'pass':
                caught.append(name)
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
                     '; '.join(f'w{k}: ' + ('a check could not run' if c is None else
                                            f'{c[0]} timed out' if isinstance(c, tuple) else ', '.join(c) or 'none')
                               for k, c in enumerate(base)))
    def one(slot, m, alone=False):
        """The mutant's catcher. A timeout among other runs is not judged there: 'deferred' sends the mutant to be
        run again alone at the end, where a timeout is a catch, named (timeout, alone)."""
        f, n, old, new = m
        fresh(slot)
        p = os.path.join(slot, 'rt', f)
        lines = Path(p).read_text(encoding='utf-8').split('\n')
        assert lines[n - 1] == old
        lines[n - 1] = new
        Path(p).write_text('\n'.join(lines), encoding='utf-8', newline='\n')
        item = f'{f}:{n}' + (' (alone)' if alone else '')
        caught = check(slot, path=f, item=item)
        if caught is None:  # the harness failed, not a check: once more
            caught = check(slot, path=f, item=item)
        if isinstance(caught, tuple):
            by = f'{caught[0]} (timeout, alone)' if alone else 'deferred'
        else:
            by = 'error: the harness failed twice' if caught is None else ', '.join(caught) or 'nothing'
        say(f'{item} {by}')
        return by

    catchers = in_slots(work, todo, jobs(), one)
    # each mutant that timed out among others runs again alone, one job, nothing else running
    for k, m in enumerate(todo):
        if catchers[k] == 'deferred':
            catchers[k] = one(os.path.join(work, 'w0'), m, alone=True)
    rows = [f'| `{f}:{n}` | `{old.strip()}` | `{new.strip()}` | {by} |' for (f, n, old, new), by in zip(todo, catchers)]
    missed = [f'{f}:{n}  {old.strip()}' for (f, n, old, _), by in zip(todo, catchers) if by == 'nothing']
    with open(os.path.join(work, 'sweep.md'), 'w', encoding='utf-8', newline='\n') as w:
        if first_group:  # first-catcher labels change with --first: the table says so
            w.write(f'Made with --first {first_group[0]}: its check runs before the others, so a mutant it fails is '
                    'labelled with it here, where a run without the flag may label it otherwise.\n\n')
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


def finish(main):
    """Runs main, then kit.py leftovers on the work folder whatever happened, and fails if either failed: the run's
    own failure is printed first, then the leftovers'."""
    failure = None
    try:
        main()
    except SystemExit as e:
        if e.code not in (None, 0):
            failure = e
    except BaseException:
        traceback.print_exc()
        failure = SystemExit(1)
    if failure is not None and isinstance(failure.code, str):
        print(failure.code, file=sys.stderr, flush=True)
    if len(sys.argv) > 1 and '--list' not in sys.argv and os.path.isdir(sys.argv[1]):
        try:
            leftovers(os.path.abspath(sys.argv[1]))
        except SystemExit as e:
            print(e.code, file=sys.stderr, flush=True)
            failure = failure or SystemExit(1)
    if failure is not None:
        sys.exit(1)


if __name__ == '__main__':
    finish(main)
