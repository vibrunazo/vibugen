"""Every test of compiler/backend-godot, each in a process of its own, several at a time.

    python runtimes/godot/harness/backend_tests.py <work folder> [--jobs <n>] [--without <test>,<test>...]

The same tests `go test ./backend-godot` runs one after another: the list is the test binary's own (-test.list), so a
new test is run without being named here. Each test gets a temporary folder and a Godot user folder no running test
shares, as the sweep's do. Exit 0 only when every test listed gave exactly one result and it is a pass; the three
measurements that run only when asked (ASKED) skip, and nothing else may. No test is tried twice. Each test's output is
kept in the work folder. --without leaves tests out by name, and its last line names them; a name the binary does not
list fails the run, so that a renamed test is not left out unsaid (tests/clean-clone.sh, which gives each its reason).
Needs the environment tests/full-run.sh sets.
"""
import os
import re
import subprocess
import sys
import time

import sweep

ASKED = {'TestOpsBench', 'TestExportBench', 'TestLoadTime', 'TestKfmMatches', 'TestBenchmarkCount', 'TestLocalFights'}  # VG_BENCH, VG_BENCH_EXPORT, VG_LOADTIME, VG_KFM, VG_COUNT, VG_FIGHTS
OWN_APPDATA = {'TestHalt'}  # exports a game: the templates are in the user's folder; its projects have names of their own
LONG = ['TestKOProbe', 'TestGuardProbe', 'TestFallProbe58i', 'TestExprsFourWay', 'TestBindProbe', 'TestPauseProbe',
        'TestGoldenImage', 'TestHitProbe', 'TestFallProbe', 'TestEdgeProbe', 'TestCustomStateProbe', 'TestPushProbe',
        'TestBolaWorld53a', 'TestTimeOverProbe']  # started first, the longest before the others, so that no long one runs alone at the end; the order changes no result


def verdict(name, code, out):
    """'pass', 'asked' (a measurement that ran for nobody) or 'fail', from one test's exit status and -test.v output."""
    results = re.findall(r'^--- (PASS|FAIL|SKIP): (\S+)', out, re.M)
    inner = re.search(r'^\s+--- (FAIL|SKIP): ', out, re.M)
    if code != 0 or len(results) != 1 or results[0][1] != name or inner:
        return 'fail'
    if results[0][0] == 'SKIP':
        return 'asked' if name in ASKED else 'fail'
    return 'pass' if results[0][0] == 'PASS' else 'fail'


def main():
    work = os.path.abspath(sys.argv[1])
    jobs = int(sys.argv[sys.argv.index('--jobs') + 1]) if '--jobs' in sys.argv else 4
    without = sys.argv[sys.argv.index('--without') + 1].split(',') if '--without' in sys.argv else []
    os.makedirs(work, exist_ok=True)
    package = os.path.join(sweep.REPO, 'compiler', 'backend-godot')
    binary = os.path.join(work, 'backend.test.exe')
    subprocess.run(['go', 'test', '-vet=off', '-c', '-o', binary, '.'], cwd=package, check=True)
    listed = subprocess.run([binary, '-test.list', '.*'], cwd=package, check=True, capture_output=True, text=True)
    names = [n for n in listed.stdout.split() if n.startswith('Test')]
    if not names or len(set(names)) != len(names) or not ASKED | OWN_APPDATA | set(LONG) <= set(names):
        sys.exit('the list of tests is empty, holds one twice, or lacks one named here')
    if not set(without) <= set(names):
        sys.exit(f'no such test to leave out: {", ".join(sorted(set(without) - set(names)))}')
    names = [n for n in names if n not in without]
    names.sort(key=lambda n: LONG.index(n) if n in LONG else len(LONG))

    def one(slot, name):
        env = sweep.slot_env(dict(os.environ), slot)
        if name in OWN_APPDATA and 'APPDATA' in os.environ:
            env['APPDATA'] = os.environ['APPDATA']
        start = time.time()
        p = subprocess.run([binary, '-test.run', f'^{name}$', '-test.count', '1', '-test.v', '-test.timeout', '60m',
                            '-test.parallel', '3'],  # TestExprsFourWay's plants
                           cwd=package, env=env, capture_output=True, text=True, encoding='utf-8', errors='replace')
        out = p.stdout + p.stderr
        with open(os.path.join(work, name + '.log'), 'w', encoding='utf-8') as f:
            f.write(out)
        got = verdict(name, p.returncode, out)
        line = f'{got:5} {time.time() - start:6.1f} s  {name}'
        if got == 'fail':
            line += f'\nexit {p.returncode}\n' + '\n'.join(out.splitlines()[-60:])
        sweep.say(line)
        return got

    start = time.time()
    got = sweep.in_slots(work, names, jobs, one)
    print(f'{len(names)} tests listed, {got.count("pass")} passed, {got.count("asked")} run only when asked, '
          f'{got.count("fail")} failed; {time.time() - start:.0f} s, {jobs} at a time'
          + (f'; {len(without)} left out by name: {", ".join(without)}' if without else ''))
    sys.exit(0 if got.count('pass') + got.count('asked') == len(names) else 1)


if __name__ == '__main__':
    main()
