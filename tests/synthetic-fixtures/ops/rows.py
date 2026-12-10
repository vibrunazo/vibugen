#!/usr/bin/env python3
"""The rows of probe 12 (oracle/probes/p12-operators.md) and the fixture they make.

Each operator and function a MUGEN character can write, with an undefined operand in each position; then rows about
types and width; then a redirect before each function. Row i stores its expression e as fvar(i) = e and var(i) = !e.
Storing undefined stores 0 (VarSet reads the value with ToF or ToI, and both give 0 for undefined), and ! keeps
undefined. So:

    undefined     fvar(i) = 0, var(i) = 0
    a value x     fvar(i) = x, var(i) = 1 if x is 0, else 0

The expected values were written by hand from reading IKEMEN GO v1.0.0 (bytecode.go and compiler.go), before the run.
The reason for each group is beside it. f32() only rounds a number as a float32 store does.

    python rows.py write          write ops.cns beside this file
    python rows.py vars           print the -vgvars list
    python rows.py table          print the rows and their expected values as a Markdown table
    python rows.py check TRACE    compare a trace's V lines with the expected values
    python rows.py check TRACE --p2-localcoord 640
                                  the same, for P2 the variant ops640.def (localcoord 640): a redirect's term reads
                                  the target's velocity times its local scale over the caller's (row 226), and cond,
                                  run from the target, reads it unscaled (row 225)
"""
import math
import os
import struct
import sys

U = '(enemy(1), life)'  # undefined: there is no enemy(1) in a two-player match
UNDEF = 'U'
FIRST = 100  # the first row's index

ROWS = []  # (expression, P1's value, P2's value, group)


def f32(x):
    return struct.unpack('<f', struct.pack('<f', x))[0]


def row(expr, p1, p2=None, group=''):
    if '{prev}' in expr:
        expr = expr.replace('{prev}', str(FIRST + len(ROWS) - 1))
    ROWS.append((expr, p1, p1 if p2 is None else p2, group))


# 1. Binary operators, undefined on each side and 5 on the other. Arithmetic, comparisons and bitwise operators read
# undefined as 0 (ToI, ToF). The result type is the smaller of the two types, and VT_Undefined (4) sorts above VT_Int
# (2), so these take the integer path. / and % by undefined divide by 0, which gives undefined. ** takes the integer
# path: 0 ** 5 = 0, and 5 ** 0 = 1. In a CNS controller &&, || and ^^ compile to bland, blor and blxor (c.block is
# set there), which read undefined as false.
for op, left, right in [
        ('+', 5, 5), ('-', -5, 5), ('*', 0, 0), ('/', 0, UNDEF), ('%', 0, UNDEF), ('**', 0, 1),
        ('=', 0, 0), ('!=', 1, 1), ('<', 1, 0), ('>', 0, 1), ('<=', 1, 0), ('>=', 0, 1),
        ('&', 0, 0), ('|', 5, 5), ('^', 5, 5), ('&&', 0, 0), ('||', 1, 1), ('^^', 1, 1)]:
    row(f'{U} {op} 5', left, group='binary')
    row(f'5 {op} {U}', right, group='binary')

# 2. Unary operators. neg and ~ have no guard: -U negates ToI(U) and gives the int 0, and ~U is ^0 = -1. ! keeps
# undefined (blnot).
row(f'-{U}', 0, group='unary')
row(f'~{U}', -1, group='unary')
row(f'!{U}', UNDEF, group='unary')

# 3. Undefined beside a float takes the float path (the smaller type is VT_Float), so U + 0.5 is 0.5. Beside an int
# the result is an int, so (U + 1) / 2 divides as integers.
row(f'{U} + 0.5', 0.5, group='undefined and type')
row(f'({U} + 1) / 2', 0, group='undefined and type')

# 4. Range checks. Undefined in any of the three places gives undefined (rangeCheck), and != is the range check
# followed by ! (expRange), which keeps it. The controls put a defined value on each bound: life / 200 is 5, the lower
# bound, and life / 100 is 10, the upper.
FORMS = ['[{a},{b}]', '[{a},{b})', '({a},{b}]', '({a},{b})']
for op in ['=', '!=']:
    for form in FORMS:
        row(f'{U} {op} ' + form.format(a=0, b=10), UNDEF, group='range')
        row(f'5 {op} ' + form.format(a=U, b=10), UNDEF, group='range')
        row(f'5 {op} ' + form.format(a=0, b=U), UNDEF, group='range')
for op, results in [('=', (1, 1, 0, 0)), ('!=', (0, 0, 1, 1))]:
    for form, r in zip(FORMS, results):
        row(f'life / 200 {op} ' + form.format(a=5, b=10), r, group='range control')
for form, r in zip(FORMS, (1, 0, 1, 0)):
    row('life / 100 = ' + form.format(a=5, b=10), r, group='range control')

# 5. Functions. abs, the trigonometric functions, floor and ceil return undefined unchanged. exp, ln and log have no
# guard, but they compute on the undefined value's NaN, and SetF stores a NaN result as undefined. ifelse and cond,
# compiled to run (not folded), read an undefined condition as false and give the third argument.
for fn in ['abs', 'acos', 'asin', 'atan', 'ceil', 'cos', 'exp', 'floor', 'ln', 'sin', 'tan']:
    row(f'{fn}({U})', UNDEF, group='function')
row(f'log({U}, 16)', UNDEF, group='function')
row(f'log(2, {U})', UNDEF, group='function')
for fn in ['ifelse', 'cond']:
    row(f'{fn}({U}, 5, 7)', 7, group='function')
    row(f'{fn}(1, {U}, 7)', UNDEF, group='function')
    row(f'{fn}(0, 5, {U})', UNDEF, group='function')

# 6. ifelse evaluates all three arguments before it chooses (they are compiled in line before OC_ifelse). cond jumps
# over the branch it does not take. Each tick var(303) and var(304) are set to 0 first; the trace reads them after.
row('ifelse(1, 5, var(303) := 9)', 5, group='evaluation')
row('cond(1, 5, var(304) := 9)', 5, group='evaluation')

# 7. Types and width.
# The result of ifelse has the type of the branch taken: 3 / 2 divides as integers and 5.0 / 2 as floats. Under one
# type for both branches P1 would read 1.5.
row('ifelse(teamside = 1, 3, 5.0) / 2', 1, 2.5, group='type')
# ** with an int base and a positive int exponent stays an int; a negative exponent takes the float path.
row('(life / 500) ** 5', 32, group='type')
row('(life / 500) ** -1', 0.5, group='type')
# Each operation rounds to float32 (add adds two float32 and SetF keeps a float32). A chain with no store in between
# rounds as the same sum built through two stores: 16777216 + 1 rounds back to 16777216 each time. Carried in float64
# to the store, the chain would give 16777218.
row('fvar(300) + 1.0 + 1.0', 16777216, group='type')
row('fvar(300) + 1.0', 16777216, group='type')
row('fvar({prev}) + 1.0', 16777216, group='type')
# 0.1 + 0.2 + 0.3, in float32 at each step. This one cannot tell the two apart: the float64 sum rounded once at the
# store gives the same float32.
SUM3 = f32(f32(f32(0.1) + f32(0.2)) + f32(0.3))
row('fvar(301) + 0.2 + 0.3', SUM3, group='type')
row('fvar(301) + 0.2', f32(f32(0.1) + f32(0.2)), group='type')
row('fvar({prev}) + 0.3', SUM3, group='type')
# An int that passes 2^31 by addition wraps (int32 addition in Go): -2147483648 / 2. Without the wrap, 1073741824.
row('(var(302) + 1) / 2', -1073741824, group='type')

# 8. In a CNS controller && and || give 1 or 0, not an operand: inside a state controller the compiler takes the
# bland and blor path. Outside one (ZSS) it compiles jumps that leave an operand on the stack; that is not run here.
row('life && 7', 1, group='logical')
row('life || 7', 1, group='logical')
row('(life - 1000) && 7', 0, group='logical')
row('(life - 1000) || 7', 1, group='logical')

# 9. A redirect before a function. abs, exp, ln, cos, sin, tan, acos, asin, atan, floor, ceil (all through mathFunc),
# log and ifelse are compiled with rdreset first, which uses up the redirect, so their arguments are read in the
# caller. cond is compiled as OC_run under the redirect, and its whole body runs in the redirect's target. P1 moves at
# 3 and its enemy at 1; P2 the reverse. Each argument begins with vel x, so without the reset it would read the enemy.
for expr, fn in [
        ('abs(vel x)', lambda x: x),
        ('exp(vel x)', lambda x: f32(math.exp(x))),
        ('ln(vel x + 1)', lambda x: f32(math.log(x + 1))),
        ('cos(vel x)', lambda x: f32(math.cos(x))),
        ('sin(vel x)', lambda x: f32(math.sin(x))),
        ('tan(vel x)', lambda x: f32(math.tan(x))),
        ('acos(vel x / 4)', lambda x: f32(math.acos(x / 4))),
        ('asin(vel x / 4)', lambda x: f32(math.asin(x / 4))),
        ('atan(vel x)', lambda x: f32(math.atan(x))),
        ('floor(vel x * 1.5)', lambda x: math.floor(x * 1.5)),
        ('ceil(vel x * 1.5)', lambda x: math.ceil(x * 1.5)),
        ('log(vel x + 1, 16)', lambda x: f32(math.log(16) / math.log(x + 1))),
        ('ifelse(1, vel x, 0)', lambda x: x)]:
    row(f'enemy, {expr}', fn(3.0), fn(1.0), group='redirect')
row('enemy, cond(1, vel x, 0)', 1, 3, group='redirect')
row('enemy, vel x', 1, 3, group='redirect control')
# The redirect's target is still checked: with no enemy(1) the redirected block is skipped and gives undefined, though
# the function inside would have read the caller.
row('enemy(1), abs(vel x)', UNDEF, group='redirect')
row('enemy(1), cond(1, vel x, 0)', UNDEF, group='redirect')

# 10. Added after the first run (the orchestrator's review of step 3c). The bitwise operators convert both operands
# with ToI and always take the int path: (5.6 + 0.1) & 3 is 5 & 3 = 1, and dividing it by 2 divides ints.
row('(fvar(301) + 5.6) & 3', 1, group='bitwise type')
row('((fvar(301) + 5.6) & 3) / 2', 0, group='bitwise type')

# 11. Result types: (T * 0 + 1) / 2 is 0.5 when T is a float, and 0 when it is an int, a bool or undefined (the int
# path). One row for each trigger the generator could not type at first, and one for each type of argument of each
# trigger keyed by an argument. From the interpreter's pushes (scope-table.md):
#   var, sysvar: int; fvar, sysfvar: float (varGet and the like return BytecodeInt or BytecodeFloat);
#   ProjContactTime and the like: int, or undefined (projTimeTrigger); P2BodyDist x and y: float, P2 exists here;
#   Const: data.life int, data.fall.defence_mul float; GetHitVar: animtype int, xveladd float, guarded bool;
#   Pos, Vel, HitVel, ScreenPos, CameraPos, P2Dist x: float;
#   RootDist and ParentDist x: undefined for a player that is not a helper (root() and parent() give nil), so these two
#   rows give 0 and show only that; their float type needs a helper.
for expr, v in [
        ('var(302)', 0), ('fvar(300)', 0.5), ('sysvar(0)', 0), ('sysfvar(0)', 0.5),
        ('projcontacttime(0)', 0), ('projguardedtime(0)', 0), ('projhittime(0)', 0), ('projcanceltime(0)', 0),
        ('p2bodydist x', 0.5), ('p2bodydist y', 0.5),
        ('const(data.life)', 0), ('const(data.fall.defence_mul)', 0.5),
        ('gethitvar(animtype)', 0), ('gethitvar(xveladd)', 0.5), ('gethitvar(guarded)', 0),
        ('pos x', 0.5), ('vel x', 0.5), ('hitvel x', 0.5), ('screenpos x', 0.5), ('camerapos x', 0.5),
        ('p2dist x', 0.5), ('rootdist x', 0), ('parentdist x', 0)]:
    row(f'({expr} * 0 + 1) / 2', v, group='result type')

# 12. Added for the Godot backend (Milestone 1a, step 3), whose plain form writes an int stored to an fvar as float(i)
# when the int's range stays within 2^24, and rounds it through a float32 store otherwise. ToF is float32(int), so an
# int a float32 cannot hold is stored rounded: 2147483647 - 2130706430 is 16777217, stored as 16777216. A store of the
# int as a double would give 16777217.
row('var(302) - 2130706430', 16777216, group='int to float')

# Variables read besides the rows: the set-up values and the evaluation rows' assignments.
EXTRA = [('f300', 16777216), ('f301', f32(0.1)), ('302', 2147483647), ('303', 9), ('304', 0)]

HEAD = """; Written by rows.py (probe 12, oracle/probes/p12-operators.md): change rows.py, not this file.
; Constants: ordinary values, the same as the fixture fx's.
[Data]
life = 1000
power = 3000
attack = 100
defence = 100
fall.defence_up = 50
liedown.time = 60
airjuggle = 15
sparkno = 2
guard.sparkno = 40
KO.echo = 0
volume = 0
IntPersistIndex = 60
FloatPersistIndex = 40

[Size]
xscale = 1
yscale = 1
ground.back = 15
ground.front = 16
air.back = 12
air.front = 12
height = 60
attack.dist = 160
proj.attack.dist = 90
proj.doscale = 0
head.pos = -5, -90
mid.pos = -5, -60
shadowoffset = 0
draw.offset = 0, 0

[Velocity]
walk.fwd = 2.4
walk.back = -2.2
run.fwd = 4.6, 0
run.back = -4.5, -3.8
jump.neu = 0, -8.4
jump.back = -2.55
jump.fwd = 2.5
runjump.back = -2.55, -8.1
runjump.fwd = 4, -8.1
airjump.neu = 0, -8.1
airjump.back = -2.55
airjump.fwd = 2.5

[Movement]
airjump.num = 1
airjump.height = 35
yaccel = .44
stand.friction = .85
crouch.friction = .82

; The fixture state: P1 (team side 1) moves forward at 3 a tick, P2 at 1. Row i stores its expression e as
; fvar(i) = e and var(i) = !e: undefined gives 0 and 0, a value x gives x and (x = 0).
[Statedef 1000]
type = S
movetype = I
physics = N
anim = 0
ctrl = 0
velset = 0, 0

[State 1000, speed]
type = VelSet
trigger1 = 1
x = ifelse(teamside = 1, 3, 1)
"""

SETUP = [('fv', 300, '16777216.0'), ('fv', 301, '0.1'), ('v', 302, '2147483647'), ('v', 303, '0'), ('v', 304, '0')]


def varset(name, kind, index, value):
    return f'\n[State 1000, {name}]\ntype = VarSet\ntrigger1 = 1\n{kind} = {index}\nvalue = {value}\n'


def write():
    text = HEAD
    for kind, index, value in SETUP:
        text += varset(f'set-up {kind} {index}', kind, index, value)
    for k, (expr, _, _, _) in enumerate(ROWS):
        i = FIRST + k
        text += varset(f'row {i}', 'fv', i, expr)
        text += varset(f'row {i} not', 'v', i, f'!({expr})')
    path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'ops.cns')
    with open(path, 'w', newline='\n') as f:
        f.write(text)
    print(f'{path}: {len(ROWS)} rows, fvar and var {FIRST} to {FIRST + len(ROWS) - 1}')


def var_list():
    names = []
    for k in range(len(ROWS)):
        names += [f'f{FIRST + k}', str(FIRST + k)]
    return names + [name for name, _ in EXTRA]


def show(v):
    if v == UNDEF:
        return 'undefined'
    if isinstance(v, int):
        return str(v)
    return '%.9g' % v


def table():
    print('| Row | Group | Expression | P1 | P2 |')
    print('|---|---|---|---|---|')
    for k, (expr, p1, p2, group) in enumerate(ROWS):
        cell = expr.replace('|', '\\|')
        print(f'| {FIRST + k} | {group} | `{cell}` | {show(p1)} | {show(p2) if p2 != p1 else ""} |')
    for name, v in EXTRA:
        what = ('fvar(' + name[1:] + ')') if name.startswith('f') else ('var(' + name + ')')
        print(f'| | set-up | `{what}` | {show(v)} | |')


def expected_pair(v):
    if v == UNDEF:
        return 0.0, 0
    return f32(v), 1 if v == 0 else 0


# With ops640.def as P2 (localcoord 640, local scale 0.5): row 226, enemy, vel x, is the enemy's velocity times the
# enemy's local scale over the caller's (OC_vel_x: c.vel[0] * (c.localscl / oc.localscl), c the enemy, oc the caller):
# P1 reads P2's 1 as 1 * 0.5 / 1 = 0.5, P2 reads P1's 3 as 3 * 1 / 0.5 = 6. Row 225's cond runs from the enemy (OC_run
# calls run(c), whose oc is then c), so its factor is 1 and the values stay 1 and 3. No other row reads the enemy's
# scale. Written before the run, from reading bytecode.go 1894-1895, 2029-2031 and 2365-2366.
LOCALCOORD_640 = {226: (0.5, 6)}


def check(path, overrides=None):
    rows = list(ROWS)
    for i, (p1, p2) in (overrides or {}).items():
        expr, _, _, group = rows[i - FIRST]
        rows[i - FIRST] = (expr, p1, p2, group)
    state = {}  # (tick, slot) -> state number
    values = {}  # (tick, slot) -> {name: text}
    with open(path) as f:
        for line in f:
            p = line.split()
            if not p:
                continue
            if p[0] == 'E' and p[2] in ('0', '1'):
                state[(int(p[1]), int(p[2]))] = p[7]
            elif p[0] == 'V':
                values[(int(p[1]), int(p[2]))] = dict(kv.split('=', 1) for kv in p[3:])
    ticks = sorted({t for (t, s) in values if all(state.get((u, w)) == '1000' for u in (t - 1, t) for w in (0, 1))})
    if not ticks:
        print('no tick with both players in state 1000 on it and the tick before')
        return 1
    failed = {}
    for t in ticks:
        for slot in (0, 1):
            got = values[(t, slot)]
            for k, r in enumerate(rows):
                i = FIRST + k
                want = expected_pair(r[1 + slot])
                have = (f32(float(got[f'f{i}'])), int(float(got[str(i)])))
                if have != want and (i, slot) not in failed:
                    failed[(i, slot)] = (t, have, want)
            for name, v in EXTRA:
                if name.startswith('f'):
                    have, want = f32(float(got[name])), f32(v)
                else:
                    have, want = int(got[name]), v
                if have != want and (name, slot) not in failed:
                    failed[(name, slot)] = (t, have, want)
    print(f'{len(ticks)} ticks checked ({ticks[0]} to {ticks[-1]}), {len(ROWS)} rows and {len(EXTRA)} set-up '
          f'variables for P1 and P2')
    for (i, slot), (t, have, want) in sorted(failed.items(), key=lambda x: str(x[0])):
        expr = ROWS[i - FIRST][0] if isinstance(i, int) else i
        print(f'DIFFERS row {i} P{slot + 1} `{expr}` from tick {t}: got {have}, expected {want}')
    if not failed:
        print('every row as expected')
    return 1 if failed else 0


if __name__ == '__main__':
    cmd = sys.argv[1] if len(sys.argv) > 1 else ''
    if cmd == 'write':
        write()
    elif cmd == 'vars':
        print(','.join(var_list()))
    elif cmd == 'table':
        table()
    elif cmd == 'check' and len(sys.argv) == 3:
        sys.exit(check(sys.argv[2]))
    elif cmd == 'check' and len(sys.argv) == 5 and sys.argv[3:] == ['--p2-localcoord', '640']:
        sys.exit(check(sys.argv[2], LOCALCOORD_640))
    else:
        print(__doc__)
        sys.exit(2)
