#!/usr/bin/env python3
"""Which runtime lines does no test catch? A statement-deletion sweep, written for vibugen.

Each mutant changes one line of the runtime's files that step 3 ported (world, state_runner, entity, redirect,
state_def, char_data): a statement becomes pass, an if, elif or while condition becomes false, a bool field's default
flips and a number field's default changes. Each mutant runs against the two checks that cover the runtime: the ops
trace comparison (compiler/backend-godot, TestOpsTrace, plain and fallback forms) and the harness's Char cases
(run.sh <work> char). A mutant neither catches is a line nothing checks yet.

    python runtimes/godot/harness/sweep.py <work folder>

Needs Go (cgo off, GOEXPERIMENT=arenas for the compiler) and GODOT, a Godot 4.7 console binary. Slow: a few seconds a
mutant. It writes <work>/sweep.md, one row per mutant, and prints the ones nothing caught.
"""
import os
import re
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
GODOT_ROOT = os.path.dirname(HERE)
REPO = os.path.dirname(os.path.dirname(GODOT_ROOT))
FILES = ['vibugen_runtime/core/world.gd', 'vibugen_runtime/core/state_runner.gd', 'vibugen_runtime/core/entity.gd',
         'vibugen_runtime/core/redirect.gd', 'vibugen_runtime/controllers/state_def.gd',
         'vibugen_runtime/core/char_data.gd']
SKIP = re.compile(r'^\s*(#|$|func |static func |else:|extends |class_name |const |var \w+ *(:=|:|=)|return\b|for |match |pass\b)')
TIMEOUT = 180


def mutants(path):
    """Each (line number, original, mutated) for one file: whole statements only, never part of one."""
    lines = open(path, encoding='utf-8').read().split('\n')
    depth = 0
    out = []
    for i, l in enumerate(lines):
        start_depth = depth
        depth += l.count('(') + l.count('[') + l.count('{') - l.count(')') - l.count(']') - l.count('}')
        s = l.strip()
        indent = l[:len(l) - len(l.lstrip())]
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

    def check(label):
        """Runs both checks on the runtime copy in rt: (trace caught, char caught)."""
        res = os.path.join(work, 'char.results')
        if os.path.exists(res):
            os.remove(res)
        code, _ = run([godot, '--headless', '--quit-after', '2', '--path', rt, '-s', 'harness/runner.gd', '--',
                       'res://harness/char_adapter.gd', 'char', os.path.join(work, 'char.cases'), res], work)
        char = code == 'timeout' or not os.path.exists(res) or \
            run([oracle, '-compare', os.path.join(work, 'char.expected'), res], work)[0] != 0
        code, out = run([test, '-test.run', '^TestOpsTrace$', '-test.count', '1'],
                        os.path.join(REPO, 'compiler', 'backend-godot'),
                        dict(env, VG_RUNTIME_SRC=os.path.join(rt, 'vibugen_runtime')))
        trace = code != 0 or 'SKIP' in out
        return trace, char

    def fresh():
        if os.path.exists(rt):
            shutil.rmtree(rt)
        shutil.copytree(GODOT_ROOT, rt, ignore=shutil.ignore_patterns('.godot', 'oracle'))

    fresh()
    if check('baseline') != (False, False):
        sys.exit('the unaltered runtime does not pass both checks')
    rows, missed = [], []
    for f in FILES:
        for n, old, new in mutants(os.path.join(GODOT_ROOT, f)):
            fresh()
            p = os.path.join(rt, f)
            lines = open(p, encoding='utf-8').read().split('\n')
            assert lines[n - 1] == old
            lines[n - 1] = new
            open(p, 'w', encoding='utf-8', newline='\n').write('\n'.join(lines))
            trace, char = check(f'{f}:{n}')
            by = ', '.join(x for x, c in [('trace', trace), ('char', char)] if c) or 'nothing'
            rows.append(f'| `{f}:{n}` | `{old.strip()}` | `{new.strip()}` | {by} |')
            if by == 'nothing':
                missed.append(f'{f}:{n}  {old.strip()}')
            print(f'{f}:{n} {by}', flush=True)
    with open(os.path.join(work, 'sweep.md'), 'w', encoding='utf-8', newline='\n') as w:
        w.write('| Line | Original | Mutant | Caught by |\n|---|---|---|---|\n' + '\n'.join(rows) + '\n')
    print(f'{len(rows)} mutants, {len(rows) - len(missed)} caught, {len(missed)} caught by nothing:')
    for m in missed:
        print('  ' + m)


if __name__ == '__main__':
    main()
