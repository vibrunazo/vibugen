#!/usr/bin/env python3
"""Measures which of Bola's units the runtime may leave out of a world run (p34-skips.md), written for vibugen: a unit
the build refuses is taken out of a copy of Bola, and probe 34's ours arm run in IKEMEN GO; the unit may be left out
only if every line of the run stays as it was (an entry the orchestrator's ruling marks "F only" may change the F
lines, which the runtime does not compare, and no other: check below).

    python oracle/probes/bola-skips.py <release> <work folder> <census> <input> reference|measure|plant|check [<unit>...]

<census> is the census of Bola's refusals, every reason of every unit (TestBolaRatchet writes it where VG_CENSUS_OUT
names: "unit<TAB>reason" lines). <input> is the replay (oracle/probes/p34.input, which the list is measured on, or
p43.input, which the world runs). Every run is that input with probe 34's ours arm (Bola against vgcmd on vgbolagold's
stage, VG_STCOMMON=common/vibugen-common.cns) in the headless build (VG_ENGINE=spikes/s2/headless/headless.exe), with
the command overlay (VG_CMDS=oracle/probes/p34-names.txt), from the repository's root:
  - reference runs Bola unaltered and keeps the trace and the command states as <work>/reference.trace and .cmds;
  - measure takes out, at once, every candidate: each unit of the census in a state the reference run enters (a state
    on its E lines, the round start's 5900, 190 and 191, and the states -1, -2 and -3 every tick runs). Where the run
    differs it halves the set until it has the units that change it, each alone, and a set whose halves each leave
    the run as it was is reported as one that changes it only together. Last, every unit left is taken out at once
    again, and the run must equal the reference. One candidate is planted (PLANTED: a controller the build writes,
    which only sets a variable): it must be found to change the run alone, or no list is written. It writes the units
    that may be left out to compiler/backend-godot/testdata/bola-skips.txt;
  - plant takes out the units named, together, and reports whether the run differs (a plant must);
  - check takes out, at once, every unit of the committed list but those marked "F only" (the list's third field),
    and the run must equal the reference on every line; then every unit, and the run may differ on F lines (palette
    effects, which the runtime does not compare) and no other. It reports the lines that differ by their letter.
A run equals the reference when every line of its trace (T, E, W, G, P, X and the rest, all but comments) and of its
command states is the same. Each run prints one line: equal, differs (how many lines, and the first), or invalid: a
unit whose text cannot be found in Bola's files, a run that exits non-zero, or one that writes no trace. An invalid
run is never a result; the script exits 1 on one. A unit is a controller ("file:line" of its [State] header: the lines
from it to the next header) or a Statedef's parameter juggle ("file:line the Statedef" with that reason: its juggle
line); any other unit of a Statedef is invalid. The copy is chars/zz-skip-bola (run.sh copies only folders of the
repository), removed at the end; the script refuses to start while it exists. The output folder is cleared before
each run.

With VG_SKIP_P2=bola, P2 is the same copy of Bola instead of vgcmd, with palette 2 (probe 53's arm, Bola against Bola,
p53-movement.md); VG_SKIP_FLAGS adds the run's own flags (probe 53's run b: "-time 2 -p2.life 500").
"""
import os
import re
import shutil
import subprocess
import sys

REPO = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
BOLA = 'chars/bola-v1.1'
COPY = 'chars/zz-skip-bola'
OUT = 'compiler/backend-godot/testdata/bola-skips.txt'
ROUND_START = {5900, 190, 191}
EVERY_TICK = {-1, -2, -3}
JUGGLE = 'the Statedef parameter juggle, not ported yet'
HEADER = ('# Bola\'s units the runtime may leave out of a world run: written by oracle/probes/bola-skips.py,\n'
          '# measured on probe 34\'s ours arm (p34-skips.md) to change no line the runtime compares; do not edit. The list only\n'
          '# shrinks. A third field marks an entry kept by the orchestrator\'s ruling: "F only" changes the F lines (palette\n'
          '# effects, which the runtime does not compare until the PalFX family, 1d) and no other; "by name" is skipped in probe\n'
          '# builds by name and changes no line. bola-skips.py check fails on any line of any other letter.\n')
# The planted candidate: a controller the build writes (state -3's VarSet of var(27), every tick of round state 2),
# which only sets a variable that nothing in this run reads. measure must find it changes the run, on W lines alone.
PLANTED = 'ss.sts:1709'


def body_lines(path):
    with open(path, encoding='utf-8', errors='replace') as f:
        return [l for l in f.read().splitlines() if not l.startswith('#')]


def bola_files():
    """Bola's state files as bytes, by their name in lower case (the census's names): name -> (path, lines)."""
    out = {}
    for root, _, files in os.walk(os.path.join(REPO, BOLA)):
        for name in files:
            if name.lower().endswith(('.cns', '.st', '.sts', '.cmd')):
                path = os.path.join(root, name)
                with open(path, 'rb') as f:
                    out[name.lower()] = (os.path.relpath(path, os.path.join(REPO, BOLA)), f.read().split(b'\n'))
    return out


def state_of(lines, k):
    """The state the line k (from 0) is in: the last [Statedef n] above it."""
    for j in range(k, -1, -1):
        m = re.match(rb'\s*\[\s*statedef\s+(-?\d+)', lines[j], re.I)
        if m:
            return int(m.group(1))
    return None


def span(lines, k, unit, reasons):
    """The lines (from 0, end excluded) a unit takes out, or the reason it cannot be."""
    if unit.endswith(' the Statedef'):
        if reasons != {JUGGLE}:
            return None, f'a Statedef unit with other reasons: {sorted(reasons)}'
        for j in range(k + 1, len(lines)):
            if re.match(rb'\s*\[', lines[j]):
                break
            if re.match(rb'\s*juggle\s*=', lines[j], re.I):
                return (j, j + 1), ''
        return None, 'no juggle line in its Statedef'
    if not re.match(rb'\s*\[\s*state\s', lines[k], re.I):
        return None, 'its line is no [State] header'
    end = k + 1
    while end < len(lines) and not re.match(rb'\s*\[', lines[end]):
        end += 1
    return (k, end), ''


def make_copy(files, cut):
    """Writes Bola's copy with the spans in cut ({name: [(a, b), ...]}) taken out, byte for byte otherwise."""
    shutil.rmtree(os.path.join(REPO, COPY), ignore_errors=True)
    shutil.copytree(os.path.join(REPO, BOLA), os.path.join(REPO, COPY))
    for name, spans in cut.items():
        rel, lines = files[name]
        drop = set()
        for a, b in spans:
            drop.update(range(a, b))
        with open(os.path.join(REPO, COPY, rel), 'wb') as f:
            f.write(b'\n'.join(l for i, l in enumerate(lines) if i not in drop))


def run(release, work, files, cut, inp):
    """Probe 34's ours arm with Bola's copy (or probe 53's, VG_SKIP_P2): its trace's and command states' lines, or why
    it is invalid."""
    make_copy(files, cut)
    run_dir, out = os.path.join(work, 'run'), os.path.join(work, 'out')
    shutil.rmtree(run_dir, ignore_errors=True)
    shutil.rmtree(out, ignore_errors=True)
    env = dict(os.environ, VG_ENGINE='spikes/s2/headless/headless.exe', VG_STCOMMON='common/vibugen-common.cns',
               VG_CMDS='oracle/probes/p34-names.txt',
               VG_CHARS=f'{COPY} tests/synthetic-fixtures/vgcmd tests/synthetic-fixtures/vgbolagold')
    args = ['-p1', 'zz-skip-bola/bola.def', '-p2', 'vgcmd/vgcmd.def', '-p1.color', '1', '-p2.color', '1',
            '-s', 'chars/vgbolagold/stage.def']
    if os.environ.get('VG_SKIP_P2') == 'bola':
        args[3], args[7] = 'zz-skip-bola/bola.def', '2'
    args += os.environ.get('VG_SKIP_FLAGS', '').split()
    r = subprocess.run(['bash', 'oracle/run.sh', release, run_dir, inp, out] + args, cwd=REPO, env=env,
                       capture_output=True, text=True, errors='replace')
    stem = os.path.join(out, os.path.basename(inp).replace('.input', ''))
    trace, cmds = stem + '.trace', stem + '.cmds'
    if r.returncode != 0:
        return None, f'run.sh exited {r.returncode}: {(r.stdout + r.stderr).strip().splitlines()[-1:]}'
    if not os.path.isfile(trace) or not body_lines(trace) or not os.path.isfile(cmds):
        return None, 'no trace or no command states written'
    return (body_lines(trace), body_lines(cmds)), ''


def letters(want, got):
    """How many lines differ by position, by the trace's first letter (C for a command line, count for a length)."""
    out = {}
    for which, (w, g) in enumerate(zip(want, got)):
        for a, b in zip(w, g):
            if a != b:
                k = 'C' if which else (b[:1] or '?')
                out[k] = out.get(k, 0) + 1
        if len(w) != len(g):
            out['count'] = out.get('count', 0) + abs(len(w) - len(g))
    return out


def verdict(want, got):
    """equal, or how many lines differ by position, of which kinds (the trace's first letter; C for a command line),
    and the first."""
    n, first, kinds = 0, None, set()
    for which, (w, g) in enumerate(zip(want, got)):
        d = [(a, b) for a, b in zip(w, g) if a != b]
        n += len(d) + abs(len(w) - len(g))
        kinds |= {('C' if which else (b[:1] or '?')) for _, b in d}
        if first is None and d:
            first = d[0][1][:70]
        if len(w) != len(g):
            kinds.add('count')
            if first is None:
                first = 'the line counts differ'
    return 'equal' if n == 0 else f'differs: {n} lines ({"".join(sorted(kinds))}), the first: {first}'


def main():
    if len(sys.argv) < 6 or sys.argv[5] not in ('reference', 'measure', 'plant', 'check'):
        sys.exit(__doc__)
    release, work, census_path, inp, what = (os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]),
                                             os.path.abspath(sys.argv[3]), sys.argv[4], sys.argv[5])
    if os.path.exists(os.path.join(REPO, COPY)):
        sys.exit(f'{COPY} exists: another measurement may be running')
    os.makedirs(work, exist_ok=True)
    files = bola_files()
    census = {}
    with open(census_path, encoding='utf-8') as f:
        for l in f:
            unit, why = l.rstrip('\n').split('\t')
            census.setdefault(unit, set()).add(why)
    ref_trace, ref_cmds = os.path.join(work, 'reference.trace'), os.path.join(work, 'reference.cmds')
    runs = [0]

    def judge(units, label, allow=''):
        """Runs with units taken out: True when the run differs (on a line whose letter is not in allow), False when
        equal; exits on an invalid run."""
        cut = {}
        for u in units:
            name, line = u.split()[0].rsplit(':', 1)
            if name.lower() not in files:
                sys.exit(f'{label} | invalid: {name} is none of Bola\'s state files')
            s, why = span(files[name.lower()][1], int(line) - 1, u, census.get(u, set()))
            if s is None:
                sys.exit(f'{label} | invalid: {u}: {why}')
            cut.setdefault(name.lower(), []).append(s)
        got, why = run(release, work, files, cut, inp)
        runs[0] += 1
        if got is None:
            sys.exit(f'{label} | invalid: {why}')
        v = verdict(want, got)
        by = letters(want, got)
        print(f'{label} | {v}' + (f' | by letter: {by}' if by else ''), flush=True)
        return any(k not in allow for k in by)

    try:
        if what == 'reference':
            got, why = run(release, work, files, {}, inp)
            if got is None:
                sys.exit(f'reference: invalid: {why}')
            for path, lines in zip((ref_trace, ref_cmds), got):
                with open(path, 'w', encoding='utf-8', newline='\n') as f:
                    f.write('\n'.join(lines) + '\n')
            print(f'reference: {len(got[0])} trace lines, {len(got[1])} command lines')
            return
        if not os.path.isfile(ref_trace):
            sys.exit(f'no {ref_trace}: run "reference" first')
        want = (body_lines(ref_trace), body_lines(ref_cmds))
        if what == 'plant':
            judge(sys.argv[6:], 'plant ' + ', '.join(sys.argv[6:]))
            return
        if what == 'check':
            with open(os.path.join(REPO, OUT), encoding='utf-8') as f:
                rows = [l.split('\t') for l in f.read().splitlines() if l and not l.startswith('#')]
            listed = [r[0] for r in rows]
            f_only = [r[0] for r in rows if len(r) > 2 and r[2].startswith('F only')]
            rest = [u for u in listed if u not in f_only]
            bad = judge(rest, f'check: the {len(rest)} units of the list not marked F only, out at once')
            if f_only:
                bad = judge(listed, f'check: all {len(listed)} units out at once, F lines allowed', 'F') or bad
            if bad:
                sys.exit(1)
            return
        entered = {int(l.split()[7]) for l in want[0] if l.startswith('E ') and l.split()[2] == '0'}
        states = entered | ROUND_START | EVERY_TICK
        cands = []
        for u in sorted(census):
            name, line = u.split()[0].rsplit(':', 1)
            if census[u] and name.lower() in files and state_of(files[name.lower()][1], int(line) - 1) in states:
                cands.append(u)
        cands.append(PLANTED)
        print(f'states run: {sorted(states)}; {len(cands)} candidates, the planted {PLANTED} among them', flush=True)
        keep, together = [], []

        def find(units, depth):
            if not judge(units, f'{"  " * depth}{len(units)} out'):
                return
            if len(units) == 1:
                keep.append(units[0])
                return
            half = len(units) // 2
            before = len(keep) + len(together)
            find(units[:half], depth + 1)
            find(units[half:], depth + 1)
            if len(keep) + len(together) == before:
                together.append(units)

        find(cands, 0)
        if PLANTED not in keep:
            sys.exit(f'the planted {PLANTED} was not found to change the run alone: no list written')
        bad = set(keep) | {u for g in together for u in g}
        skips = [u for u in cands if u not in bad]
        if skips and judge(skips, f'all {len(skips)} that may be left out, at once'):
            sys.exit('the units left out one by one stay equal, but not all at once: no list written')
        # the entries the orchestrator's rulings keep carry their note (the third field) into the new list
        with open(os.path.join(REPO, OUT), encoding='utf-8') as f:
            notes = {r[0]: r[2] for r in (l.split('\t') for l in f.read().splitlines() if l and not l.startswith('#'))
                     if len(r) > 2}
        with open(os.path.join(REPO, OUT), 'w', encoding='utf-8', newline='\n') as f:
            f.write(HEADER)
            for u in sorted(set(skips) | set(notes)):
                note = f'\t{notes[u]}' if u in notes else ''
                f.write(f'{u}\t{"; ".join(sorted(census.get(u, ())))}{note}\n')
        keep.remove(PLANTED)
        print(f'{len(skips)} may be left out; {len(keep)} cannot, each alone, besides the plant: {keep}; '
              f'{len(together)} sets change the run only together: {together}; {runs[0]} runs')
    finally:
        shutil.rmtree(os.path.join(REPO, COPY), ignore_errors=True)


if __name__ == '__main__':
    main()
