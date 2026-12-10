#!/usr/bin/env python3
"""Which runtime lines does no test catch? A statement-deletion sweep, written for vibugen.

Each mutant changes one line of the runtime's GDScript files (every one but the generated opcode table): a statement
becomes pass, an if, elif or while condition becomes false, a bool field's default flips, a number field's default
changes, and a return's value changes as its function's type allows (a bool is negated, a number gets 1 added, an
object becomes null, a bare return becomes pass). Each mutant runs against the checks that cover the runtime, cheapest
first, and stops at the first that catches it:
  trace: the ops trace (compiler/backend-godot, TestOpsTrace, all three forms), probe 28 (TestNonFiniteProbe) and
    probe 29 (TestBlockProbe);
  char: the harness's Char cases (run.sh <work> char);
  fourway: the four-way expression check (TestExprsFourWay, without its plants);
  ops: the harness's operator cases (run.sh <work> ops).
A mutant none catches is a line nothing checks yet.

    python runtimes/godot/harness/sweep.py <work folder> [--only <text>]

--only sweeps the files whose path holds the text, given more than once for several.

Needs Go (cgo off, GOEXPERIMENT=arenas for the compiler), GODOT, a Godot 4.7 console binary, and VG_EXPRS_DRIVER, the
expression driver oracle/exprs/build.sh builds. Slow: up to twenty seconds a mutant. It writes <work>/sweep.md, one
row per mutant, and prints the ones nothing caught.
"""
import os
import re
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
GODOT_ROOT = os.path.dirname(HERE)
REPO = os.path.dirname(os.path.dirname(GODOT_ROOT))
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


def run(cmd, cwd, env=None):
    try:
        p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=TIMEOUT)
        return p.returncode, p.stdout + p.stderr
    except subprocess.TimeoutExpired:
        return 'timeout', ''


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
    godot = os.environ['GODOT']
    env = dict(os.environ, CGO_ENABLED='0', GOEXPERIMENT='arenas')
    exe = '.exe' if os.name == 'nt' else ''
    oracle = os.path.join(work, 'oracle' + exe)
    test = os.path.join(work, 'backend.test' + exe)
    assert run(['go', 'build', '-o', oracle, '.'], os.path.join(HERE, 'oracle'), env)[0] == 0
    assert run([oracle, '-gen', work], work)[0] == 0
    assert run(['go', 'test', '-c', '-o', test, './backend-godot'], os.path.join(REPO, 'compiler'), env)[0] == 0
    rt = os.path.join(work, 'rt')
    tenv = dict(env, VG_RUNTIME_SRC=os.path.join(rt, 'vibugen_runtime'))

    def harness(kind, adapter):
        res = os.path.join(work, kind + '.results')
        if os.path.exists(res):
            os.remove(res)
        code, _ = run([godot, '--headless', '--quit-after', '2', '--path', rt, '-s', 'harness/runner.gd', '--',
                       adapter, kind, os.path.join(work, kind + '.cases'), res], work)
        return code == 'timeout' or not os.path.exists(res) or \
            run([oracle, '-compare', os.path.join(work, kind + '.expected'), res], work)[0] != 0

    def test_caught(pattern):
        code, out = run([test, '-test.run', pattern, '-test.count', '1'], os.path.join(REPO, 'compiler', 'backend-godot'),
                        tenv)
        return code != 0 or 'SKIP' in out

    checks = [('trace', lambda: test_caught('^(TestOpsTrace|TestNonFiniteProbe|TestBlockProbe)$')),
              ('char', lambda: harness('char', 'res://harness/char_adapter.gd')),
              ('fourway', lambda: test_caught('^TestExprsFourWay$/none')),
              ('ops', lambda: harness('ops', 'res://harness/value_adapter.gd'))]

    def check(label, all_checks=False):
        """The first check that catches the runtime copy in rt, or every one that does with all_checks."""
        caught = []
        for name, c in checks:
            if c():
                caught.append(name)
                if not all_checks:
                    break
        return caught

    def fresh():
        if os.path.exists(rt):
            shutil.rmtree(rt)
        shutil.copytree(GODOT_ROOT, rt, ignore=shutil.ignore_patterns('.godot', 'oracle'))

    fresh()
    if check('baseline', all_checks=True):
        sys.exit('the unaltered runtime does not pass every check')
    rows, missed, catchers = [], [], []
    only = [sys.argv[i + 1] for i, a in enumerate(sys.argv) if a == '--only']
    for f in FILES:
        if only and not any(o in f for o in only):
            continue
        for n, old, new in mutants(os.path.join(GODOT_ROOT, f)):
            fresh()
            p = os.path.join(rt, f)
            lines = open(p, encoding='utf-8').read().split('\n')
            assert lines[n - 1] == old
            lines[n - 1] = new
            open(p, 'w', encoding='utf-8', newline='\n').write('\n'.join(lines))
            by = ', '.join(check(f'{f}:{n}')) or 'nothing'
            rows.append(f'| `{f}:{n}` | `{old.strip()}` | `{new.strip()}` | {by} |')
            catchers.append(by)
            if by == 'nothing':
                missed.append(f'{f}:{n}  {old.strip()}')
            print(f'{f}:{n} {by}', flush=True)
    with open(os.path.join(work, 'sweep.md'), 'w', encoding='utf-8', newline='\n') as w:
        w.write('| Line | Original | Mutant | Caught by |\n|---|---|---|---|\n' + '\n'.join(rows) + '\n')
    first = {}
    for by in catchers:
        first[by] = first.get(by, 0) + 1
    print(f'{len(rows)} mutants, {len(rows) - len(missed)} caught, {len(missed)} caught by nothing; first caught by: '
          + ', '.join(f'{k} {n}' for k, n in sorted(first.items())))
    for m in missed:
        print('  ' + m)


if __name__ == '__main__':
    main()
