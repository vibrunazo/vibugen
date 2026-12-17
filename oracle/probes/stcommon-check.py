#!/usr/bin/env python3
"""Probes 41, 42 and 57's checks of vibugen's common states in IKEMEN GO (p41-common.md, p42-common.md, p57-gethit-common.md), written for
vibugen: the plants each page names, and the controller-deletion sweep of common/vibugen-common.cns.

    python oracle/probes/stcommon-check.py <release> <work folder> <probe> reference|plants|sweep

<probe> is p41 (Bola), p42 (vgcommon at 320), p42-640 (vgcommon640), or p57a or p57b (vggh, the get-hit states). Every run is the probe's ours arm in the
headless build (VG_ENGINE=spikes/s2/headless/headless.exe, VG_STCOMMON), from the repository's root:
  - reference runs the unaltered file and keeps its trace as <work>/<probe>-reference.trace; plants and sweep need it;
  - plants runs each plant of the probe's page, one at a time, its change made in a copy of the file;
  - sweep removes each controller of a state of our file that the probe runs, one at a time. Those are the states the
    reference trace's E lines show (the state number, the seventh field after the E) on any tick, for any entity,
    and the round start's 5900, 190 and 191, which each run within a tick before the first E line shows a state
    (no line shows them), less the states the character writes itself, whose own version runs in place of ours.
    A state entered and left within one tick at another time shows on no E line: its controllers are printed
    "not entered", as are those of every state not run.
Each prints one line per run: caught (the trace differs from the reference anywhere: the first differing line's tick,
and how many lines differ), survives (the same lines), or invalid: a plant whose text does not occur exactly once, a
run that exits non-zero, or a run that writes no trace. An invalid run is never a catch, and the script exits 1 if
any run was invalid. The output folder is cleared before each run; the copy is common/zz-check.cns (run.sh takes a
file of the repository), removed at the end, and the script refuses to start while it exists.
"""
import os
import re
import shutil
import subprocess
import sys

REPO = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
COMMON = 'common/vibugen-common.cns'
COPY = 'common/zz-check.cns'
VGCOMMON = 'tests/synthetic-fixtures/vgcommon'
VGGH = 'tests/synthetic-fixtures/vggh'
ROUND_START = {5900, 190, 191}
PROBES = {
    'p41': dict(input='oracle/probes/p41.input', chars=None, args=[], own='chars/bola-v1.1'),
    'p42': dict(input='oracle/probes/p42.input', chars=VGCOMMON,
                args=['-p1', 'vgcommon/vgcommon.def', '-p2', 'vgcommon/vgcommon.def'], own=VGCOMMON),
    'p42-640': dict(input='oracle/probes/p42.input', chars=VGCOMMON,
                    args=['-p1', 'vgcommon/vgcommon640.def', '-p2', 'vgcommon/vgcommon640.def'], own=VGCOMMON),
    'p57a': dict(input='oracle/probes/p57a.input', chars=VGGH, args=['-p1', 'vggh/vggh.def', '-p2', 'vggh/vggh.def'],
                 own=VGGH),
    'p57b': dict(input='oracle/probes/p57b.input', chars=VGGH, args=['-p1', 'vggh/vggh.def', '-p2', 'vggh/vggh51.def'],
                 own=VGGH),
}
STAND, CROUCH = 'const(movement.stand.friction.threshold)', 'const(movement.crouch.friction.threshold)'
FLAGS = 'flag = nowalk\nflag2 = noautoturn'
# Each plant: its label, then (state, the text in that state, its replacement).
PLANTS = {
    'p41': [('state 52: control on its fifth tick', (52, '[State 52, control]\ntype = CtrlSet\ntrigger1 = time = 3',
                                                     '[State 52, control]\ntype = CtrlSet\ntrigger1 = time = 4'))],
    'p42': [('state 0: < 2', (0, STAND, '2')),
            ('state 10: < 0', (10, CROUCH, '0')),
            ('state 11: < 0', (11, CROUCH, '0')),
            ('state 52: < 2', (52, STAND, '2')),
            ('state 106: < 2', (106, STAND, '2')),
            ('state 50: > -2', (50, 'const240p(-2)', '-2')),
            ('state 100: nowalk removed', (100, FLAGS, 'flag = noautoturn')),
            ('state 100: noautoturn removed', (100, FLAGS, 'flag = nowalk'))],
    'p42-640': [('state 50: > -2', (50, 'const240p(-2)', '-2'))],
    'p57a': [('state 5000: high and low swapped', (5000, 'ifelse(gethitvar(groundtype) = 1, 5000, 5010)',
                                                   'ifelse(gethitvar(groundtype) = 1, 5010, 5000)')),
             ('state 5001: HitVelSet removed', (5001, 'type = HitVelSet\ntrigger1 = time = 0', 'type = Null\ntrigger1 = time = 0')),
             ('state 5001: 0.6 made 0.5', (5001, 'x = .6', 'x = .5')),
             ('state 5001: slide time with >', (5001, 'time >= gethitvar(slidetime)', 'time > gethitvar(slidetime)')),
             ('state 5001: no +10 for a low hit', (5001, '5005 + 10 * (gethitvar(groundtype) = 2)', '5005')),
             ('state 5010: base 5010', (5010, 'value = 5020 + gethitvar(animtype)', 'value = 5010 + gethitvar(animtype)')),
             ('state 5011: ends in 0', (5011, 'value = 11\nctrl = 1', 'value = 0\nctrl = 1')),
             ('state 5001: DefenceMulSet removed', (5001, 'type = DefenceMulSet', 'type = Null')),
             ('state 5000: the animation held removed', (5000, 'type = ChangeAnim\ntrigger1 = time > 0', 'type = Null\ntrigger1 = time > 0')),
             ('state 5000: airborne removed', (5000, 'type = StateTypeSet', 'type = Null')),
             ('state 5000: the shake over always to 5001', (5000, ', 5030, 5001)', ', 5001, 5001)'))],
    'p57b': [('state 5000: the 5051 branch removed', (5000, 'trigger1 = time = 0 && gethitvar(animtype) >= 4 && selfanimexist',
                                                      'trigger1 = 0 && gethitvar(animtype) >= 4 && selfanimexist'))],
}


def body_lines(path):
    with open(path, encoding='utf-8', errors='replace') as f:
        return [l for l in f.read().splitlines() if not l.startswith('#')]


def own_states(folder):
    """The states a character's own files write: every [Statedef n] under its folder."""
    out = set()
    for root, _, files in os.walk(os.path.join(REPO, folder)):
        for name in files:
            if name.lower().endswith(('.cns', '.st', '.sts', '.cmd')):
                with open(os.path.join(root, name), encoding='latin-1') as f:
                    out |= {int(n) for n in re.findall(r'^\s*\[\s*statedef\s+(-?\d+)', f.read(), re.I | re.M)}
    return out


def run(release, work, probe, text):
    """Runs the probe's ours arm with text as the common file: its trace's lines, or the reason it is invalid."""
    p = PROBES[probe]
    with open(os.path.join(REPO, COPY), 'w', encoding='utf-8', newline='\n') as f:
        f.write(text)
    run_dir, out = os.path.join(work, 'run'), os.path.join(work, 'out')
    shutil.rmtree(run_dir, ignore_errors=True)
    shutil.rmtree(out, ignore_errors=True)
    env = dict(os.environ, VG_ENGINE='spikes/s2/headless/headless.exe', VG_STCOMMON=COPY)
    env.pop('VG_CHARS', None)
    if p['chars']:
        env['VG_CHARS'] = p['chars']
    r = subprocess.run(['bash', 'oracle/run.sh', release, run_dir, p['input'], out] + p['args'], cwd=REPO, env=env,
                       capture_output=True, text=True, errors='replace')
    trace = os.path.join(out, os.path.basename(p['input']).replace('.input', '.trace'))
    if r.returncode != 0:
        return None, f'run.sh exited {r.returncode}: {(r.stdout + r.stderr).strip().splitlines()[-1:]}'
    if not os.path.isfile(trace) or not body_lines(trace):
        return None, 'no trace written'
    return body_lines(trace), ''


def verdict(want, got):
    diffs = [(a, b) for a, b in zip(want, got) if a != b]
    n = len(diffs) + abs(len(want) - len(got))
    if n == 0:
        return 'survives'
    first = diffs[0][1] if diffs else (got[len(want)] if len(got) > len(want) else want[len(got)])
    tick = first.split()[1] if len(first.split()) > 1 else '?'
    return f'caught: {n} lines differ, the first on tick {tick} ({first[:60]})'


def state_span(text, no):
    i = text.index(f'[Statedef {no}]')
    j = text.find('\n[Statedef', i + 1)
    return i, (len(text) if j < 0 else j + 1)


def main():
    if len(sys.argv) != 5 or sys.argv[3] not in PROBES or sys.argv[4] not in ('reference', 'plants', 'sweep'):
        sys.exit(__doc__)
    release, work, probe, what = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), sys.argv[3], sys.argv[4]
    if os.path.exists(os.path.join(REPO, COPY)):
        sys.exit(f'{COPY} exists: another check may be running')
    os.makedirs(work, exist_ok=True)
    with open(os.path.join(REPO, COMMON), encoding='utf-8') as f:
        src = f.read()
    ref = os.path.join(work, f'{probe}-reference.trace')
    invalid = 0
    try:
        if what == 'reference':
            got, why = run(release, work, probe, src)
            if got is None:
                sys.exit(f'reference: invalid: {why}')
            with open(ref, 'w', encoding='utf-8', newline='\n') as f:
                f.write('\n'.join(got))
            print(f'reference: {len(got)} lines in {ref}')
            return
        if not os.path.isfile(ref):
            sys.exit(f'no {ref}: run "reference" first')
        want = body_lines(ref)
        entered = ({int(l.split()[7]) for l in want if l.startswith('E ')} | ROUND_START) - own_states(
            PROBES[probe]['own'])
        if what == 'plants':
            jobs = []
            for label, (no, old, new) in PLANTS[probe]:
                i, j = state_span(src, no)
                body = src[i:j]
                if body.count(old) != 1:
                    jobs.append((label, None, f'the plant\'s text occurs {body.count(old)} times in state {no}'))
                else:
                    jobs.append((label, src[:i] + body.replace(old, new) + src[j:], ''))
        else:
            lines, jobs, state, cur = src.split('\n'), [], None, None
            blocks = []
            for k, l in enumerate(lines):
                m = re.match(r'\[Statedef (-?\d+)\]', l)
                if m:
                    state, cur = int(m.group(1)), None
                    continue
                m = re.match(r'\[State (-?\d+), ([^\]]*)\]', l)
                if m:
                    cur = [state, m.group(2), k, k]
                    blocks.append(cur)
                elif cur is not None and l.strip() and not l.startswith(';'):
                    cur[3] = k
            for st, name, a, b in blocks:
                if st in entered:
                    jobs.append((f'{st} | {name}', '\n'.join(lines[:a] + lines[b + 1:]), ''))
                else:
                    print(f'{st} | {name} | not entered', flush=True)
        for label, text, why in jobs:
            got = None
            if text is not None:
                got, why = run(release, work, probe, text)
            if got is None:
                invalid += 1
                print(f'{label} | invalid: {why}', flush=True)
            else:
                print(f'{label} | {verdict(want, got)}', flush=True)
    finally:
        if os.path.exists(os.path.join(REPO, COPY)):
            os.remove(os.path.join(REPO, COPY))
    if invalid:
        sys.exit(f'{invalid} invalid runs')


if __name__ == '__main__':
    main()
