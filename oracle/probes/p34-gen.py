#!/usr/bin/env python3
"""Probe 34's replay and names (oracle/probes/p34-bola-commands.md), written for vibugen.

    python oracle/probes/p34-gen.py <character.cmd> <configuration's common.cmd> <first frame> <out folder>

Writes p34.input, a replay script in which P1 performs each of the character's commands once, then each of the
configuration's, in a window of its own from <first frame>, and P2 presses nothing; and p34-names.txt, every command name, the character's first and then the
configuration's, each once, for the command overlay (oracle/driver/cmds.lua) and the prediction (oracle -cmdprobe
-all). P1 faces right, so F is R and B is L. A step's keys are pressed on one frame; a release ("~") holds them two
frames and lets go on the next step's; a hold ("/") presses them a frame before the next step and keeps them held to
the command's end; "$" (any direction that
holds this one) and ">" (nothing else between) need nothing more, since a window presses nothing but its steps; a step
that presses a key the step before pressed comes a frame after it, the key let go between (F, F). A command with no
keys (the configuration's placeholders), or whose steps cannot fit in its time (the character's "ia" commands: 32 steps in 1 tick, which only IKEMEN GO's
AI cheat completes) gets no window, nor one on the start button s, which a replay does not press.
"""
import re
import sys

DIRS = {'U': ['U'], 'D': ['D'], 'F': ['R'], 'B': ['L'], 'UF': ['U', 'R'], 'UB': ['U', 'L'], 'DF': ['D', 'R'],
        'DB': ['D', 'L']}
WINDOW = 40  # frames from one command's first press to the next's


def commands(path):
    """Each [Command] section's name, command and time, in the file's order."""
    text = open(path, encoding='latin-1').read()
    out = []
    for body in re.findall(r'^\s*\[Command\][^\n]*\n(.*?)(?=^\s*\[|\Z)', text, flags=re.S | re.I | re.M):
        d = {}
        for line in body.split('\n'):
            line = line.split(';')[0].strip()
            m = re.match(r'([\w.]+)\s*=\s*(.*)', line)
            if m:
                d[m.group(1).lower()] = m.group(2).strip()
        if 'name' in d:
            out.append((d['name'].strip('"'), d.get('command', ''), int(d.get('time', '15'))))
    return out


def steps(command):
    """Each step: its keys as the replay names them, and whether it is a release or a hold."""
    out = []
    for tok in command.split(','):
        tok = tok.strip().lstrip('>')
        release = tok.startswith('~')
        tok = re.sub(r'^~\d*', '', tok)
        hold = '/' in tok
        tok = tok.replace('/', '').replace('$', '')
        keys = []
        for k in tok.split('+'):
            k = k.strip()
            keys += DIRS.get(k, [k])
        out.append((keys, release, hold))
    return out


def main():
    cmd_path, common_path, first, out = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
    own, common = commands(cmd_path), commands(common_path)
    names = []
    for name, _, _ in own + common:
        if name not in names:
            names.append(name)
    lines, skipped, frame = [], [], first
    for name, command, time in own + common:
        st = steps(command)
        if not command or 's' in sum((k for k, _, _ in st), []) or len(st) > time + 1:
            skipped.append(name)
            continue
        f, holds, before = frame, [], []
        lines.append(f'# {name}: {command}')
        for keys, release, hold in st:
            if set(keys) & set(before):  # the same key again: let go of it for a frame first
                f += 1
            before = keys
            if hold:
                holds.append((f, keys))
                f += 1
            elif release:
                lines.append(f'{f}-{f + 1} p1 {"".join(keys)}')
                f += 2
            else:
                lines.append(f'{f} p1 {"".join(keys)}')
                f += 1
        last = max(f - 1, frame)
        for start, keys in holds:
            lines.append(f'{start}-{max(last, start + 1)} p1 {"".join(keys)}')
        frame += WINDOW
    with open(f'{out}/p34.input', 'w', encoding='utf-8', newline='\n') as w:
        w.write('# Probe 34 (p34-bola-commands.md): P1 performs each of its commands once, from frame '
                f'{first}; P2 presses nothing. Written by p34-gen.py.\n')
        w.write(f'# No window: {", ".join(skipped)}\n')
        w.write(f'seed 12345\npmtime 0\nframes {frame + WINDOW}\n')
        w.write('\n'.join(lines) + '\n')
    with open(f'{out}/p34-names.txt', 'w', encoding='utf-8', newline='\n') as w:
        w.write('\n'.join(names) + '\n')
    print(f'{len(own)} commands of the character, {len(common)} of the configuration, {len(names)} names; '
          f'{len(own) + len(common) - len(skipped)} windows, {len(skipped)} without; {frame + WINDOW} frames')


main()
