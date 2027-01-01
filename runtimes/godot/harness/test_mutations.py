"""Run with python -B -m unittest test_mutations from this directory."""
import contextlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import backend_tests
import cmd_plants
import swaps
import sweep


PASS = '=== RUN   TestCase\n--- PASS: TestCase\nPASS\n'
FAIL = '=== RUN   TestCase\n--- FAIL: TestCase\nFAIL\n'
CAUGHT = '=== RUN   TestCase\n    case_test.go:7: plain form: compared E 10; 3 differ\n--- FAIL: TestCase\nFAIL\n'


class MutationTests(unittest.TestCase):
    def test_verdict(self):
        for code, out, expected in [
                (0, PASS, 'pass'), (1, FAIL, 'fail'), (2, FAIL, 'fail'),
                (2, '=== RUN   TestCase\npanic: runtime error: index out of range\n\ngoroutine 1 [running]:\n', 'fail'),
                (2, 'panic: in init\n', 'fail'), (0, PASS + 'panic: printed by a test that passed\n', 'pass'),
                (1, FAIL + 'ERROR: Godot timed out after 60 seconds and was killed.', 'timeout'),
                (1, FAIL + '    trace_test.go:139: the run did not finish in time', 'timeout'),
                (2, '=== RUN   TestCase\npanic: test timed out after 10m0s\n', 'timeout'),
                (1, FAIL + 'timed out waiting for nothing in particular', 'fail'),
                (0, 'PASS\n', 'error'), (0, PASS + 'testing: warning: no tests to run', 'error'),
                (0, PASS.replace('TestCase', 'TestExprsFourWay') + 'testing: warning: no tests to run', 'pass'),
                (1, FAIL + '    --- SKIP: TestOther', 'error'), (0, PASS + '--- SKIP: TestOther', 'error'),
                (1, FAIL + 'the kit did not run', 'error'), (1, FAIL + 'Godot died in x.gd: exit 7', 'error'), (1, FAIL + 'VG_REQUIRE=1, and this check cannot run', 'error'),
                ('timeout', '', 'timeout'), (1, FAIL + 'exit status 124', 'timeout')]:
            self.assertEqual(sweep.verdict(code, out), expected, out)

    def test_excerpt(self):
        """The excerpt starts at the line that says what failed, holds Go's message above its --- FAIL line, cuts each
        line, and says so when there is no output."""
        self.assertTrue(sweep.excerpt(CAUGHT).startswith('    case_test.go:7: plain form: compared E 10; 3 differ'))
        go = '=== RUN   TestA\n' + ''.join(f'log {k}\n' for k in range(20)) + '    a_test.go:3: want 1, got 2\n' \
             '--- FAIL: TestA (0.01s)\nFAIL\n'
        self.assertEqual(sweep.excerpt(go).splitlines()[0:2], ['    a_test.go:3: want 1, got 2', '--- FAIL: TestA (0.01s)'])
        panic = PASS + 'x\npanic: runtime error\n' + 'goroutine 1\n' * 30
        self.assertEqual(sweep.excerpt(panic).splitlines()[0], 'panic: runtime error')
        self.assertEqual(len(sweep.excerpt(panic).splitlines()), 10)
        self.assertTrue(sweep.excerpt(FAIL + 'the kit did not run: no engine').startswith('the kit did not run'))
        self.assertEqual(sweep.excerpt('SCRIPT ERROR: ' + 'x' * 500), 'SCRIPT ERROR: ' + 'x' * 186)
        self.assertEqual(sweep.excerpt('a\nb\n'), 'a\nb')
        self.assertIn('no output', sweep.excerpt(''))
        # a passing test's logged count is not what failed: the failing test's own message is
        logged = ('=== RUN   TestA\n    a_test.go:9: plain form: 420 differ\n--- PASS: TestA\n=== RUN   TestB\n'
                  '    b_test.go:4: want 1, got 2\n--- FAIL: TestB\nFAIL\n')
        self.assertEqual(sweep.excerpt(logged).splitlines()[0], '    b_test.go:4: want 1, got 2')
        logged = logged.replace('want 1, got 2', 'plain form: 3 differ')
        self.assertEqual(sweep.excerpt(logged).splitlines()[0], '    b_test.go:4: plain form: 3 differ')
        # a stop by name, before the count of the ticks it left out
        self.assertIn('the run stopped: STOP 4', sweep.excerpt(logged.replace('    b_test.go:4', '    b_test.go:3: the run stopped: STOP 4'+chr(10)+'    b_test.go:4')).splitlines()[0])
        # a panic printed by a passing test is not one either
        self.assertEqual(sweep.excerpt(PASS + 'panic: printed\n' + logged).splitlines()[0],
                         '    b_test.go:4: plain form: 3 differ')

    def test_cmd_plants_apply(self):
        for label, path, old, new, _ in cmd_plants.PLANTS:
            text = (Path(cmd_plants.GODOT_ROOT) / path).read_text(encoding='utf-8')
            self.assertEqual(text.count(old), 1, label)
            self.assertNotEqual(old, new, label)

    def test_backend_tests(self):
        """One test's result is a pass only for exit 0 and its own single PASS; only a measurement may skip."""
        for name, code, out, expected in [
                ('TestCase', 0, PASS, 'pass'), ('TestCase', 1, FAIL, 'fail'), ('TestCase', 1, PASS, 'fail'),
                ('TestCase', 0, 'PASS\n', 'fail'), ('TestOther', 0, PASS, 'fail'), ('TestCase', 0, PASS + PASS, 'fail'),
                ('TestCase', 0, PASS.replace('--- PASS', '--- SKIP'), 'fail'),
                ('TestCase', 0, PASS + '    --- SKIP: TestCase/one\n', 'fail'),
                ('TestLoadTime', 0, '--- SKIP: TestLoadTime (0.00s)\nPASS\n', 'asked')]:
            self.assertEqual(backend_tests.verdict(name, code, out), expected, out)

    def test_backend_run(self):
        """The runner ends with 0 only when every test the binary lists passes, and runs each once, but for those left
        out by name, each of which must be one the binary lists."""
        asked = backend_tests.ASKED
        names = sorted(asked | backend_tests.OWN_APPDATA | set(backend_tests.LONG)) + ['TestNew']
        for failing, without, expected in [(None, [], 0), ('TestNew', [], 1), (None, ['TestGoldenImage', 'TestNew'], 0),
                                           ('TestNew', ['TestGoldenImage'], 1), (None, ['TestGone'], None)]:
            ran = []

            def run(cmd, **kw):
                if '-test.list' in cmd:
                    return subprocess.CompletedProcess(cmd, 0, '\n'.join(names) + '\n', '')
                if cmd[0] == 'go':
                    return subprocess.CompletedProcess(cmd, 0, '', '')
                name = cmd[cmd.index('-test.run') + 1].strip('^$')
                ran.append(name)
                result = 'SKIP' if name in asked else 'FAIL' if name == failing else 'PASS'
                return subprocess.CompletedProcess(cmd, int(result == 'FAIL'), f'--- {result}: {name} (0.00s)\n', '')

            argv, said = ['--without', ','.join(without)] if without else [], io.StringIO()
            with tempfile.TemporaryDirectory() as tmp, patch.object(sys, 'argv', ['script', tmp] + argv), \
                    patch.object(backend_tests.subprocess, 'run', run), contextlib.redirect_stdout(said), \
                    self.assertRaises(SystemExit) as end:
                backend_tests.main()
            if expected is None:
                self.assertIn('TestGone', end.exception.code)
                self.assertEqual(ran, [])
                continue
            self.assertEqual(end.exception.code, expected)
            self.assertEqual(sorted(ran), sorted(set(names) - set(without)))
            for name in without:
                self.assertIn(name, said.getvalue().splitlines()[-1])

    def test_partition(self):
        for name in ['edge', 'push', 'random']:
            with patch.object(sys, 'argv', ['script', 'work', '--first', name]):
                early, rest = sweep.probe_order()
                self.assertEqual(early[0], name)
                for test in ['TestEdgeProbe', 'TestPushProbe', 'TestVarRandomProbe']:
                    self.assertEqual(sum(bool(re.match(p, test)) for p in [early[1], rest]), 1)

    def test_drivers(self):
        for driver in [sweep, swaps]:
            for outcome in ['survive', 'catch', 'timeout', 'timeout-once', 'baseline-error-once']:
                for failfast in [True, False]:
                    with self.subTest(driver=driver.__name__, outcome=outcome, failfast=failfast), \
                            tempfile.TemporaryDirectory() as tmp:
                        self.exercise(driver, outcome, Path(tmp), failfast)

    def exercise(self, driver, outcome, tmp, failfast):
        rt = tmp / 'runtimes/godot'
        rt.mkdir(parents=True)
        (tmp / 'compiler').mkdir()
        (rt / 'case.gd').write_text('original\n')
        work = tmp / 'work'
        argv = ['script', str(work), '--jobs', '2', '--first', 'edge'] + (['--failfast'] if failfast else [])

        hung = []

        def run(cmd, cwd, env=None):
            if 'scratch' in cmd:
                Path(cmd[-2]).touch()
            if '-test.run' not in cmd:
                return 0, ''
            changed = (Path(env['VG_RUNTIME_SRC']).parent / 'case.gd').read_text().strip() == 'changed'
            if ('-test.failfast' in cmd) != (changed and failfast) or '-test.v' not in cmd:
                raise AssertionError(cmd)
            if not changed and outcome == 'baseline-error-once' and not hung:
                hung.append(cmd)
                return 0, ''  # no test's PASS: the harness failed
            if changed and outcome == 'catch':
                return 1, CAUGHT
            if changed and (outcome == 'timeout' or outcome == 'timeout-once' and not hung):
                hung.append(cmd)
                return 'timeout', ''
            return 0, PASS

        with contextlib.ExitStack() as stack:
            stack.enter_context(patch.object(sys, 'argv', argv))
            stack.enter_context(patch.dict(os.environ, GODOT_BIN='unused'))
            stack.enter_context(contextlib.redirect_stdout(io.StringIO()))
            stack.enter_context(patch.object(sweep, 'run', run))  # cases_verdict's, which swaps.py calls too
            stack.enter_context(patch.multiple(driver, REPO=str(tmp), GODOT_ROOT=str(rt), run=run))
            if driver is sweep:
                stack.enter_context(patch.multiple(driver, FILES=['case.gd'],
                                    mutants=lambda _: [(1, 'original', 'changed')]))
            else:
                stack.enter_context(patch.object(swaps, 'swaps', lambda: [
                    ('plain', 'runtimes/godot/case.gd', 'case', [('original', 'changed')])]))
            driver.main()
        rows = [json.loads(line) for line in (work / (driver.__name__ + '-timings.jsonl')).read_text().splitlines()]
        groups = (['edge', 'blend', 'trace', 'trace2', 'trace3', 'hitdef', 'fall', 'fall58i', 'fall58i2', 'ko', 'ko2', 'hit', 'spark', 'guard', 'custom', 'bind', 'pause', 'explod', 'override', 'reversal', 'ground', 'sprpriority', 'persist', 'probe', 'bola53', 'bola65', 'bola68', 'bola74', 'bola74b', 'char', 'cam', 'own', 'turns', 'drawn', 'shots', 'shotset', 'shot78', 'bola79', 'placed', 'helper', 'bola81', 'helperhit', 'helpershot', 'team', 'pictures', 'bola83', 'bola83b', 'cmd',
                   'fourway', 'ops', 'halt'] if driver is sweep else
                  ['edge', 'blend', 'trace', 'trace2', 'trace3', 'probe', 'hitdef', 'fall', 'fall58i', 'fall58i2', 'ko', 'ko2', 'hit', 'spark', 'guard', 'custom', 'bind', 'pause', 'explod', 'override', 'reversal', 'sprpriority', 'persist', 'shotset', 'shot78', 'bola79', 'placed', 'helper', 'bola81', 'helperhit', 'helpershot', 'team', 'pictures', 'sum', 'bola83', 'bola83b', 'own', 'turns', 'drawn', 'shots', 'char', 'cam', 'cmd', 'bola53', 'bola65', 'bola68', 'bola74', 'bola74b', 'ground', 'holds', 'fourway', 'golden',
                   'compiler'])
        for slot in ['w0', 'w1']:
            ran = [r['group'] for r in rows if r['item'] == 'baseline' and r['slot'] == slot]
            again = [r['group'] for r in rows if r['item'] == 'baseline' and r['slot'] == slot and r['verdict'] == 'error']
            self.assertEqual(ran, again + groups)
        self.assertEqual([r['group'] for r in rows if r['item'] != 'baseline'],
                         {'survive': groups, 'baseline-error-once': groups, 'catch': ['edge'], 'timeout': ['edge', 'edge'],
                          'timeout-once': ['edge'] + groups}[outcome])
        # what a check that did not pass printed, in its row; nothing in a row that passed
        for r in rows:
            if r['verdict'] == 'pass':
                self.assertNotIn('first', r)
            elif r['verdict'] == 'fail':
                self.assertEqual(r['first'].splitlines()[0], '    case_test.go:7: plain form: compared E 10; 3 differ')
            elif outcome == 'baseline-error-once':
                self.assertEqual((r['item'], r['verdict']), ('baseline', 'error'))
            else:
                self.assertEqual(r['verdict'], 'timeout')
                self.assertIn('no output', r['first'])
        self.assertEqual(sum('first' in r for r in rows),
                         {'survive': 0, 'catch': 1, 'timeout': 2, 'timeout-once': 1, 'baseline-error-once': 1}[outcome])
        alone = [r['item'].endswith(' (alone)') for r in rows if r['item'] != 'baseline']
        self.assertEqual(alone, [False] + [True] * (len(alone) - 1) if outcome.startswith('timeout') else
                         [False] * len(alone))
        table = (work / (driver.__name__ + '.md')).read_text()
        self.assertIn('Made with --first edge', table)
        want = {'survive': 'nothing', 'catch': 'edge', 'timeout': 'edge (timeout, alone)', 'timeout-once': 'nothing',
                'baseline-error-once': 'nothing'}
        self.assertRegex(table, r'\| ' + re.escape(want[outcome]) + r' \|')

    def test_finish_order(self):
        """The run's own failure is printed before the leftovers', and both fail the run."""
        err = io.StringIO()

        def main():
            sys.exit('the run failed first')

        def leftovers(work):
            sys.exit('Godot processes left')
        with tempfile.TemporaryDirectory() as tmp, patch.object(sys, 'argv', ['script', tmp]), \
                patch.object(sweep, 'leftovers', leftovers), contextlib.redirect_stderr(err):
            with self.assertRaises(SystemExit) as e:
                sweep.finish(main)
        self.assertEqual(e.exception.code, 1)
        text = err.getvalue()
        self.assertLess(text.index('the run failed first'), text.index('Godot processes left'))
