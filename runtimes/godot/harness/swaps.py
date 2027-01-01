#!/usr/bin/env python3
"""Is each operator wired to the right function, in each form? A swap check, written for vibugen.

Each swap rewires one thing to a sibling, in one form: an operator to its neighbour (>= to >, + to -, and to or), a
range's bound from inclusive to exclusive or back, a variable family to another (var to sysvar), or the two branches
of an ifelse or a cond. The places:
  interpreter: runtimes/godot/vibugen_runtime/vm/exp.gd's dispatch, and vm/controllers.gd's VarSet;
  plain: compiler/backend-godot/lower.go (gdOps, rangeOps, the logical and unary writers, ifelse, cond) and
    triggers.go's mathFn (the math functions); holds.go, which writes a trigger as what it is asked: what may be left
    out, what a decided test implies, each comparison's opposite;
  fallback: compiler/backend-godot/fallback.go (fbOps, fbRanges, ifelse, cond);
  plain+fallback: lower.go's varMaps, godot.go's VarSet and triggers.go's Command, which both forms use; and the
    interpreter's OC_command: the Command trigger negated;
  all three: commands.go's key codes, in the command data every form reads;
  rendering: rendering/blend.gd's passes, their alphas and bounds, which every draw goes through, and
    rendering/palfx.gd's bounds, divisors, operators and branches.
Each swap must fail a check of behaviour, cheapest first (the golden image, which needs a display and a GPU
renderer, last): the blend and palette-effect cases (TestBlendCases, TestPalfxCases), the trace tests (TestOpsTrace in its three forms,
TestNonFiniteProbe, TestBlockProbe, TestCommandProbe, TestAnimProbe and TestAnimSeedStop) with the controller-level check of the early stops
(TestLogicForms), the triggers with two enemies and the random ones (TestNearestProbe, TestSearchAfterMove, TestTriggerShapes), the harness's cases of a character in another's states, step after step and of what is drawn (run.sh <work> own, turns and drawn), of a character's moves (char)
and of the camera, the hits and the KO (cam), then the four-way expression check (TestExprsFourWay,
without its plants), then the golden images under the Compatibility renderer (TestGoldenImage, TestTurnedImage). TestOpsGolden,
which compares text, is not run. A swap that no check fails is wiring nothing checks.
A check that could not run (the kit did not start or run Godot, Godot died, a test skipped, a harness run wrote nothing) is an
error, not a catch: the swap runs once more, and one that errs twice is reported as not judged and fails the run. A
timeout among other runs is not judged there: the swap runs again at the end alone, one job, nothing else running, and
a timeout there is a catch, named with (timeout, alone); a pass or a fail there is taken as it is.
Every swap must apply to the files as they are, with --only or without: one that does not stops the run, since a
swap the table cannot apply checks nothing. The output of each check the unaltered code fails is kept in
<work>/baseline-<slot>-<check>.log, which nothing removes.

    python runtimes/godot/harness/swaps.py <work folder> [--list] [--only <text>] [--jobs <n>] [--first edge|push|random|guard|ko|spark|custom|bind|pause|explod|override|reversal] [--failfast]

--first separates one probe from its group and tries it early. --failfast stops a mutant's Go test group after
its first failure. Baselines always run without fail-fast. Each group writes its elapsed seconds and outcome to
<work>/swaps-timings.jsonl, replaced on each run. Concurrent groups overlap. A group that does not pass keeps, in its
row's "first", the first line of its output that says what failed and a few around it (sweep.excerpt).

--list only checks that every swap applies, and prints the count. --only runs the swaps whose "form: label" holds the
text. --jobs runs n swaps at once, each in a slot folder of its own (<work>/w0, w1, ...): its runtime copy, its copy
of compiler/ and test binary, its temporary folder and its Godot user folder. The table is the same for any n. Needs
Go (cgo off, GOEXPERIMENT=arenas), Python, GODOT_BIN, the Godot 4.8 engine, which the tests run through the owner's
kit, and VG_EXPRS_DRIVER, the expression driver oracle/exprs/build.sh builds. A swap in Go builds the backend's tests
again from a copy of compiler/; the copy's tests run in the repository's own folder. Writes <work>/swaps.md, one row
per swap, prints the ones no check failed, and fails if kit.py leftovers then finds a Godot that names the work
folder.
"""
import concurrent.futures
import os
from pathlib import Path
import shutil
import sys

from sweep import Timings, cases_verdict, excerpt, finish, kept, probe_order, test_args, GODOT_ROOT, HERE, REPO, in_slots, jobs, run, say, slot_env, verdict

EXP = 'runtimes/godot/vibugen_runtime/vm/exp.gd'
CTRL = 'runtimes/godot/vibugen_runtime/vm/controllers.gd'
LOWER = 'compiler/backend-godot/lower.go'
BRACKETS = 'compiler/backend-godot/brackets.go'
FALLBACK = 'compiler/backend-godot/fallback.go'
HOLDS = 'compiler/backend-godot/holds.go'
GODOT_GO = 'compiler/backend-godot/godot.go'
IR_GO = 'compiler/ir/ir.go'
TRIGGERS = 'compiler/backend-godot/triggers.go'
COMMANDS = 'compiler/backend-godot/commands.go'
BLEND = 'runtimes/godot/vibugen_runtime/rendering/blend.gd'
PALFX = 'runtimes/godot/vibugen_runtime/rendering/palfx.gd'
CLOCK = 'runtimes/godot/vibugen_runtime/core/anim_clock.gd'
ENTITY = 'runtimes/godot/vibugen_runtime/core/entity.gd'
FIGHT_ENV = 'runtimes/godot/vibugen_runtime/core/fight_environment.gd'
WORLD = 'runtimes/godot/vibugen_runtime/core/world.gd'
RUNNER = 'runtimes/godot/vibugen_runtime/core/state_runner.gd'
HELPER = 'runtimes/godot/vibugen_runtime/core/helper.gd'
EXPLOD = 'runtimes/godot/vibugen_runtime/core/explod.gd'
HELPER_GO = 'compiler/backend-godot/helper.go'
HIT_RESULT = 'runtimes/godot/vibugen_runtime/core/hit_result.gd'
SHAKE = 'runtimes/godot/vibugen_runtime/core/env_shake.gd'
HIT_DEF = 'runtimes/godot/vibugen_runtime/core/hit_def.gd'
HITDEF_GO = 'compiler/backend-godot/hitdef.go'
CHAR_DATA = 'runtimes/godot/vibugen_runtime/core/char_data.gd'
BLOCK = 'runtimes/godot/vibugen_runtime/vm/block.gd'
GET_HIT_VAR = 'runtimes/godot/vibugen_runtime/core/get_hit_var.gd'

CMP = [('gt', 'ge'), ('ge', 'gt'), ('lt', 'le'), ('le', 'lt'), ('eq', 'ne'), ('ne', 'eq'), ('gt', 'lt'), ('lt', 'gt'),
       ('ge', 'le'), ('le', 'ge')]
ARITH = [('add', 'sub'), ('sub', 'add'), ('mul', 'div'), ('div', 'mul'), ('mod', 'div')]
BITS = [('bit_and', 'bit_or'), ('bit_or', 'bit_and'), ('bit_xor', 'bit_or')]
LOGIC = [('bland', 'blor'), ('blor', 'bland'), ('blxor', 'blor')]
UNARY = [('neg', 'abs_'), ('bit_not', 'neg'), ('blnot', 'bit_not'), ('abs_', 'neg'), ('exp_', 'ln'), ('ln', 'exp_'),
         ('cos_', 'sin_'), ('sin_', 'cos_'), ('tan_', 'atan_'), ('acos_', 'asin_'), ('asin_', 'acos_'),
         ('atan_', 'tan_'), ('floor_', 'ceil_'), ('ceil_', 'floor_')]
# the IR's names for the value.gd functions above, as fallback.go's fbOps maps them
IR_NAME = {'gt': 'Gt', 'ge': 'Ge', 'lt': 'Lt', 'le': 'Le', 'eq': 'Eq', 'ne': 'Ne', 'add': 'Add', 'sub': 'Sub',
           'mul': 'Mul', 'div': 'Div', 'mod': 'Mod', 'bit_and': 'BitAnd', 'bit_or': 'BitOr', 'bit_xor': 'BitXor',
           'bland': 'And', 'blor': 'Or', 'blxor': 'Xor', 'neg': 'Neg', 'bit_not': 'BitNot', 'blnot': 'Not',
           'abs_': 'Abs', 'exp_': 'Exp', 'ln': 'Ln', 'cos_': 'Cos', 'sin_': 'Sin', 'tan_': 'Tan', 'acos_': 'Acos',
           'asin_': 'Asin', 'atan_': 'Atan', 'floor_': 'Floor', 'ceil_': 'Ceil'}
GD_OP = {'Add': '+', 'Sub': '-', 'Mul': '*', 'Div': '/', 'Mod': '%', 'Eq': '==', 'Ne': '!=', 'Lt': '<', 'Le': '<=',
         'Gt': '>', 'Ge': '>=', 'BitAnd': '&', 'BitOr': '|', 'BitXor': '^'}
RANGES = {'II': '[]', 'IE': '[)', 'EI': '(]', 'EE': '()'}


def flips(form):
    """The two range forms one bound away: the lower bound flipped, then the upper."""
    other = {'I': 'E', 'E': 'I'}
    return [other[form[0]] + form[1], form[0] + other[form[1]]]


def bounds(form):
    """rangeOps' pair of GDScript comparisons for a form: inclusive is <=, exclusive <."""
    return '{"%s", "%s"}' % tuple('<=' if b == 'I' else '<' for b in form)


def swaps():
    """Each swap: (form, file, label, [(old, new), ...]), every old found exactly once and replaced together."""
    out = []

    def add(form, path, label, *pairs):
        out.append((form, path, label, list(pairs)))

    # the interpreter: exp.gd's dispatch
    for a, b in CMP + ARITH + BITS + LOGIC:
        add('interpreter', EXP, f'OC {a} calls {b}', (f'Value.{a}(top(), v2)', f'Value.{b}(top(), v2)'))
    add('interpreter', EXP, 'OC pow calls mul', ('Value.pow_(top(), v2, old_pow)', 'Value.mul(top(), v2)'))
    add('interpreter', EXP, 'OC command negated', ('push_b(c.command(pool[be.decode_s32(i)], oc))',
                                                   'push_b(not c.command(pool[be.decode_s32(i)], oc))'))
    for a, b in UNARY:
        add('interpreter', EXP, f'OC {a} calls {b}', (f'Value.{a}(top())', f'Value.{b}(top())'))
    for form in RANGES:
        for to in flips(form):
            add('interpreter', EXP, f'range {form} as {to}',
                (f'v3, Value.OC_RANGE_{form})', f'v3, Value.OC_RANGE_{to})'))
    add('interpreter', EXP, 'ifelse branches swapped',
        ('set_top(v2 if top().to_b() else v3)', 'set_top(v3 if top().to_b() else v2)'))
    add('interpreter', EXP, 'jz8 as jnz8', ('(opc == Op.OC_jz8)', '(opc == Op.OC_jnz8)'))
    add('interpreter', EXP, 'jz as jnz', ('(opc == Op.OC_jz)', '(opc == Op.OC_jnz)'))
    family = {'vars': 'sysvars', 'sysvars': 'vars', 'fvars': 'sysfvars', 'sysfvars': 'fvars'}
    for a, b in family.items():
        add('interpreter', EXP, f'a {a} read from {b}',
            (f'var_get(c, top().to_i(), "{a}")', f'var_get(c, top().to_i(), "{b}")'))
    # the four add stores (OC_st_varadd and its kin) are not ported: IKEMEN GO's compiler never emits them
    st = {'var': 'vars', 'fvar': 'fvars', 'sysvar': 'sysvars', 'sysfvar': 'sysfvars'}
    for op, m in st.items():
        add('interpreter', EXP, f':= {op} stored to {family[m]}',
            (f'Op.OC_st_{op}:\n\t\t\twhich = "{m}"', f'Op.OC_st_{op}:\n\t\t\twhich = "{family[m]}"'))
    vs = '["vars", "fvars", "sysvars", "sysfvars"][var_type]'
    add('interpreter', CTRL, 'VarSet: var and sysvar swapped', (vs, '["sysvars", "fvars", "vars", "sysfvars"][var_type]'))
    add('interpreter', CTRL, 'VarSet: fvar and sysfvar swapped', (vs, '["vars", "sysfvars", "sysvars", "fvars"][var_type]'))

    # the interpreter's triggers of step 7: Time and the velocity constants (exp.gd)
    add('interpreter', EXP, 'Time read as the state number', ('push_i(c.state_time)', 'push_i(c.state_no)'))
    add('interpreter', EXP, "the counts of an undefined id as the count's", ('\t\t\t\tif not top().is_undefined():\n\t\t\t\t\tvar asked', '\t\t\t\tif true:\n\t\t\t\t\tvar asked'))
    add('interpreter', EXP, 'velocity.walk.fwd.x read as walk.back.x',
        ('push_f(_velocity(c, oc, "velocity.walk.fwd.x"))', 'push_f(_velocity(c, oc, "velocity.walk.back.x"))'))

    # the plain form: lower.go
    gd_swaps = [('Add', '-'), ('Sub', '+'), ('Mul', '/'), ('Div', '*'), ('Mod', '/'), ('Eq', '!='), ('Ne', '=='),
                ('Lt', '<='), ('Le', '<'), ('Gt', '>='), ('Ge', '>'), ('Lt', '>'), ('Gt', '<'), ('Le', '>='),
                ('Ge', '<='), ('BitAnd', '|'), ('BitOr', '&'), ('BitXor', '|')]
    for name, to in gd_swaps:
        add('plain', LOWER, f'{name} written as {to}', (f'"{name}": "{GD_OP[name]}"', f'"{name}": "{to}"'))
    for form, key in RANGES.items():
        for to in flips(form):
            add('plain', LOWER, f'range {form} as {to}', (f'"{key}": {bounds(form)}', f'"{key}": {bounds(to)}'))
    add('plain', LOWER, 'and written as or', ('" and " + in(y, pAnd, true)', '" or " + in(y, pAnd, true)'))
    add('plain', LOWER, 'or written as and', ('" or " + in(y, pOr, true)', '" and " + in(y, pOr, true)'))
    add('plain', LOWER, 'xor written as ==', ('" != " + in(y, pCmp, true)', '" == " + in(y, pCmp, true)'))
    add('plain', LOWER, 'int neg written as ~', ('f.intResult("-"+in(x, pUnary, false)', 'f.intResult("~"+in(x, pUnary, false)'))
    add('plain', LOWER, 'float neg dropped', ('code: "-" + in(v, pUnary, false)', 'code: "" + in(v, pUnary, false)'))
    add('plain', LOWER, 'bitnot written as -', ('code: "~" + in(x, pUnary, false)', 'code: "-" + in(x, pUnary, false)'))
    add('plain', LOWER, 'int ! written as != 0', ('"!=", "==", "0", v.owns)', '"!=", "!=", "0", v.owns)'))
    add('plain', LOWER, 'float ! written as != 0.0',
        ('"!=", "==", "0.0", v.owns)', '"!=", "!=", "0.0", v.owns)'))
    add('plain', HOLDS, 'bool ! dropped', ('r.code = "not " + beside(v.code, pAtom, false)', 'r.code = v.code'))
    add('plain', LOWER, 'ifelse branches swapped',
        ('code: choice(a.code, cond.code, b.code)', 'code: choice(b.code, cond.code, a.code)'))
    add('plain', LOWER, 'ifelse of two kinds: branches swapped',
        ('f.split(cond, func() { f.release(b); k(a) }, func() { f.release(a); k(b) })', 'f.split(cond, func() { f.release(a); k(b) }, func() { f.release(b); k(a) })'))
    add('plain', LOWER, 'cond branches swapped',
        ('func() { f.lower(n.Kids[1], cx, k) }, func() { f.lower(n.Kids[2], cx, k) })',
         'func() { f.lower(n.Kids[2], cx, k) }, func() { f.lower(n.Kids[1], cx, k) })'))

    # the plain form's early stops, and_then and or_else (lower.go's shortCircuit)
    add('plain', LOWER, 'and_then read as or_else', ('orElse := n.Kind == "OrElse"', 'orElse := n.Kind != "OrElse"'))
    add('plain', LOWER, 'and_then of two bools written as or',
        ('in(c, pAnd, false) + " and " + in(r, pAnd, true)', 'in(c, pAnd, false) + " or " + in(r, pAnd, true)'))
    add('plain', LOWER, 'or_else of two bools written as and',
        ('in(c, pOr, false) + " or " + in(r, pOr, true)', 'in(c, pOr, false) + " and " + in(r, pOr, true)'))
    add('plain', LOWER, 'and_then of two bools: its right side unparenthesised',
        ('" and " + in(r, pAnd, true)', '" and " + r.code'))
    add('plain', LOWER, 'and_then: the right side on the path where the left decides',
        ('f.split(boolOf(c), goOn, stop)', 'f.split(boolOf(c), stop, goOn)'))
    add('plain', LOWER, 'or_else: the right side on the path where the left decides',
        ('f.split(boolOf(c), stop, goOn)', 'f.split(boolOf(c), goOn, stop)'))
    add('plain', LOWER, 'the deciding bool negated', ('decided = konst(cns.Bool(orElse))', 'decided = konst(cns.Bool(!orElse))'))
    add('plain', LOWER, "and_then: the deciding int as 1", ('decided = konst(cns.Int(0))', 'decided = konst(cns.Int(1))'))
    add('plain', LOWER, "or_else: the deciding operand's truth as false", ('\t\t\tdecided.truth = 1\n', '\t\t\tdecided.truth = -1\n'))
    add('plain', LOWER, "and_then: the deciding operand's truth as true", ('decided.truth = -1', 'decided.truth = 1'))

    # the plain form's triggers of step 7: Time and the velocity constants (triggers.go)
    add('plain', TRIGGERS, 'Time read as the state number', ('return e + ".state_time"', 'return e + ".state_no"'))
    add('plain', TRIGGERS, 'the velocity constants unscaled', ('if (t.scaled || t.constant != "") && cx.ent != cx.oc {', 'if t.scaled && cx.ent != cx.oc {'))
    add('plain', TRIGGERS, "NumHelper of an undefined id as the count's", ('method: "num_helper", undef: true}', 'method: "num_helper", undef: false}'))

    # the plain form's math functions: triggers.go's mathFn
    trig = '"Sin": "sin", "Cos": "cos", "Tan": "tan", "Atan": "atan", "Acos": "acos", "Asin": "asin"'
    for ir, to in (('Sin', 'cos'), ('Cos', 'sin'), ('Tan', 'atan'), ('Atan', 'tan'), ('Acos', 'asin'), ('Asin', 'acos')):
        add('plain', TRIGGERS, f'{ir} written as {to}', (trig, trig.replace(f'"{ir}": "{ir.lower()}"', f'"{ir}": "{to}"')))
    add('plain', TRIGGERS, 'Exp written as log', ('k(f.store(true, "exp("+x.code+")", x))', 'k(f.store(true, "log("+x.code+")", x))'))
    add('plain', TRIGGERS, 'Ln written as exp', ('func() { k(f.store(true, "log("+x.code+")", x)) }, k)',
                                                 'func() { k(f.store(true, "exp("+x.code+")", x)) }, k)'))
    add('plain', TRIGGERS, 'Log with its operands swapped', ('"log("+y.code+") / log("+x.code+")"', '"log("+x.code+") / log("+y.code+")"'))
    add('plain', TRIGGERS, 'Floor written as ceil', ('{"Floor": "floor", "Ceil": "ceil"}', '{"Floor": "ceil", "Ceil": "ceil"}'))
    add('plain', TRIGGERS, 'Ceil written as floor', ('{"Floor": "floor", "Ceil": "ceil"}', '{"Floor": "floor", "Ceil": "floor"}'))
    add('plain', TRIGGERS, 'float Abs dropped', ('code: "absf(" + a.code + ")"', 'code: "(" + a.code + ")"'))

    # both generated forms: the variable families
    for ir, m in (('Var', 'vars'), ('FVar', 'fvars'), ('SysVar', 'sysvars'), ('SysFVar', 'sysfvars')):
        add('plain+fallback', LOWER, f'{ir} mapped to {family[m]}', (f'"{ir}": "{m}"', f'"{ir}": "{family[m]}"'))
    # both generated forms: persistence and VarAdd (godot.go, 1b step 1)
    add('plain+fallback', GODOT_GO, 'persistence: the counter set to one more than the persistence',
        ('value := strconv.Itoa(int(c.Persistent))', 'value := strconv.Itoa(int(c.Persistent) + 1)'))
    add('plain+fallback', GODOT_GO, 'persistent 0: the counter set to 0, not MaxInt32', ('value = "StateRunner.MAX_INT32"', 'value = "0"'))
    add('plain+fallback', GODOT_GO, 'VarAdd of an int: the sum written as a difference',
        ('Support.i32(%s.%s.get(%d, 0) + %s)', 'Support.i32(%s.%s.get(%d, 0) - %s)'))
    add('plain+fallback', GODOT_GO, 'VarAdd of a float: the sum written as a difference',
        ('Support.f32(%s.%s.get(%d, 0.0) + %s)', 'Support.f32(%s.%s.get(%d, 0.0) - %s)'))
    # the animation clock (1b step 2): what each form dispatches on, and the clock all three share
    add('plain', TRIGGERS, 'clock: Anim read as the state number', ('return e + ".anim_no"', 'return e + ".state_no"'))
    add('plain', TRIGGERS, 'clock: AnimTime read as the state time', ('return e + ".anim_time()"', 'return e + ".state_time"'))
    add('plain+fallback', TRIGGERS, 'clock: AnimElemNo answered by AnimElemTime',
        ('method: "anim_elem_no", defined:', 'method: "anim_elem_time", defined:'))
    add('plain+fallback', TRIGGERS, 'clock: AnimElemTime answered by AnimElemNo',
        ('method: "anim_elem_time", defined:', 'method: "anim_elem_no", defined:'))
    add('plain+fallback', TRIGGERS, 'clock: AnimElemNo defined where AnimElemTime is',
        ('defined: "anim_elem_no_defined"', 'defined: "anim_elem_time_defined"'))
    add('plain+fallback', TRIGGERS, 'clock: AnimElemTime defined where AnimElemNo is',
        ('defined: "anim_elem_time_defined"', 'defined: "anim_elem_no_defined"'))
    # (an argument trigger's range only steers the plain form's overflow and ln/log choices: no character reaches them
    # with AnimElemTime, and a swap of its bound fails no check)
    add('plain+fallback', TRIGGERS, 'clock: SelfAnimExist of an undefined number as its answer for 0',
        ('method: "self_anim_exist", undef: true}', 'method: "self_anim_exist", undef: false}'))
    add('plain', LOWER, 'clock: UndefinedGuard: an undefined value compared',
        ('\t\t\tif v.k == kUndef {\n\t\t\t\tk(v)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tf.holes', '\t\t\tf.holes'))
    add('fallback', FALLBACK, 'clock: UndefinedGuard: an undefined value compared',
        ('f.w.line("if not %s.is_undefined():", v)', 'f.w.line("if %s != null:", v)'))
    add('plain+fallback', GODOT_GO, 'clock: ChangeAnim: the element not set', ('f.w.line("e.set_anim_elem(%s)", elem)',
                                                                        'f.w.line("pass # %s", elem)'))
    add('plain+fallback', GODOT_GO, 'clock: ChangeAnim: the element one more', ('"e.set_anim_elem(%s)"', '"e.set_anim_elem(%s + 1)"'))
    add('plain+fallback', GODOT_GO, "clock: ChangeState's anim not given", ('anim, ctrl := got["anim"], got["ctrl"]',
                                                                     'anim, ctrl := "", got["ctrl"]'))
    add('interpreter', EXP, 'clock: OC anim as the state number', ('push_i(c.anim_no)', 'push_i(c.state_no)'))
    add('interpreter', EXP, 'clock: OC animtime as the state time', ('push_i(c.anim_time())', 'push_i(c.state_time)'))
    add('interpreter', EXP, 'clock: OC animelemno answered by animelemtime', ('float(c.anim_elem_no(at))', 'float(c.anim_elem_time(at))'))
    add('interpreter', EXP, 'clock: OC animelemtime answered by animelemno', ('float(c.anim_elem_time(elem))', 'float(c.anim_elem_no(elem))'))
    add('interpreter', EXP, 'clock: OC animelemno defined where animelemtime is', ('if c.anim_elem_no_defined(at)', 'if c.anim_elem_time_defined(at)'))
    add('interpreter', EXP, 'clock: OC selfanimexist of an undefined number answered',
        ('\t\t\t\tif not top().is_undefined():\n\t\t\t\t\tset_top(Value.BV.new(Value.VT_BOOL, float(c.self_anim_exist(',
         '\t\t\t\tif true:\n\t\t\t\t\tset_top(Value.BV.new(Value.VT_BOOL, float(c.self_anim_exist('))
    add('interpreter', EXP, 'clock: OC jsf8 never skips', ('stays the result\n\t\t\t\tif not top().is_undefined():',
                                                  'stays the result\n\t\t\t\tif true:'))
    add('interpreter', CTRL, 'clock: ChangeAnim: the element not set', ('\t\t\t\t\tcrun.set_anim_elem(elem)', '\t\t\t\t\tpass'))
    add('interpreter', CTRL, "clock: ChangeState's anim not given", ('StateRunner.change_state(crun, v, a, ctrl,', 'StateRunner.change_state(crun, v, -1, ctrl,'))
    add('all three', CLOCK, 'clock: the loop at the total: past it, not at it', ('\t\tif cur_time >= total_time:\n\t\t\tcur_elem_time = 0',
                                                                           '\t\tif cur_time > total_time:\n\t\t\tcur_elem_time = 0'))
    add('all three', CLOCK, 'clock: an element left past its time, not at it', ('if cur_elem_time >= _time(cur_elem):', 'if cur_elem_time > _time(cur_elem):'))
    add('all three', CLOCK, 'clock: the time set back by the total, not the loop', ('cur_time = total_time - loop_time', 'cur_time = total_time - total_time'))
    add('all three', CLOCK, 'clock: AnimElemNo back through the loop from the first element, not the loop start',
        ('if i < 0 or (cur_elem >= loop_start and i < loop_start):', 'if i < 0:'))
    add('all three', CLOCK, 'clock: AnimElemTime counts the element itself', ('for i in maxi(0, elem) - 1:', 'for i in maxi(0, elem):'))
    add('all three', CLOCK, 'clock: a last element of -1 ticks not held', ('if total_time != -1 or cur_elem < count - 1:', 'if true:'))
    add('all three', CLOCK, 'clock: elements of 0 ticks not passed over', ('\tif _time(cur_elem) <= 0:\n\t\t_next()', '\tif _time(cur_elem) < 0:\n\t\t_next()'))
    # the bind of a target and the five controllers of a target (step 1d.1, labelled "bind:"): who is asked, what is written, in
    # what order, each bound and each axis
    add('all three', ENTITY, 'bind: any id asked whatever the target', ('if t != null and (tg_id < 0 or t.ghv.hitid == tg_id):', 'if t != null:'))
    add('all three', ENTITY, 'bind: id 0 asks for any target', ('if t != null and (tg_id < 0 or t.ghv.hitid == tg_id):', 'if t != null and (tg_id <= 0 or t.ghv.hitid == tg_id):'))
    add('all three', ENTITY, 'bind: the time 0 unless given', ('\ttg_time = 1\n\ttg_pos = Vector3.ZERO', '\ttg_time = 0\n\ttg_pos = Vector3.ZERO'))
    add('all three', ENTITY, 'bind: kill 0 unless given', ('\ttg_kill = true\n', '\ttg_kill = false\n'))
    add('all three', ENTITY, 'bind: absolute unless given', ('\ttg_absolute = false\n', '\ttg_absolute = true\n'))
    add('all three', ENTITY, 'bind: the offset in the units of the held one', ('\t\tat *= Support.f32(local_scale / t.local_scale)\n', ''))
    add('all three', ENTITY, 'bind: the offset scaled from the first for each target', ('\t\tat *= Support.f32(local_scale / t.local_scale)\n\t\tt.bind_pos = at', '\t\tt.bind_pos = at * Support.f32(local_scale / t.local_scale)'))
    add('all three', ENTITY, 'bind: TargetState with control kept', ('\t\tt.ctrl = false\n\t\tStateRunner.state_change_1(t, tg_value, owner)', '\t\tStateRunner.state_change_1(t, tg_value, owner)'))
    add('all three', ENTITY, 'bind: TargetState to a state below 0', ('\tif tg_value < 0:\n\t\treturn\n\tvar owner', '\tvar owner'))
    add('all three', ENTITY, "bind: TargetState into the state owner's from -2", ('char_data if minus == -2 or minus == -4 else state_owner', 'char_data if minus == -4 else state_owner'))
    add('all three', ENTITY, "bind: TargetState into the state owner's from -4", ('char_data if minus == -2 or minus == -4 else state_owner', 'char_data if minus == -2 else state_owner'))
    add('all three', ENTITY, 'bind: TargetState into its own from any state', ('char_data if minus == -2 or minus == -4 else state_owner', 'char_data'))
    add('all three', ENTITY, 'bind: TargetFacing of 0 turns it', ('\tif tg_value == 0:\n\t\treturn\n\tfor t in _targets_asked():\n\t\tt.set_facing', '\tfor t in _targets_asked():\n\t\tt.set_facing'))
    add('all three', ENTITY, 'bind: TargetFacing the other way', ('t.set_facing(facing if tg_value > 0 else -facing)', 't.set_facing(-facing if tg_value > 0 else facing)'))
    add('all three', ENTITY, 'bind: TargetLifeAdd as absolute', ('-float(tg_value), tg_kill, tg_absolute, 1.0', '-float(tg_value), tg_kill, true, 1.0'))
    add('all three', ENTITY, 'bind: TargetLifeAdd that may kill', ('-float(tg_value), tg_kill, tg_absolute, 1.0', '-float(tg_value), true, tg_absolute, 1.0'))
    add('all three', ENTITY, 'bind: TargetLifeAdd past the life left', ('tg_absolute, 1.0, self, true)', 'tg_absolute, 1.0, self, false)'))
    add('all three', ENTITY, 'bind: TargetLifeAdd through the defence twice', ('self, true)), true, true)', 'self, true)), true, false)'))
    add('all three', ENTITY, 'bind: TargetLifeAdd without its kill kept', ('\t\tt.ghv.kill = tg_kill\n', ''))
    add('all three', ENTITY, 'bind: the holder kept held by the one it binds', ('\tif to.bind_to_id == id:\n\t\tto.reset_bind()\n', ''))
    add('all three', ENTITY, 'bind: a time of 0 kept as a bind', ('\tif time == 0:\n\t\treset_bind()\n\t\treturn\n', ''))
    add('all three', ENTITY, 'bind: a bind that ends goes on being held', ('\tbind_time = 0\n\tbind_to_id = -1\n', '\tbind_time = 0\n'))
    add('all three', ENTITY, 'bind: a bind out of time places it once more', ('\tif bind_time == 0 and bind_to_id > 0:\n\t\treset_bind()\n', ''))
    add('all three', ENTITY, 'bind: the speed of one no longer a target', ('\tif bt.has_target(id):\n\t\tif not is_nan(bind_pos.x):', '\tif true:\n\t\tif not is_nan(bind_pos.x):'))
    add('all three', ENTITY, "bind: the holder's speed whatever the facings", ('vel.x = Support.f32(Support.f32(facing * bt.facing) * bt.vel.x)', 'vel.x = bt.vel.x'))
    add('all three', ENTITY, 'bind: the speed on x its own', ('\t\t\tvel.x = Support.f32(Support.f32(facing * bt.facing) * bt.vel.x)', '\t\t\tpass'))
    add('all three', ENTITY, 'bind: the speed on y its own', ('\t\t\tvel.y = bt.vel.y', '\t\t\tpass'))
    add('all three', ENTITY, 'bind: the speed on z its own', ('\t\t\tvel.z = bt.vel.z', '\t\t\tpass'))
    add('all three', ENTITY, "bind: the offset whatever the holder's facing", ('Support.f32(bt.facing * Support.f32(bind_pos.x + bind_pos_add.x))), true)', 'Support.f32(bind_pos.x + bind_pos_add.x)), true)'))
    add('all three', ENTITY, 'bind: its own x move left out of the place', ('Support.f32(bind_pos.x + bind_pos_add.x))), true)', 'bind_pos.x)), true)'))
    add('all three', ENTITY, 'bind: the drawn place on x its own', ('\t\tinter_pos.x = Support.f32(inter_pos.x + Support.f32(bt.inter_pos.x - bt.pos.x))\n', ''))
    add('all three', ENTITY, 'bind: the old place on x its own', ('\t\told_pos.x = Support.f32(old_pos.x + Support.f32(bt.old_pos.x - bt.pos.x))\n', ''))
    add('all three', ENTITY, "bind: a hit's offset on x left", ('\t\tghv.xoff = 0.0\n', ''))
    add('all three', ENTITY, 'bind: free on x though held', ('\tvar free_x := bind_time == 0 or is_nan(bind_pos.x)\n', '\tvar free_x := true\n'))
    add('all three', ENTITY, 'bind: held on x with no time left', ('\tvar free_x := bind_time == 0 or is_nan(bind_pos.x)\n', '\tvar free_x := is_nan(bind_pos.x)\n'))
    add('all three', ENTITY, 'bind: held on x with no offset there', ('\tvar free_x := bind_time == 0 or is_nan(bind_pos.x)\n', '\tvar free_x := bind_time == 0\n'))
    add('all three', ENTITY, 'bind: its own y move left out of the place', ('Support.f32(bind_pos.y + bind_pos_add.y)), true)', 'bind_pos.y), true)'))
    add('all three', ENTITY, 'bind: the drawn place on y its own', ('\t\tinter_pos.y = Support.f32(inter_pos.y + Support.f32(bt.inter_pos.y - bt.pos.y))\n', ''))
    add('all three', ENTITY, 'bind: the old place on y its own', ('\t\told_pos.y = Support.f32(old_pos.y + Support.f32(bt.old_pos.y - bt.pos.y))\n', ''))
    add('all three', ENTITY, "bind: a hit's offset on y left", ('\t\tghv.yoff = 0.0\n', ''))
    add('all three', ENTITY, 'bind: free on y though held', ('\tvar free_y := bind_time == 0 or is_nan(bind_pos.y)\n', '\tvar free_y := true\n'))
    add('all three', ENTITY, 'bind: held on y with no time left', ('\tvar free_y := bind_time == 0 or is_nan(bind_pos.y)\n', '\tvar free_y := is_nan(bind_pos.y)\n'))
    add('all three', ENTITY, 'bind: held on y with no offset there', ('\tvar free_y := bind_time == 0 or is_nan(bind_pos.y)\n', '\tvar free_y := bind_time == 0\n'))
    add('all three', ENTITY, 'bind: its own z move left out of the place', ('Support.f32(bind_pos.z + bind_pos_add.z)), true)', 'bind_pos.z), true)'))
    add('all three', ENTITY, 'bind: the drawn place on z its own', ('\t\tinter_pos.z = Support.f32(inter_pos.z + Support.f32(bt.inter_pos.z - bt.pos.z))\n', ''))
    add('all three', ENTITY, 'bind: the old place on z its own', ('\t\told_pos.z = Support.f32(old_pos.z + Support.f32(bt.old_pos.z - bt.pos.z))\n', ''))
    add('all three', ENTITY, "bind: a hit's offset on z left", ('\t\tghv.zoff = 0.0\n', ''))
    add('all three', ENTITY, 'bind: free on z though held', ('\tvar free_z := bind_time == 0 or is_nan(bind_pos.z)\n', '\tvar free_z := true\n'))
    add('all three', ENTITY, 'bind: held on z with no time left', ('\tvar free_z := bind_time == 0 or is_nan(bind_pos.z)\n', '\tvar free_z := is_nan(bind_pos.z)\n'))
    add('all three', ENTITY, 'bind: held on z with no offset there', ('\tvar free_z := bind_time == 0 or is_nan(bind_pos.z)\n', '\tvar free_z := bind_time == 0\n'))
    add('all three', ENTITY, 'bind: pushed on x not taken over', ('\t\tpushed = pushed or bt.pushed\n\t\tghv.xoff = 0.0', '\t\tghv.xoff = 0.0'))
    add('all three', ENTITY, 'bind: pushed on z not taken over', ('\t\tpushed = pushed or bt.pushed\n\t\tghv.zoff = 0.0', '\t\tghv.zoff = 0.0'))
    add('all three', ENTITY, 'bind: what it added kept past its own move', ('\tbind_pos_add = Vector3.ZERO\n\n\n', '\n\n'))
    add('all three', ENTITY, 'bind: PosSet x not added', ('\tif _held_on(bind_pos.x):\n\t\tbind_pos_add.x = x\n\n\nfunc pos_set_y', '\n\nfunc pos_set_y'))
    add('all three', ENTITY, 'bind: PosSet y not added', ('\tset_pos_y(y, true)\n\tif _held_on(bind_pos.y):\n\t\tbind_pos_add.y = y\n', '\tset_pos_y(y, true)\n'))
    add('all three', ENTITY, 'bind: PosSet z not added', ('\t\tbind_pos_add.z = z\n', '\t\tpass\n'))
    add('all three', ENTITY, 'bind: PosAdd x not added', ('\tadd_x(x)\n\tif _held_on(bind_pos.x):\n\t\tbind_pos_add.x = x\n', '\tadd_x(x)\n'))
    add('all three', ENTITY, 'bind: PosAdd y not added', ('\tadd_y(y)\n\tif _held_on(bind_pos.y):\n\t\tbind_pos_add.y = y\n', '\tadd_y(y)\n'))
    add('all three', ENTITY, 'bind: PosAdd z into z', ('\tif _held_on(bind_pos.x):\n\t\tbind_pos_add.x = z\n', '\tif _held_on(bind_pos.x):\n\t\tbind_pos_add.z = z\n'))
    add('all three', ENTITY, "bind: PosAdd z by z's bind", ('\tif _held_on(bind_pos.x):\n\t\tbind_pos_add.x = z\n', '\tif _held_on(bind_pos.z):\n\t\tbind_pos_add.x = z\n'))
    add('all three', ENTITY, 'bind: added on an axis that is not held', ('return bind_to_id > 0 and not is_nan(at) and', 'return bind_to_id > 0 and'))
    add('all three', ENTITY, 'bind: added by one nobody holds', ('return bind_to_id > 0 and not is_nan(at) and world.player_by_id(bind_to_id) != null', 'return not is_nan(at)'))
    add('all three', ENTITY, 'bind: P2Dist x from where it stands', ('\tif bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character():\n', '\tif false:\n'))
    add('all three', ENTITY, 'bind: P2Dist x so for an IKEMEN GO character', ('\tif bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character():\n', '\tif bind_to_id > 0 and not is_nan(bind_pos.x):\n'))
    add('all three', ENTITY, "bind: P2Dist x whatever the holder's facing", ('Support.f32(Support.f32(bt.facing * Support.f32(bind_pos.x + bind_pos_add.x)) * local_scale))', 'Support.f32(Support.f32(bind_pos.x + bind_pos_add.x) * local_scale))'))
    add('all three', ENTITY, 'bind: P2Dist y from where it stands', ('\tif bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character(): # as dist_x', '\tif false: # as dist_x'))
    add('all three', ENTITY, "bind: P2Dist y by y's bind", ('\tif bind_to_id > 0 and not is_nan(bind_pos.x) and st_wgi().mugen_character(): # as dist_x', '\tif bind_to_id > 0 and not is_nan(bind_pos.y) and st_wgi().mugen_character(): # as dist_x'))
    add('all three', ENTITY, 'bind: the offset kept in the old units on x', ('\tbind_pos.x *= ratio\n', ''))
    add('all three', ENTITY, 'bind: the offset kept in the old units on y', ('\tbind_pos.y *= ratio\n', ''))
    add('all three', ENTITY, 'bind: let go by a hit holder without 5050', ('\t\t\t\tif get_hit and t.is_target_bound():\n', '\t\t\t\tif false:\n'))
    add('all three', ENTITY, 'bind: let go by any holder into 5050', ('\t\t\t\tif get_hit and t.is_target_bound():\n', '\t\t\t\tif t.is_target_bound():\n'))
    add('all three', ENTITY, 'bind: let go but still held', ('\tt.gethit_bind_clear()\n', ''))
    add('all three', ENTITY, 'bind: still held on a new round', ('\treset_bind()\n\tbind_pos = Vector3.ZERO\n', '\tbind_pos = Vector3.ZERO\n'))
    add('all three', ENTITY, 'bind: the state kept on a new round', ('\tstate_no = 0\n', ''))
    add('all three', ENTITY, "bind: the camera follows its own speed, not the holder's", ('and (bind_time == 0 or is_nan(bind_pos.x))\n', '\n'))
    for label, one, tabs, line in (  # who reads distX, each as if nobody were held (distX itself otherwise: 0 within 0.0001)
            ('pushed from where a held one stands', 'getter', '\t\t', 'var tmp: float = getter.dist_x(c, getter)'),
            ('a guard distance from where a held attacker stands', 'c', '\t\t\t', 'var dist_x := Support.f32(c.dist_x(getter, c) * c.facing)'),
            ('the nearest enemy from where a held one stands', 'c', '\t\t', 'var dist_x := Support.f32(c.dist_x(e, c) * c.facing)')):
        add('all three', WORLD, 'bind: ' + label, ('\n' + tabs + line + '\n',
            f'\n{tabs}var held_by: int = {one}.bind_to_id\n{tabs}{one}.bind_to_id = -1\n{tabs}{line}\n{tabs}{one}.bind_to_id = held_by\n'))
    add('all three', RUNNER, 'bind: the held one not placed', ('\tif not e.pause_bool:\n\t\tplace_held(e)\n', ''))
    add('all three', RUNNER, 'bind: the held one placed in a pause too', ('\tif not e.pause_bool:\n\t\tplace_held(e)\n', '\tplace_held(e)\n'))
    add('all three', RUNNER, "bind: the held one placed before the screen's edge", ('\te.world.environment.bound(e) # xScreenBound, char.go 12170', '\tif not e.pause_bool:\n\t\tplace_held(e)\n\te.world.environment.bound(e) # xScreenBound, char.go 12170'), ('\tif not e.pause_bool:\n\t\tplace_held(e)\n\te.act_tmp', '\te.act_tmp'))
    add('all three', RUNNER, 'bind: any target placed', ('\t\tif t != null and t.bind_to_id == e.id:\n', '\t\tif t != null:\n'))
    add('all three', RUNNER, 'bind: a bind without end counts down', ('\tif e.bind_time > 0:\n\t\ttick_bind(e)', '\tif e.bind_time != 0:\n\t\ttick_bind(e)'))
    add('all three', RUNNER, 'bind: a hit holder still holds', ('\tif bt == null or bt.get_hit:\n', '\tif bt == null:\n'))
    add('all three', RUNNER, 'bind: 5050, still held', ('\t\tchange_state(e, 5050, -1, -1, e.char_data)\n\t\te.gethit_bind_clear()\n', '\t\tchange_state(e, 5050, -1, -1, e.char_data)\n'))
    add('all three', RUNNER, "bind: into the state owner's 5050", ('\t\tchange_state(e, 5050, -1, -1, e.char_data)\n\t\te.gethit', '\t\tchange_state(e, 5050)\n\t\te.gethit'))
    add('all three', RUNNER, "bind: the time counts in the holder's pause", ('\telif bt.act_tmp > -2: # not Char.pause\n', '\telse:\n'))
    add('all three', RUNNER, 'bind: the time goes by two', ('\telif bt.act_tmp > -2: # not Char.pause\n\t\te.bind_time -= 1\n', '\telif bt.act_tmp > -2: # not Char.pause\n\t\te.bind_time -= 2\n'))
    free = '\t\tif e.act_tmp > -2: # not Char.pause\n\t\t\te.bind_time -= 1\n\t\t\tif e.bind_time == 0:\n\t\t\t\te.reset_bind()\n'
    for label, to in (('its time kept', free.replace('-= 1', '-= 0')), ('its time in a pause too', free.replace('e.act_tmp > -2', 'true')),
                      ('its bind kept at 0', free.replace('e.reset_bind()', 'pass')), ('its bind gone a tick early', free.replace('== 0', '<= 1'))):
        add('all three', RUNNER, 'bind: one not target bound, ' + label, (free, to))
    add('all three', HIT_RESULT, "bind: still held after the holder's hit", ('\t\tgetter.reset_bind()\n', '\t\tpass\n'))
    add('all three', HIT_RESULT, 'bind: a hit by anyone ends the bind', ('\tif getter.bind_to_id == c.id: #', '\tif true: #'))
    add('all three', HIT_RESULT, 'bind: a snap with a time holds nobody', ('\t\t\tgetter.set_bind_to(c)\n', ''))
    add('all three', HIT_RESULT, "bind: a snap's time without the one more", ('hd.snaptime + int(hd.snaptime > 0 and c.act_tmp > -2)', 'hd.snaptime'))
    add('all three', HIT_RESULT, 'bind: a snap without end with one more', ('int(hd.snaptime > 0 and c.act_tmp > -2)', 'int(c.act_tmp > -2)'))
    add('all three', HIT_RESULT, "bind: a snap's one more in a pause too", ('int(hd.snaptime > 0 and c.act_tmp > -2)', 'int(hd.snaptime > 0)'))
    add('all three', HIT_RESULT, 'bind: a snap holds on every axis', ('NAN if is_nan(snap[i]) else Support.f32(hd.mindist[i] * scaleratio)', 'Support.f32(hd.mindist[i] * scaleratio)'))
    add('all three', HIT_RESULT, "bind: a snap's offset in the attacker's units", ('NAN if is_nan(snap[i]) else Support.f32(hd.mindist[i] * scaleratio)', 'NAN if is_nan(snap[i]) else hd.mindist[i]'))
    add('all three', WORLD, 'bind: still held once hit by another', ('\tc.gethit_bind_clear()\n', ''))
    add('all three', GET_HIT_VAR, "bind: held by an id's opposite not known", ('\t\tif v[0] == id or v[0] == -id:\n\t\t\treturn true', '\t\tif v[0] == id:\n\t\t\treturn true'))
    add('interpreter', EXP, 'bind: isbound negated', ('push_b(c.is_target_bound())', 'push_b(not c.is_target_bound())'))
    add('plain', TRIGGERS, 'bind: isbound negated', ('return e + ".is_target_bound()"', 'return "not " + e + ".is_target_bound()"'))
    add('plain+fallback', GODOT_GO, 'bind: TargetBind runs TargetState', ('"TargetBind": "target_bind"', '"TargetBind": "target_state"'))
    add('interpreter', CTRL, 'bind: TargetBind runs TargetState', ('\t\t"targetBind":\n\t\t\tcrun.target_bind()', '\t\t"targetBind":\n\t\t\tcrun.target_state()'))
    add('plain+fallback', GODOT_GO, 'bind: TargetState runs TargetFacing', ('"TargetState": "target_state"', '"TargetState": "target_facing"'))
    add('interpreter', CTRL, 'bind: TargetState runs TargetFacing', ('\t\t"targetState":\n\t\t\tcrun.target_state()', '\t\t"targetState":\n\t\t\tcrun.target_facing()'))
    add('plain+fallback', GODOT_GO, 'bind: TargetFacing runs TargetLifeAdd', ('"TargetFacing": "target_facing"', '"TargetFacing": "target_life_add"'))
    add('interpreter', CTRL, 'bind: TargetFacing runs TargetLifeAdd', ('\t\t"targetFacing":\n\t\t\tcrun.target_facing()', '\t\t"targetFacing":\n\t\t\tcrun.target_life_add()'))
    add('plain+fallback', GODOT_GO, 'bind: TargetLifeAdd runs TargetPowerAdd', ('"TargetLifeAdd": "target_life_add"', '"TargetLifeAdd": "target_power_add"'))
    add('interpreter', CTRL, 'bind: TargetLifeAdd runs TargetPowerAdd', ('\t\t"targetLifeAdd":\n\t\t\tcrun.target_life_add()', '\t\t"targetLifeAdd":\n\t\t\tcrun.target_power_add()'))
    add('plain+fallback', GODOT_GO, 'bind: TargetPowerAdd runs TargetBind', ('"TargetPowerAdd": "target_power_add"', '"TargetPowerAdd": "target_bind"'))
    add('interpreter', CTRL, 'bind: TargetPowerAdd runs TargetBind', ('\t\t"targetPowerAdd":\n\t\t\tcrun.target_power_add()', '\t\t"targetPowerAdd":\n\t\t\tcrun.target_bind()'))
    add('plain+fallback', GODOT_GO, 'bind: pos y into x', ('"e.tg_pos.y = %s", "e.tg_pos.z', '"e.tg_pos.x = %s", "e.tg_pos.z'))
    add('plain+fallback', GODOT_GO, 'bind: pos z into y', ('"e.tg_pos.z = %s"', '"e.tg_pos.y = %s"'))
    add('interpreter', CTRL, 'bind: pos all into x', ('Op.targetBind_pos]:\n\t\t\t\tfor i in p[1].size():\n\t\t\t\t\tcrun.tg_pos[i]', 'Op.targetBind_pos]:\n\t\t\t\tfor i in p[1].size():\n\t\t\t\t\tcrun.tg_pos[0]'))
    add('plain+fallback', GODOT_GO, 'bind: kill and absolute as each other', ('f.list(p, fallback, "b", []string{"e.tg_" + p.Name + " = %s"}, done)', 'f.list(p, fallback, "b", []string{"e.tg_" + map[string]string{"kill": "absolute", "absolute": "kill"}[p.Name] + " = %s"}, done)'))
    add('interpreter', CTRL, 'bind: kill into absolute', ('crun.tg_kill = Exp.eval_b(x, c)', 'crun.tg_absolute = Exp.eval_b(x, c)'))
    add('interpreter', CTRL, 'bind: absolute into kill', ('crun.tg_absolute = Exp.eval_b(x, c)', 'crun.tg_kill = Exp.eval_b(x, c)'))
    add('interpreter', CTRL, 'bind: time into value', ('crun.tg_time = Exp.eval_i(x, c)', 'crun.tg_value = Exp.eval_i(x, c)'))
    add('plain+fallback', GODOT_GO, "bind: the parameters' start left out", ('\t\tf.w.line("e.tg_begin()")\n\t\tf.params(c, fallback, func(p *ir.Param, done func()) {\n\t\t\tswitch', '\t\tf.params(c, fallback, func(p *ir.Param, done func()) {\n\t\t\tswitch'))
    add('interpreter', CTRL, "bind: the parameters' start left out", ('\tcrun.tg_begin()\n\tfor p in params:\n\t\tvar x', '\tfor p in params:\n\t\tvar x'))
    # step 1d.2a (labelled "pause:"): Pause, SuperPause and HitAdd, what a pause holds and what goes on in it
    add('all three', ENTITY, 'pause: 30 ticks unless given', ('func pause_begin() -> void:\n\tsp_time = 0\n\tsp_move_time = 0\n\tworld.pause_bg = true\n\tworld.pause_end_cmd_buf_time = 0\n', 'func pause_begin() -> void:\n\tsp_time = 30\n\tsp_move_time = 0\n\tworld.pause_bg = true\n\tworld.pause_end_cmd_buf_time = 0\n'))
    add('all three', ENTITY, 'pause: the move time kept unless given', ('func pause_begin() -> void:\n\tsp_time = 0\n\tsp_move_time = 0\n\tworld.pause_bg = true\n\tworld.pause_end_cmd_buf_time = 0\n', 'func pause_begin() -> void:\n\tsp_time = 0\n\tworld.pause_bg = true\n\tworld.pause_end_cmd_buf_time = 0\n'))
    add('all three', ENTITY, 'pause: endcmdbuftime kept unless given', ('func pause_begin() -> void:\n\tsp_time = 0\n\tsp_move_time = 0\n\tworld.pause_bg = true\n\tworld.pause_end_cmd_buf_time = 0\n', 'func pause_begin() -> void:\n\tsp_time = 0\n\tsp_move_time = 0\n\tworld.pause_bg = true\n'))
    add('all three', ENTITY, "pause: the super's time 0 unless given", ('\tsp_time = 30\n', '\tsp_time = 0\n'))
    add('all three', ENTITY, "pause: the super's move time kept unless given", ('\tsp_time = 30\n\tsp_move_time = 0\n', '\tsp_time = 30\n'))
    add('all three', ENTITY, 'pause: the super can be hit unless told', ('\tsp_unhittable = true\n', '\tsp_unhittable = false\n'))
    add('all three', ENTITY, "pause: the super's defence 1 unless given", ('sp_p2_def_mul = Support.f32(char_data.table["super.targetdefencemul"])', 'sp_p2_def_mul = 1.0'))
    add('all three', ENTITY, 'pause: no spark for the super unless given', ('\tsp_anim = 100\n', '\tsp_anim = -1\n'))
    add('all three', ENTITY, "pause: the super's spark its own unless given", ('\tsp_ffx = "f"\n', '\tsp_ffx = "s"\n'))
    add('all three', ENTITY, "pause: the super's spark where the last was unless given", ('\tsp_pos = Vector3.ZERO\n', '\tpass\n'))
    add('all three', ENTITY, "pause: the super's endcmdbuftime kept unless given", ('\tworld.super_end_cmd_buf_time = 0\n\n', '\n'))
    add('all three', ENTITY, 'pause: p2defmul 0 taken', ('\tif x > 0:\n\t\tsp_p2_def_mul = x', '\tif x >= 0:\n\t\tsp_p2_def_mul = x'))
    add('all three', ENTITY, 'pause: no spark for action 0', ('\tif sp_anim >= 0:', '\tif sp_anim > 0:'))
    add('all three', ENTITY, "pause: the super's spark as far back as a hit's", ('[sp_pos.x, sp_pos.y], 0)', '[sp_pos.x, sp_pos.y], Support.I32_MIN)'))
    add('all three', ENTITY, "pause: time: one as long as the other player's taken", ('if ~t < world.pause_time_buffer or', 'if ~t <= world.pause_time_buffer or'))
    add('all three', ENTITY, "pause: time: a player's own shorter one not taken", ('pause_time_buffer or world.pause_player_no == player_no or', 'pause_time_buffer or'))
    add('all three', ENTITY, "pause: time: a shorter one from another's state not taken", ('world.pause_player_no == player_no or player_no != state_owner_player_no():', 'world.pause_player_no == player_no:'))
    add('all three', ENTITY, 'pause: time: whoever asked last not kept', ('\t\tworld.pause_player_no = player_no\n', ''))
    add('all three', ENTITY, 'pause: endcmdbuftime below 0 kept', ('if world.pause_end_cmd_buf_time < 0 or world.pause_end_cmd_buf_time > t:', 'if world.pause_end_cmd_buf_time > t:'))
    add('all three', ENTITY, 'pause: endcmdbuftime of the whole pause dropped', ('world.pause_end_cmd_buf_time > t:', 'world.pause_end_cmd_buf_time >= t:'))
    add('all three', ENTITY, 'pause: move time below 0 kept', ('\tpause_move_time = maxi(0, move)', '\tpause_move_time = move'))
    add('all three', ENTITY, 'pause: move time of the whole pause dropped', ('\tif pause_move_time > t:', '\tif pause_move_time >= t:'))
    add('all three', ENTITY, 'pause: move time longer than the pause kept', ('\t\tpause_move_time = 0\n\telif', '\t\tpass\n\telif'))
    add('all three', ENTITY, 'pause: move time in a pause not one less', ('\telif world.pause_time > 0 and pause_move_time > 0:\n\t\tpause_move_time -= 1\n', ''))
    add('all three', ENTITY, "pause: the super's time: one as long as the other player's taken", ('if ~t < world.super_time_buffer or', 'if ~t <= world.super_time_buffer or'))
    add('all three', ENTITY, "pause: the super's time: a player's own shorter one not taken", ('super_time_buffer or world.super_player_no == player_no or', 'super_time_buffer or'))
    add('all three', ENTITY, "pause: the super's time: a shorter one from another's state not taken", ('world.super_player_no == player_no or player_no != state_owner_player_no():', 'world.super_player_no == player_no:'))
    add('all three', ENTITY, "pause: the super's time: whoever asked last not kept", ('\t\tworld.super_player_no = player_no\n', ''))
    add('all three', ENTITY, "pause: the super's endcmdbuftime below 0 kept", ('if world.super_end_cmd_buf_time < 0 or world.super_end_cmd_buf_time > t:', 'if world.super_end_cmd_buf_time > t:'))
    add('all three', ENTITY, "pause: the super's endcmdbuftime of the whole pause dropped", ('world.super_end_cmd_buf_time > t:', 'world.super_end_cmd_buf_time >= t:'))
    add('all three', ENTITY, "pause: the super's move time below 0 kept", ('\tsuper_move_time = maxi(0, move)', '\tsuper_move_time = move'))
    add('all three', ENTITY, "pause: the super's move time of the whole pause dropped", ('\tif super_move_time > t:', '\tif super_move_time >= t:'))
    add('all three', ENTITY, "pause: the super's move time longer than the pause kept", ('\t\tsuper_move_time = 0\n\telif', '\t\tpass\n\telif'))
    add('all three', ENTITY, "pause: the super's move time in a pause not one less", ('\telif world.super_time > 0 and super_move_time > 0:\n\t\tsuper_move_time -= 1\n', ''))
    add('all three', ENTITY, "pause: the super's unhittable ticks one fewer", ('var with_this := Support.i32(t + int(t > 0))', 'var with_this := t'))
    add('all three', ENTITY, "pause: the super's unhittable ticks one more at time 0", ('var with_this := Support.i32(t + int(t > 0))', 'var with_this := Support.i32(t + 1)'))
    add('all three', ENTITY, "pause: the super's ticks not wrapped", ('var with_this := Support.i32(t + int(t > 0))', 'var with_this := t + int(t > 0)'))
    add('all three', ENTITY, 'pause: unhittable whatever it says', ('\tif unhittable:\n\t\tunhittable_time = with_this', '\tif true:\n\t\tunhittable_time = with_this'))
    add('all three', ENTITY, 'pause: the ticks drawn bright left out', ('\tignore_darken_time = with_this\n', ''))
    add('all three', ENTITY, 'pause: p2defmul for its own side', ('\t\t\tif e.team_side != team_side:\n\t\t\t\te.super_defense_mul_buffer', '\t\t\tif e.team_side == team_side:\n\t\t\t\te.super_defense_mul_buffer'))
    add('all three', ENTITY, 'pause: p2defmul in place of the one before', ('e.super_defense_mul_buffer = Support.f32(e.super_defense_mul_buffer * p2_def_mul)', 'e.super_defense_mul_buffer = p2_def_mul'))
    add('all three', ENTITY, 'pause: PauseTime of one that moves in the super', ('if world.super_time > 0 and prev_super_move_time == 0:', 'if world.super_time > 0:'))
    add('all three', ENTITY, 'pause: PauseTime of one that moves in the pause', ('if world.pause_time > 0 and prev_pause_move_time == 0 and', 'if world.pause_time > 0 and'))
    add('all three', ENTITY, "pause: PauseTime the pause's, not the longer", ('and prev_pause_move_time == 0 and p < world.pause_time:', 'and prev_pause_move_time == 0:'))
    add('all three', ENTITY, 'pause: HitAdd of 0 as of 1', ('func hit_add(h: int) -> void:\n\tif h == 0:\n\t\treturn\n', 'func hit_add(h: int) -> void:\n\tif h == 0:\n\t\th = 1\n'))
    add('all three', ENTITY, 'pause: HitAdd: HitCount left', ('\thit_count = Support.i32(hit_count + h)\n', ''))
    add('all three', ENTITY, 'pause: HitAdd: UniqHitCount left', ('\tunique_hit_count = Support.i32(unique_hit_count + h)\n', ''))
    add('all three', ENTITY, 'pause: HitAdd: every target', ('\t\t\t\tt.received_hits = Support.i32(t.received_hits + h)\n\t\t\t\tbreak\n', '\t\t\t\tt.received_hits = Support.i32(t.received_hits + h)\n'))
    add('all three', ENTITY, 'pause: HitAdd: its own side with no target', ('team_side - 1 != (e.player_no & 1)', 'team_side - 1 == (e.player_no & 1)'))
    add('all three', ENTITY, 'pause: HitAdd: one never hit, with no target', ('(e.received_hits != 0 or e.move_type == "H")', 'true'))
    add('all three', ENTITY, 'pause: HitAdd: not one in move type H, with no target', ('(e.received_hits != 0 or e.move_type == "H")', 'e.received_hits != 0'))
    add('all three', ENTITY, 'pause: HitAdd: of no side, with no target', ('\telif team_side != 0:', '\telse:'))
    add('all three', ENTITY, 'pause: HitAdd: not wrapped', ('\thit_count = Support.i32(hit_count + h)', '\thit_count = hit_count + h'))
    add('all three', ENTITY, 'pause: the corner push goes on in a super pause', ('if mhv_cornerpush_veloff == 0.0 or world.super_time != 0:', 'if mhv_cornerpush_veloff == 0.0:'))
    add('all three', ENTITY, 'pause: the corner push stops in a pause too', ('if mhv_cornerpush_veloff == 0.0 or world.super_time != 0:', 'if mhv_cornerpush_veloff == 0.0 or world.super_time != 0 or world.pause_time != 0:'))
    add('all three', ENTITY, 'pause: CameraPos x unscaled', ('return Support.f32(world.camera.pos[0] / local_scale)', 'return Support.f32(world.camera.pos[0])'))
    add('all three', WORLD, 'pause: the pause counts down in a super pause', ('\t\tsuper_time -= 1\n\telif pause_time > 0:', '\t\tsuper_time -= 1\n\tif pause_time > 0:'))
    add('all three', WORLD, 'pause: the super asked for begins on every tick', ('\t\tsuper_time_buffer = ~super_time_buffer\n\t\tsuper_time = super_time_buffer\n', '\t\tsuper_time = ~super_time_buffer\n'))
    add('all three', WORLD, 'pause: the pause asked for begins on every tick', ('\t\tpause_time_buffer = ~pause_time_buffer\n\t\tpause_time = pause_time_buffer\n', '\t\tpause_time = ~pause_time_buffer\n'))
    add('all three', WORLD, 'pause: the flags that last cleared in a pause', ('\tif super_time <= 0 and pause_time <= 0:\n\t\tassert_timer_freeze = false', '\tif super_time <= 0 or pause_time <= 0:\n\t\tassert_timer_freeze = false'))
    add('all three', WORLD, "pause: the KO's speed flag cleared in a pause", ('\t\tassert_no_ko_slow = false\n\tassert_intro', '\tassert_no_ko_slow = false\n\tassert_intro'))
    add('all three', WORLD, 'pause: the timer runs in a super pause', ('not assert_timer_freeze and super_time <= 0 and pause_time <= 0:', 'not assert_timer_freeze and pause_time <= 0:'))
    add('all three', WORLD, 'pause: the timer runs in a pause', ('not assert_timer_freeze and super_time <= 0 and pause_time <= 0:', 'not assert_timer_freeze and super_time <= 0:'))
    add('all three', WORLD, 'pause: a held player turns: super', ('e.super_move_time != 0 if super_time > 0 else pause_time <= 0 or e.pause_move_time != 0', 'true if super_time > 0 else pause_time <= 0 or e.pause_move_time != 0'))
    add('all three', WORLD, 'pause: a held player turns: pause', ('e.super_move_time != 0 if super_time > 0 else pause_time <= 0 or e.pause_move_time != 0', 'e.super_move_time != 0 if super_time > 0 else true'))
    add('all three', WORLD, 'pause: one that moves in the pause does not turn', ('e.super_move_time != 0 if super_time > 0 else pause_time <= 0 or e.pause_move_time != 0', 'e.super_move_time != 0 if super_time > 0 else pause_time <= 0'))
    add('all three', WORLD, "pause: the super's last ticks not buffered", ('pausebuf = not act and super_time <= super_end_cmd_buf_time', 'pausebuf = false'))
    add('all three', WORLD, "pause: the super's last ticks buffered one late", ('super_time <= super_end_cmd_buf_time', 'super_time < super_end_cmd_buf_time'))
    add('all three', WORLD, "pause: the pause's last ticks not buffered", ('pausebuf = not act and pause_time <= pause_end_cmd_buf_time', 'pausebuf = false'))
    add('all three', WORLD, "pause: the pause's last ticks buffered one late", ('pause_time <= pause_end_cmd_buf_time', 'pause_time < pause_end_cmd_buf_time'))
    add('all three', WORLD, 'pause: one that moves in the pause buffered too', ('pausebuf = not act and pause_time', 'pausebuf = pause_time'))
    add('all three', WORLD, 'pause: one that moves in the super buffered too', ('pausebuf = not act and super_time', 'pausebuf = super_time'))
    add('all three', WORLD, "pause: a command found in a pause's end not a tick longer", ('int(hpbuf or pausebuf) + int(winbuf)', 'int(hpbuf) + int(winbuf)'))
    add('all three', WORLD, 'pause: move times of one hit kept', ('\t\t\te.super_move_time = 0\n\t\t\te.pause_move_time = 0\n', '\t\t\tpass\n'))
    add('all three', WORLD, 'pause: move times of one hit lost in a pause too', ('\tif e.move_type == "H":\n\t\tif super_time <= 0 and pause_time <= 0:', '\tif e.move_type == "H":\n\t\tif true:'))
    add('all three', WORLD, 'pause: p2defmul taken by one not hit', ('\tif e.super_defense_mul_buffer != 1.0:\n\t\tif e.move_type == "H":', '\tif e.super_defense_mul_buffer != 1.0:\n\t\tif true:'))
    add('all three', WORLD, 'pause: p2defmul waits for one not hit yet', ('\t\t\te.super_defense_mul = Support.f32(e.super_defense_mul * e.super_defense_mul_buffer)\n\t\te.super_defense_mul_buffer = 1.0\n', '\t\t\te.super_defense_mul = Support.f32(e.super_defense_mul * e.super_defense_mul_buffer)\n\t\t\te.super_defense_mul_buffer = 1.0\n'))
    add('all three', WORLD, 'pause: the defence before the fall and p2defmul change it', ('\tvar custom: float = e.custom_defense if not e.defense_mul_delay or e.move_type == "H" else 1.0\n\tvar d: float = Support.f32(Support.f32(Support.f32(Support.f32(float(e.char_data.constants["data.defence"])) *\n\t\t\tcustom) * e.super_defense_mul) * e.fall_defense_mul)\n\te.final_defense = Support.f32(d / 100.0)\n', ''), ('func update_tick(e: Entity) -> void:\n', 'func update_tick(e: Entity) -> void:\n\tvar custom: float = e.custom_defense if not e.defense_mul_delay or e.move_type == "H" else 1.0\n\tvar d: float = Support.f32(Support.f32(Support.f32(Support.f32(float(e.char_data.constants["data.defence"])) *\n\t\t\tcustom) * e.super_defense_mul) * e.fall_defense_mul)\n\te.final_defense = Support.f32(d / 100.0)\n'))
    add('all three', RUNNER, 'pause: one with a super move time held', ('e.pause_bool = e.super_move_time == 0', 'e.pause_bool = true'))
    add('all three', RUNNER, "pause: a pause's move time good in a super pause", ('e.pause_bool = e.super_move_time == 0', 'e.pause_bool = e.super_move_time == 0 and e.pause_move_time == 0'))
    add('all three', RUNNER, 'pause: one with a pause move time held', ('e.world.pause_time > 0 and e.pause_move_time == 0\n', 'e.world.pause_time > 0\n'))
    add('all three', RUNNER, 'pause: the last super move time not kept', ('\te.prev_super_move_time = e.super_move_time\n', ''))
    add('all three', RUNNER, 'pause: the last pause move time not kept', ('\te.prev_pause_move_time = e.pause_move_time\n', ''))
    add('all three', RUNNER, 'pause: one held is not told from one in a hit pause', ('e.act_tmp = -2 if e.pause_bool else 0', 'e.act_tmp = -1 if e.pause_bool else 0'))
    add('all three', RUNNER, 'pause: one held gets its turn', ('\tif not e.pause_bool:\n\t\t_prepare_turn(e)', '\tif true:\n\t\t_prepare_turn(e)'))
    add('all three', RUNNER, 'pause: the ticks drawn bright stay', ('\t\te.ignore_darken_time -= 1\n', '\t\tpass\n'))
    add('all three', RUNNER, 'pause: the unhittable ticks wait in a pause', ('\tif e.unhittable_time > 0:', '\tif not e.pause_bool and e.unhittable_time > 0:'))
    add('all three', RUNNER, 'pause: targets let go only out of a pause', ('\t\te.unhittable_time -= 1\n\te.drop_targets()', '\t\te.unhittable_time -= 1\n\tif not e.pause_bool:\n\t\te.drop_targets()'))
    add('all three', RUNNER, 'pause: the super move time stays', ('\t\t\t\te.super_move_time -= 1', '\t\t\t\tpass'))
    add('all three', RUNNER, 'pause: the pause move time counts down in a super pause', ('\t\telif e.world.pause_time > 0 and e.pause_move_time > 0:', '\t\tif e.world.pause_time > 0 and e.pause_move_time > 0:'))
    add('all three', RUNNER, 'pause: the pause move time counts down out of a pause', ('\t\telif e.world.pause_time > 0 and e.pause_move_time > 0:', '\t\telif e.pause_move_time > 0:'))
    add('all three', HIT_RESULT, 'pause: one hit in a super pause stays held', ('getter.super_move_time = maxi(getter.super_move_time, ghv.hitshaketime)', 'pass'))
    add('all three', HIT_RESULT, 'pause: one hit in a pause stays held', ('getter.pause_move_time = maxi(getter.pause_move_time, ghv.hitshaketime)', 'pass'))
    add('all three', HIT_RESULT, 'pause: one hit in a super pause moves for its shake alone', ('maxi(getter.super_move_time, ghv.hitshaketime)', 'ghv.hitshaketime'))
    add('all three', HIT_RESULT, "pause: a hit's spark over a super's", ('spark_at,\n\t\t\t\tSupport.I32_MIN, p1)', 'spark_at,\n\t\t\t\t1, p1)'))
    add('plain+fallback', GODOT_GO, "pause: Pause's time into its move time", ('\t\t\tcase "time":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\t\tcase "movetime":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\t\tcase "pausebg":\n\t\t\t\tf.list(p, fallback, "b", []string{"e.world.pause_bg', '\t\t\tcase "time":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\t\tcase "movetime":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\t\tcase "pausebg":\n\t\t\t\tf.list(p, fallback, "b", []string{"e.world.pause_bg'))
    add('plain+fallback', GODOT_GO, "pause: Pause's move time into its time", ('\t\t\tcase "time":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\t\tcase "movetime":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\t\tcase "pausebg":\n\t\t\t\tf.list(p, fallback, "b", []string{"e.world.pause_bg', '\t\t\tcase "time":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\t\tcase "movetime":\n\t\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\t\tcase "pausebg":\n\t\t\t\tf.list(p, fallback, "b", []string{"e.world.pause_bg'))
    add('plain+fallback', GODOT_GO, "pause: Pause's endcmdbuftime as the super's", ('"e.world.pause_end_cmd_buf_time = %s"', '"e.world.super_end_cmd_buf_time = %s"'))
    add('plain+fallback', GODOT_GO, 'pause: Pause as SuperPause', ('"e.set_pause_time(e.sp_time, e.sp_move_time)"', '"e.set_super_pause_time(e.sp_time, e.sp_move_time, false, 1.0)"'))
    add('plain+fallback', GODOT_GO, "pause: Pause's start left out", ('\t\tf.w.line("e.pause_begin()")\n', ''))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's time into its move time", ('\t\tcase "time":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\tcase "movetime":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\tcase "pausebg":\n\t\t\tf.list(p, fallback, "b", []string{"e.world.super_pause_bg', '\t\tcase "time":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\tcase "movetime":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\tcase "pausebg":\n\t\t\tf.list(p, fallback, "b", []string{"e.world.super_pause_bg'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's move time into its time", ('\t\tcase "time":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\tcase "movetime":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_move_time = %s"}, done)\n\t\tcase "pausebg":\n\t\t\tf.list(p, fallback, "b", []string{"e.world.super_pause_bg', '\t\tcase "time":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\tcase "movetime":\n\t\t\tf.list(p, fallback, "i", []string{"e.sp_time = %s"}, done)\n\t\tcase "pausebg":\n\t\t\tf.list(p, fallback, "b", []string{"e.world.super_pause_bg'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's endcmdbuftime as Pause's", ('"e.world.super_end_cmd_buf_time = %s"', '"e.world.pause_end_cmd_buf_time = %s"'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's spark always a common one", ('f.w.line("e.sp_ffx = %s", textLit(prefixOf(p)))', 'f.w.line("e.sp_ffx = %s", textLit(ir.Text("f")))'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's spark its own whatever its prefix", ('f.w.line("e.sp_ffx = %s", textLit(prefixOf(p)))', 'f.w.line("e.sp_ffx = %s", textLit(ir.Text("s")))'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's pos x and y swapped", ('"e.sp_pos.x = %s", "e.sp_pos.y = %s"', '"e.sp_pos.y = %s", "e.sp_pos.x = %s"'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's p2defmul taken whatever it is", ('"e.sp_set_p2_def_mul(%s)"', '"e.sp_p2_def_mul = %s"'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's poweradd left out", ('f.list(p, fallback, "i", []string{"e.power_add(%s)"}, done)', 'f.list(p, fallback, "i", []string{"e.sp_anim = maxi(e.sp_anim, 0 * %s)"}, done)'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's unhittable the other way", ('"e.sp_unhittable = %s"', '"e.sp_unhittable = not %s"'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's sound: its group as its number", ('"ii", []string{"e.snd_group = %s", "e.snd_number = %s"}, func() {\n\t\t\t\tf.w.line("e.play_sound()")\n\t\t\t\tdone()', '"ii", []string{"e.snd_number = %s", "e.snd_group = %s"}, func() {\n\t\t\t\tf.w.line("e.play_sound()")\n\t\t\t\tdone()'))
    add('plain+fallback', GODOT_GO, "pause: SuperPause's start left out", ('\tf.w.line("e.sp_begin()")\n', ''))
    add('plain+fallback', GODOT_GO, 'pause: HitAdd of one more', ('"e.hit_add(%s)"', '"e.hit_add(1 + %s)"'))
    add('plain+fallback', TRIGGERS, 'pause: CameraPos x as ScreenPos x', ('oc + ".camera_pos_x()"', 'oc + ".screen_pos_x()"'))
    add('interpreter', EXP, 'pause: CameraPos x as ScreenPos x, in the interpreter', ('push_f(oc.camera_pos_x())', 'push_f(oc.screen_pos_x())'))
    add('interpreter', CTRL, 'pause: Pause runs SuperPause, in the interpreter', ('\t\t"pause":\n\t\t\t_pause(ctrl["params"], c)', '\t\t"pause":\n\t\t\t_super_pause(ctrl["params"], c)'))
    add('interpreter', CTRL, 'pause: SuperPause runs Pause, in the interpreter', ('\t\t"superPause":\n\t\t\t_super_pause(ctrl["params"], c)', '\t\t"superPause":\n\t\t\t_pause(ctrl["params"], c)'))
    add('interpreter', CTRL, 'pause: HitAdd of one more, in the interpreter', ('crun.hit_add(Exp.eval_i(p[1][0], c))', 'crun.hit_add(1 + Exp.eval_i(p[1][0], c))'))
    add('interpreter', CTRL, "pause: pause's time into its move time, in the interpreter", ('Op.pause_time:\n\t\t\t\tcrun.sp_time =', 'Op.pause_time:\n\t\t\t\tcrun.sp_move_time ='))
    add('interpreter', CTRL, "pause: pause's move time into its time, in the interpreter", ('Op.pause_movetime:\n\t\t\t\tcrun.sp_move_time =', 'Op.pause_movetime:\n\t\t\t\tcrun.sp_time ='))
    add('interpreter', CTRL, "pause: superPause's time into its move time, in the interpreter", ('Op.superPause_time:\n\t\t\t\tcrun.sp_time =', 'Op.superPause_time:\n\t\t\t\tcrun.sp_move_time ='))
    add('interpreter', CTRL, "pause: superPause's move time into its time, in the interpreter", ('Op.superPause_movetime:\n\t\t\t\tcrun.sp_move_time =', 'Op.superPause_movetime:\n\t\t\t\tcrun.sp_time ='))
    add('interpreter', CTRL, "pause: Pause's endcmdbuftime as the super's, in the interpreter", ('crun.world.pause_end_cmd_buf_time = Exp', 'crun.world.super_end_cmd_buf_time = Exp'))
    add('interpreter', CTRL, "pause: SuperPause's endcmdbuftime as Pause's, in the interpreter", ('crun.world.super_end_cmd_buf_time = Exp', 'crun.world.pause_end_cmd_buf_time = Exp'))
    add('interpreter', CTRL, 'pause: Pause as SuperPause, in the interpreter', ('crun.set_pause_time(crun.sp_time, crun.sp_move_time)', 'crun.set_super_pause_time(crun.sp_time, crun.sp_move_time, false, 1.0)'))
    add('interpreter', CTRL, "pause: Pause's start left out, in the interpreter", ('\tcrun.pause_begin()\n', ''))
    add('interpreter', CTRL, "pause: SuperPause's start left out, in the interpreter", ('\tcrun.sp_begin()\n', ''))
    add('interpreter', CTRL, "pause: SuperPause's spark always a common one, in the interpreter", ('crun.sp_ffx = x.get_string_from_utf8()', 'crun.sp_ffx = "f"'))
    add('interpreter', CTRL, "pause: SuperPause's spark by its prefix's number, in the interpreter", ('crun.sp_anim = Exp.eval_i(p[1][1], c)', 'crun.sp_anim = x.size()'))
    add('interpreter', CTRL, "pause: SuperPause's pos all into x, in the interpreter", ('crun.sp_pos[i] = Exp.eval_f(p[1][i], c)', 'crun.sp_pos[0] = Exp.eval_f(p[1][i], c)'))
    add('interpreter', CTRL, "pause: SuperPause's p2defmul taken whatever it is, in the interpreter", ('crun.sp_set_p2_def_mul(Exp.eval_f(x, c))', 'crun.sp_p2_def_mul = Exp.eval_f(x, c)'))
    add('interpreter', CTRL, "pause: SuperPause's poweradd left out, in the interpreter", ('\t\t\tOp.superPause_poweradd:\n\t\t\t\tcrun.power_add(Exp.eval_i(x, c))', '\t\t\tOp.superPause_poweradd:\n\t\t\t\tpass'))
    add('interpreter', CTRL, "pause: SuperPause's unhittable the other way, in the interpreter", ('crun.sp_unhittable = Exp.eval_b(x, c)', 'crun.sp_unhittable = not Exp.eval_b(x, c)'))
    add('interpreter', CTRL, "pause: SuperPause's sound: its group as its number, in the interpreter", ('\t\t\t\tcrun.snd_group = Exp.eval_i(p[1][1], c)\n\t\t\t\tif p[1].size() > 2:\n\t\t\t\t\tcrun.snd_number = Exp.eval_i(p[1][2], c)\n\t\t\t\tcrun.play_sound()\n\t\t\t_:\n\t\t\t\tUnported.reached("SuperPause', '\t\t\t\tcrun.snd_number = Exp.eval_i(p[1][1], c)\n\t\t\t\tif p[1].size() > 2:\n\t\t\t\t\tcrun.snd_group = Exp.eval_i(p[1][2], c)\n\t\t\t\tcrun.play_sound()\n\t\t\t_:\n\t\t\t\tUnported.reached("SuperPause'))
    add('all three', WORLD, "pause: a hit's offsets do not wait for the turn of one that is held", ('\tif e.act_tmp > 0 and e.move_type == "H":\n\t\tif e.ghv.xoff', '\tif e.move_type == "H":\n\t\tif e.ghv.xoff'))
    # what a held one keeps of its last turn, and the states that run while it is held (probe 67, run v)
    for flag in ('width_set', 'width_edge_set'):
        add('all three', RUNNER, f'pause: a held one\'s {flag} cleared', ('\tif not e.pause_bool:\n\t\t_prepare_turn(e)\n', f'\tif not e.pause_bool:\n\t\t_prepare_turn(e)\n\telif not e.hit_pause():\n\t\te.{flag} = false\n'))
    add('all three', RUNNER, 'pause: no state -4 for one that is held', ('\t_run_negative(e, -4)\n', '\tif not e.pause_bool:\n\t\t_run_negative(e, -4)\n'))
    add('all three', RUNNER, 'pause: no state +1 for one that is held', ('\t_run_negative(e, -10)\n', '\tif not e.pause_bool:\n\t\t_run_negative(e, -10)\n'))
    # the screen's shake as a hit sets it (1d step 2a)
    add('all three', HIT_RESULT, 'pause: a hit shakes no screen', ('\t\tc.world.env_shake.start_hit(hd, c.local_scale)\n', '\t\tpass\n'))
    add('all three', HIT_RESULT, 'pause: a shake of no time shakes', ('\tif hd.envshake_time > 0:\n', '\tif hd.envshake_time != 0:\n'))
    add('all three', HIT_RESULT, "pause: the shake in the scale of the one hit", ('env_shake.start_hit(hd, c.local_scale)', 'env_shake.start_hit(hd, getter.local_scale)'))
    add('all three', SHAKE, 'pause: the shake rounded, not cut', ('Support.i32_of(Support.f32(Support.f32(float(hd.envshake_ampl)) * scale))', 'roundi(Support.f32(Support.f32(float(hd.envshake_ampl)) * scale))'))
    add('all three', SHAKE, "pause: the shake's diradd taken from the HitDef", ('\tdiradd = 0.0\n\tdecay = 1.0\n', '\tdiradd = hd.envshake_diradd\n\tdecay = 1.0\n'))
    add('all three', SHAKE, "pause: the shake's decay taken from the HitDef", ('\tdecay = 1.0\n', '\tdecay = hd.envshake_decay\n'))
    add('all three', SHAKE, 'pause: a phase of 90 from above 90 only', ('freq >= 90.0', 'freq > 90.0'))
    add('all three', SHAKE, 'pause: a phase given is not taken', ('\tif is_nan(phase):', '\tif true:'))
    add('all three', SHAKE, 'pause: the shake never starts', ('\t\tcur_time = time\n', '\t\tpass\n'))
    add('plain+fallback', HITDEF_GO, "pause: the shake's time and size swapped", ('\t\tlist(p, "i", []string{p.Name + " = %s"}, done)\n\tcase "envshake_freq"', '\t\tother := map[string]string{"envshake_time": "envshake_ampl", "envshake_ampl": "envshake_time", "fall_envshake_time": "fall_envshake_ampl", "fall_envshake_ampl": "fall_envshake_time"}\n\t\tlist(p, "i", []string{other[p.Name] + " = %s"}, done)\n\tcase "envshake_freq"'))
    add('plain+fallback', HITDEF_GO, "pause: the shake's frequency below 0", ('p.Name + " = maxf(%s, 0.0)"', 'p.Name + " = %s"'))
    add('plain+fallback', HITDEF_GO, "pause: the shake's phase for its frequency", ('case "envshake_phase", "fall_envshake_phase":\n\t\tlist(p, "f", []string{p.Name + " = %s"}, done)', 'case "envshake_phase", "fall_envshake_phase":\n\t\tlist(p, "f", []string{strings.Replace(p.Name, "phase", "freq", 1) + " = %s"}, done)'))
    add('interpreter', CTRL, "pause: the shake's frequency below 0, in the interpreter", ('hd.envshake_freq = maxf(Exp.eval_f(v[0], c), 0.0)', 'hd.envshake_freq = Exp.eval_f(v[0], c)'))
    add('interpreter', CTRL, "pause: the shake's time for its size, in the interpreter", ('hd.envshake_ampl = Exp.eval_i(v[0], c)', 'hd.envshake_time = Exp.eval_i(v[0], c)'))
    add('interpreter', CTRL, "pause: the shake's phase for its frequency, in the interpreter", ('hd.envshake_phase = Exp.eval_f(v[0], c)', 'hd.envshake_freq = Exp.eval_f(v[0], c)'))
    # the explods (1d step 2b; "spark:" holds those a hit's spark shows): the parameters, in the writers and in the interpreter
    EXPLOD = 'runtimes/godot/vibugen_runtime/core/explod.gd'
    for label, a, b in (('bindtime for removetime', '"bind_time = %s"', '"remove_time = %s"'), ('removetime for bindtime', '"remove_time = %s"', '"bind_time = %s"'),
                        ('supermovetime for pausemovetime', '"super_move_time = %s"', '"pause_move_time = %s"'),
                        ('pausemovetime for supermovetime', '"pause_move_time = %s"', '"super_move_time = %s"'),
                        ('sprpriority for the layer', '"sprpriority = %s"', '"layer = %s"'), ('facing for vfacing', '"set_facing(%s)"', '"set_vfacing(%s)"'),
                        ('vfacing for facing', '"set_vfacing(%s)"', '"set_facing(%s)"'), ('supermove the other way', '"supermove": "super_move_time = -1 if %s else 0"', '"supermove": "super_move_time = 0 if %s else -1"'),
                        ('ontop leaves the priority', '"set_ontop(%s)"', '"ontop = %s"'), ('under for ontop', '"under": "under = %s",\n\t\t"rem', '"under": "ontop = %s",\n\t\t"rem'),
                        ('removeongethit for ignorehitpause', '"remove_on_get_hit = %s"', '"ignore_hit_pause = %s"'),
                        ('ignorehitpause for removeongethit', '"ignorehitpause": "ignore_hit_pause = %s"', '"ignorehitpause": "remove_on_get_hit = %s"'),
                        ('ownpal not taken', '"own_pal = %s"', '"under = %s"'), ('velocity for accel', '"pos": "relative", "velocity": "velocity", "accel": "accel", "scale": "scale"}\n\tif id', '"pos": "relative", "velocity": "accel", "accel": "accel", "scale": "scale"}\n\tif id'),
                        ('accel for velocity', '"pos": "relative", "velocity": "velocity", "accel": "accel", "scale": "scale"}\n\tif id', '"pos": "relative", "velocity": "velocity", "accel": "velocity", "scale": "scale"}\n\tif id'), ('scale for pos', '"pos": "relative", "velocity": "velocity", "accel": "accel", "scale": "scale"}\n\tif id', '"pos": "relative", "velocity": "velocity", "accel": "accel", "scale": "relative"}\n\tif id'),
                        ('y for x', '"fff", []string{at + ".x = %s", at + ".y = %s"', '"fff", []string{at + ".y = %s", at + ".x = %s"'), ('random\'s axes', 'explod_random(0, %s)", "e.explod_random(1, %s)", "e.explod_random(2, %s)"}, done)\n\t\tcase "shadow"', 'explod_random(1, %s)", "e.explod_random(0, %s)", "e.explod_random(2, %s)"}, done)\n\t\tcase "shadow"'),
                        ('the shadow\'s green for its red', '"e.explod.shadow.x = %s", "e.explod.shadow.y', '"e.explod.shadow.y = %s", "e.explod.shadow.x'),
                        ('alpha\'s two exchanged', 'at + ".alpha.x = clampi(%s, 0, 255)", at + ".alpha.y', 'at + ".alpha.y = clampi(%s, 0, 255)", at + ".alpha.x'),
                        ('alpha not bounded', '\t\tif constantIn(p.Values[i].Expr, 0, 255) {', '\t\tif true {'), ('an id below 0 kept', 'constantIn(id.Values[0].Expr, 0, math.MaxInt32)', 'constantIn(id.Values[0].Expr, math.MinInt32, math.MaxInt32)'),
                        ('trans not taken', 'f.w.line("%s.trans = %q", at, oneFlag(p, 2))', ''), ('postype not taken', 'f.w.line("e.explod.%s = %q", p.Name, oneFlag(p, 0))', 'if p.Name != "postype" {\n\t\t\t\tf.w.line("e.explod.%s = %q", p.Name, oneFlag(p, 0))\n\t\t\t}'),
                        ('the action\'s prefix not taken', 'textLit(prefixOf(p)), code)\n\t\t\t\tdone()\n\t\t\t})\n\t\tdefault', '`""`, code)\n\t\t\t\tdone()\n\t\t\t})\n\t\tdefault'), ('MakeDust\'s y for x', '{"e.dust_pos.x = %s", "e.dust_pos.y', '{"e.dust_pos.y = %s", "e.dust_pos.x'),
                        ('MakeDust\'s spacing not taken', '"e.dust_every = %s"', '"e.dust_pos.z = float(%s)"')):
        add('plain+fallback', 'compiler/backend-godot/effects.go', 'explod: ' + label, (a, b))
    add('plain+fallback', GODOT_GO, 'explod: RemoveExplod takes them all', ('f.w.line("e.remove_explods(%s)", code)', 'f.w.line("e.remove_explods(mini(-1, %s))", code)'))
    add('plain+fallback', TRIGGERS, 'explod: NumExplod counts the targets', ('method: "num_explod"', 'method: "num_target"'))
    for name, other in (('time', 'ampl'), ('freq', 'phase'), ('phase', 'freq')):
        add('plain+fallback', TRIGGERS, f'explod: GetHitVar(fall.envshake.{name}) reads the {other}', (f'e + ".ghv.fall_envshake_{name}"', f'e + ".ghv.fall_envshake_{other}"'))
        add('interpreter', EXP, f'explod: GetHitVar(fall.envshake.{name}) reads the {other}, in the interpreter', (f'(c.ghv.fall_envshake_{name})', f'(c.ghv.fall_envshake_{other})'))
    add('plain+fallback', TRIGGERS, "explod: GetHitVar(fall.envshake.ampl) in its own units", ('".fall_shake_ampl(" + oc + ")"', '".fall_shake_ampl(" + e + ")"'))
    add('interpreter', EXP, "explod: GetHitVar(fall.envshake.ampl) in its own units, in the interpreter", ('c.fall_shake_ampl(oc)', 'c.fall_shake_ampl(c)'))
    add('interpreter', EXP, 'explod: NumExplod counts the targets, in the interpreter', ('count = c.num_explod(asked)', 'count = c.num_target(asked)'))
    for label, a, b in (('bindtime for removetime', 'made.bind_time = ', 'made.remove_time = '), ('removetime for bindtime', 'made.remove_time = ', 'made.bind_time = '),
                        ('supermovetime for pausemovetime', 'made.super_move_time = Exp', 'made.pause_move_time = Exp'),
                        ('pausemovetime for supermovetime', 'made.pause_move_time = Exp', 'made.super_move_time = Exp'),
                        ('sprpriority for the layer', 'made.sprpriority = ', 'made.layer = '), ('facing for vfacing', 'made.set_facing(', 'made.set_vfacing('),
                        ('vfacing for facing', 'made.set_vfacing(', 'made.set_facing('), ('supermove the other way', '-1 if Exp.eval_b(v[0], c) else 0', '0 if Exp.eval_b(v[0], c) else -1'),
                        ('ontop leaves the priority', 'made.set_ontop(Exp.eval_b(v[0], c))', 'made.ontop = Exp.eval_b(v[0], c)'), ('under for ontop', 'made.under = ', 'made.ontop = '),
                        ('removeongethit for ignorehitpause', 'made.remove_on_get_hit = ', 'made.ignore_hit_pause = '),
                        ('ignorehitpause for removeongethit', 'made.ignore_hit_pause = ', 'made.remove_on_get_hit = '), ('ownpal not taken', 'made.own_pal = ', 'made.under = '),
                        ('velocity for accel', 'made.velocity[i]', 'made.accel[i]'), ('accel for velocity', 'made.accel[i]', 'made.velocity[i]'), ('scale for pos', 'made.scale[i]', 'made.relative[i]'),
                        ('y for x', 'made.relative[i] = ', 'made.relative[1 - i] = '), ('random\'s axes', 'Op.explod_random:\n\t\t\t\tfor i in v.size():\n\t\t\t\t\tcrun.explod_random(i, ', 'Op.explod_random:\n\t\t\t\tfor i in v.size():\n\t\t\t\t\tcrun.explod_random(1 - i, '),
                        ('the shadow\'s blue for its red', 'made.shadow[i]', 'made.shadow[2 - i]'),
                        ('alpha\'s two exchanged', 'made.alpha.x = clampi(Exp.eval_i(v[0], c), 0, 255)', 'made.alpha.x = clampi(Exp.eval_i(v[1], c), 0, 255)'),
                        ('alpha not bounded', 'made.alpha.y = clampi(Exp.eval_i(v[1], c), 0, 255)', 'made.alpha.y = Exp.eval_i(v[1], c)'),
                        ('an id below 0 kept', 'made.id = maxi(0, Exp.eval_i(v[0], c))', 'made.id = Exp.eval_i(v[0], c)'), ('trans add for none', '["none", "add", "sub", "subadd", "default"]', '["add", "none", "sub", "subadd", "default"]'),
                        ('postype P2 for P1', 'Op.explod_postype:\n\t\t\t\tmade.postype = POSTYPES[', 'Op.explod_postype:\n\t\t\t\tmade.postype = ["P2", "P1", "Front", "Back", "Left", "Right", "None"]['),
                        ('postype Front for Back', 'Op.explod_postype:\n\t\t\t\tmade.postype = POSTYPES[', 'Op.explod_postype:\n\t\t\t\tmade.postype = ["P1", "P2", "Back", "Front", "Left", "Right", "None"]['),
                        ('postype Left for Right', 'Op.explod_postype:\n\t\t\t\tmade.postype = POSTYPES[', 'Op.explod_postype:\n\t\t\t\tmade.postype = ["P1", "P2", "Front", "Back", "Right", "Left", "None"]['),
                        ('the action\'s prefix not taken', 'made.set_anim(v[0].get_string_from_utf8(), ', 'made.set_anim("", '), ('MakeDust\'s y for x', 'crun.dust_pos[i]', 'crun.dust_pos[1 - i]'),
                        ('MakeDust\'s spacing not taken', 'crun.dust_every = Exp', 'var _every := Exp'), ('RemoveExplod takes them all', 'asked = Exp.eval_i(p[1][0], c)\n\t\t\t\t\telse:\n\t\t\t\t\t\tUnported.reached("RemoveExplod', 'asked = -1\n\t\t\t\t\telse:\n\t\t\t\t\t\tUnported.reached("RemoveExplod')):
        add('interpreter', CTRL, f'explod: {label}, in the interpreter', (a, b))
    # what makes one, and what takes one away
    for label, a, b in (('its id the engine\'s own', '\texplod.id = 0\n\tvar v', '\tvar v'), ('postype P1 for a 1.1 character too', 'if v[0] == 1 and v[1] == 1:\n\t\texplod.postype', 'if false:\n\t\texplod.postype'),
                        ('postype None by the character\'s own version', 'var v: Array = st_wgi().mugen_version\n\tif v[0] == 1 and v[1] == 1:\n\t\texplod', 'var v: Array = char_data.mugen_version\n\tif v[0] == 1 and v[1] == 1:\n\t\texplod'),
                        ('one more than there may be', 'const EXPLOD_MAX := 512', 'const EXPLOD_MAX := 513'), ('random as far as its whole size', 'Support.f32(size / 2.0)', 'size'),
                        ('random one way only', 'world.rand_f(-half, half)', 'world.rand_f(0.0, half)'), ('the state\'s owner\'s action', 'var actions = char_data.anims if x.anim_ffx', 'var actions = state_owner.anims if x.anim_ffx'),
                        ('an S action among the common ones', 'if x.anim_ffx == "" or x.anim_ffx == "s" else', 'if x.anim_ffx == "" else'),
                        ('NumExplod counts the engine\'s own', 'if x.id >= 0 and x.owner_id == id and (id_asked < 0', 'if x.owner_id == id and (id_asked < 0'), ('NumExplod(0) counts them all', 'if x.id >= 0 and x.owner_id == id and (id_asked < 0', 'if x.id >= 0 and x.owner_id == id and (id_asked <= 0'),
                        ('RemoveExplod takes the engine\'s own', 'if explods[i].id >= 0 and explods[i].owner_id == id and (id_asked < 0', 'if explods[i].owner_id == id and (id_asked < 0'), ('RemoveExplod of 0 takes them all', 'if explods[i].id >= 0 and explods[i].owner_id == id and (id_asked < 0', 'if explods[i].id >= 0 and explods[i].owner_id == id and (id_asked <= 0'),
                        ('dust a tick later', 'if dust_count < maxi(1, every):', 'if dust_count <= maxi(1, every):'), ('dust of a spacing of 0 on every tick', 'maxi(1, every)', 'every'), ('dust from the count on', '\tdust_count = 0\n\tif explods', '\tif explods'),
                        ('dust behind', 'dust.sprpriority = Support.I32_MAX', 'dust.sprpriority = 0'), ('dust the engine counts', '\tdust.relative = Vector3(x, y, z)\n', '\tdust.relative = Vector3(x, y, z)\n\tdust.id = 0\n'),
                        ('dust\'s draw.offset left in', 'make_dust(Support.f32(dust_pos.x - char_data.constants["size.draw.offset.x"])', 'make_dust(Support.f32(dust_pos.x)'),
                        ('a slide\'s dust in a pause', 'if world.pause_time == 0 and world.super_time == 0', 'if world.super_time == 0'), ('a slide\'s dust in a super pause', 'if world.pause_time == 0 and world.super_time == 0', 'if world.pause_time == 0'),
                        ('a slide\'s dust in the air', 'world.super_time == 0 and pos.y == ground_y', 'world.super_time == 0'), ('a slide\'s dust lying', '(state_type == "S" or state_type == "C")', '(state_type == "S" or state_type == "C" or state_type == "L")'),
                        ('no dust crouching', '(state_type == "S" or state_type == "C")', '(state_type == "S")'), ('no dust in state 52', ' or state_no == 52)', ')'), ('a slide\'s dust of any move', 'dust_last_x)) >= 1 or', 'dust_last_x)) > 0 or'),
                        ('a slide\'s dust from the tick after', '\tdust_last_x = x\n', '\tif dust_count == 0:\n\t\tdust_last_x = x\n'),
                        ('a fall shakes the screen again', '\t\tghv.fall_envshake_time = 0\n', ''), ('a fall\'s shake in one unit', 'world.env_shake.start_fall(ghv, local_scale)', 'world.env_shake.start_fall(ghv, 1.0)'),
                        ('GetHitVar(fall.envshake.ampl) the other way', 'float(ghv.fall_envshake_ampl)) * Support.f32(local_scale / oc.local_scale)', 'float(ghv.fall_envshake_ampl)) * Support.f32(oc.local_scale / local_scale)')):
        add('all three', ENTITY, 'explod: ' + label, (a, b))
    add('all three', RUNNER, 'explod: a slide\'s dust before state +1', ('\t\te.slide_dust()\n', ''), ('\t_run_negative(e, -10)\n', '\tif not e.pause_bool:\n\t\te.slide_dust()\n\t_run_negative(e, -10)\n'))
    add('all three', RUNNER, 'explod: no tick since the last dust', ('\t\te.dust_count += 1', '\t\te.dust_count += 0'))
    # where one stands, how it moves, when it goes, and in what order they are drawn (the cases, harness/oracle/explod_cases.go)
    for label, a, b in (('a common action without its palette', '\tif ffx != "" and ffx != "s":\n\t\town_pal = true\n', ''), ('facing 0 turns it', 'relative_facing = -1.0 if v < 0', 'relative_facing = -1.0 if v <= 0'),
                        ('vfacing 0 turns it', '\tvfacing = -1.0 if v < 0', '\tvfacing = -1.0 if v <= 0'), ('ontop stays on the layer', '\t\tlayer = 1\n', ''),
                        ('ontop keeps the priority', '\t\tsprpriority = 0\n', ''), ('P2\'s from itself', '\t\t\t\t_place_at(p2)', '\t\t\t\t_place_at(c)'), ('postype None from itself', '\t\t"Front":\n\t\t\tpostype = ', '\t\t"None":\n\t\t\t_place_at(c)\n\t\t"Front":\n\t\t\tpostype = '),
                        ('Front on the stage', 'postype == "None" else "screen"', 'postype == "None" or postype == "Front" else "screen"'), ('Front behind it', 'postype = "Right" if c.facing > 0', 'postype = "Right" if c.facing < 0'),
                        ('Back does not turn it', '\t\t\tfacing = c.facing\n', ''), ('Back in front of it', 'postype = "Left" if c.facing > 0', 'postype = "Left" if c.facing < 0'),
                        ('Back does not turn its x', '\t\t\tif postype == "Right":\n\t\t\t\trelative.x *= -1\n', ''), ('the screen\'s width in units of 320', 'Support.f32(Support.f32(c.world.game_width / local_scale) / 2.0)', 'Support.f32(c.world.game_width / 2.0)'),
                        ('Left on the right', 'if postype == "Left":', 'if postype != "Left":'), ('bound to its owner whoever it is at', '\tbind_id = p.id\n', '\tbind_id = owner_id\n'), ('its x not turned', '\trelative.x *= p.facing\n', ''),
                        ('its y without the drawing offset', 'p.pos.y + p.offset_y()', 'p.pos.y'), ('ends a tick late', 'time >= remove_time or', 'time > remove_time or'), ('removetime -2 for ever', 'remove_time <= -2 and anim.loop_end', 'remove_time < -2 and anim.loop_end'),
                        ('ends as the tick ends', 'if begins and (remove_time', 'if ends and (remove_time'), ('stays when it is hit', 'if remove_on_get_hit and c != null and c.get_hit', 'if remove_on_get_hit and c != null and not c.get_hit'), ('goes when it guards', ' and not c.in_guard_state()', ''),
                        ('held from the frame after', '\t\theld = _is_held(c, world)\n\tif not held:\n', '\t\theld = false\n\tif not held:\n'), ('bound on the screen', 'if bind_time != 0 and (space == "stage" or postype == "P1" or postype == "P2" or _before_1_1):', 'if bind_time != 0:'),
                        ('never bound on the screen', 'if bind_time != 0 and (space == "stage" or postype == "P1" or postype == "P2" or _before_1_1):', 'if bind_time != 0 and space == "stage":'), ('bound for ever is not', 'if bind_time != 0 and', 'if bind_time > 0 and'),
                        ('bound to the place of the tick\'s end', '_in_own_units(p.inter_pos.x, p)', '_in_own_units(p.pos.x, p)'), ('it moves by whole ticks', 'pos = new_pos - (new_pos - old_pos) * Support.f32(1.0 - world.tick_interpolation(ends))', 'pos = new_pos'),
                        ('a held one moves on', '\t\t\tstay_at(pos)\n\t\telse:', '\t\t\tpass\n\t\telse:'), ('no older', '\t\t\ttime += 1\n', ''), ('bound a tick longer', 'if bind_time > 0:\n', 'if bind_time > 1:\n'),
                        ('its speed not turned', 'velocity.x * facing', 'velocity.x'), ('faster before it moves', '\t\t\tnew_pos = pos + Vector3(velocity.x * facing, velocity.y, velocity.z)\n\t\t\tvelocity += accel\n', '\t\t\tvelocity += accel\n\t\t\tnew_pos = pos + Vector3(velocity.x * facing, velocity.y, velocity.z)\n'),
                        ('another\'s units taken for its own', 'Support.f32(Support.f32(v * p.local_scale) / local_scale)', 'v'), ('held in a super pause at supermovetime + 1', 'super_move_time >= 0 and time >= super_move_time', 'super_move_time >= 0 and time > super_move_time'),
                        ('held in a pause at pausemovetime + 1', 'pause_move_time >= 0 and time >= pause_move_time', 'pause_move_time >= 0 and time > pause_move_time'), ('supermovetime -2 held', 'super_move_time < -2', 'super_move_time < -1'),
                        ('pausemovetime -3 free', 'pause_move_time < -2', 'pause_move_time < -3'), ('a super pause lets the pause hold too', '\telif w.pause_time > 0:', '\tif w.pause_time > 0:'), ('held by no hit pause', 'c.act_tmp % 2 < 0', 'false'), ('held in a pause as in a hit pause', 'c.act_tmp % 2 < 0', 'c.act_tmp < 0'),
                        ('drawn in its owner\'s units', 'return Vector2(inter_pos.x * local_scale, inter_pos.y * local_scale)', 'return Vector2(inter_pos.x, inter_pos.y)'), ('as big in another\'s state as there', '_picture_scale = c.char_data.local_scale', '_picture_scale = c.local_scale'),
                        ('its picture never turned', '_picture_scale * true_facing() * scale.x', '_picture_scale * scale.x'), ('its picture never upside down', '_picture_scale * vfacing * scale.y', '_picture_scale * scale.y'), ('a facing of its own alone', 'return facing * relative_facing', 'return relative_facing'),
                        ('its depth left out of the order', 'Support.i32(sprpriority + Support.i32_of(Support.f32(inter_pos.z * local_scale)))', 'sprpriority'), ('a common picture as big as its owner\'s', 'return 1.0 if anim_ffx == "" or anim_ffx == "s" else _common_scale', 'return 1.0')):
        add('all three', EXPLOD, 'explod: ' + label, (a, b))
    for label, a, b in (('under on the front layer too', 'int(a.under and a.layer == 0)', 'int(a.under)'), ('under in front', '\tvar a_at := a.layer * 2 - int', '\tvar a_at := a.layer * 2 + int'), ('the higher behind', 'return a_priority < b_priority', 'return a_priority > b_priority'),
                        ('the ontop ones behind', 'return b.ontop', 'return a.ontop'), ('the newer ontop one behind', 'return a.timestamp <= b.timestamp', 'return a.timestamp > b.timestamp'), ('of one tick, the earlier ontop one in front', 'return a.timestamp <= b.timestamp', 'return a.timestamp < b.timestamp'),
                        ('of one tick, the later one in front', 'return a.timestamp > b.timestamp', 'return a.timestamp >= b.timestamp')):
        add('all three', WORLD, 'explod: ' + label, (a, b))
    # the palette effects, the afterimages and the shake (step 1d.2b, labelled "effect:"): each parameter, bound and flag of the two forms, then
    # what they come to on each tick
    AFTER_IMAGE = 'runtimes/godot/vibugen_runtime/rendering/after_image.gd'
    for label, a, b in (('time for the period', 'fx + ".time = %s"', 'fx + ".sin_period = %s"'), ('the colour in 256ths not divided', 'fx + ".set_color(%s)"', 'fx + ".color = %s"'),
                        ('add for mul', 'fx+"."+name, done', 'fx+".add", done'), ('invertall not taken', 'fx + ".invertall = %s"', 'fx + ".enable = %s"'),
                        ('sinadd as add', 'fx+".sinadd", func()', 'fx+".add", func()'), ('the wave as it stands', 'fx + ".set_sin_period(%s)"', 'fx + ".sin_period = absi(%s)"'),
                        ('a constant colour\'s green for its red', 'three.Values[0].Expr.Int, three.Values[1].Expr.Int, three', 'three.Values[1].Expr.Int, three.Values[0].Expr.Int, three'),
                        ('a colour\'s green for its red', '{at + ".x = %s", at + ".y = %s", at + ".z = %s"}, done)\n}', '{at + ".y = %s", at + ".x = %s", at + ".z = %s"}, done)\n}'),
                        ('PalFX keeps what was', '"PalFX": "begin(e.st_wgi())"', '"PalFX": "enable = true"'), ('PalFX by the character\'s own version', '"begin(e.st_wgi())"', '"begin(e.char_data)"'),
                        ('AllPalFX on the character', '"AllPalFX": "e.world.all_palfx"', '"AllPalFX": "e.palfx"'), ('BGPalFX on everything', '"BGPalFX": "e.world.bg_palfx"', '"BGPalFX": "e.world.all_palfx"'),
                        ('AllPalFX\'s blend inverted as a character\'s', '"AllPalFX": "clear()"', '"AllPalFX": "begin(e.st_wgi())"'), ('BGPalFX\'s blend as everything\'s', '"begin_stage()"', '"clear()"'),
                        ('afterimages\' time for their length', 'at + "time = %s"}, done)\n\t\tcase "length"', 'at + "length = %s"}, done)\n\t\tcase "length"'),
                        ('length for framegap', 'at + p.Name + " = %s"', 'at + "length = %s"'), ('timegap 0 kept', 'constantIn(p.Values[0].Expr, 1, math.MaxInt32)', 'constantIn(p.Values[0].Expr, 0, math.MaxInt32)'),
                        ('a timegap worked out not bounded', '"timegap = maxi(1, %s)"', '"timegap = %s"'), ('palcolor not taken', 'at + "set_color(%s)"', 'at + "count = %s"'),
                        ('palinvertall not taken', 'at + "pal_invert = %s"', 'at + "ignore_hit_pause = %s"'), ('ignorehitpause not taken', 'at + "ignore_hit_pause = %s"', 'at + "pal_invert = %s"'),
                        ('every colour the added one', 'at+"pal_"+p.Name[len("pal"):]', 'at+"pal_add"'), ('palmul\'s green for its red', 'at + "pal_mul.x = %s", at + "pal_mul.y', 'at + "pal_mul.y = %s", at + "pal_mul.x'),
                        ('no steps made', '"e.after_image.setup()"', '"pass"'), ('the shake\'s size as it stands', '"set_ampl(%s, e.local_scale)"', '"ampl = float(%s)"'),
                        ('freq below 0', '"freq = maxf(0.0, %s)"', '"freq = %s"'), ('phase past a half turn', '"phase = clampf(%s, -180.0, 180.0)"', '"phase = %s"'), ('phase below minus a half turn', 'clampf(%s, -180.0,', 'clampf(%s, -360.0,'),
                        ('the shake\'s time not taken', '"i", "time = %s"', '"i", "cur_time = %s"'), ('the shake keeps what was', 'f.w.line(at + "clear()")', ''), ('the shake never starts', 'f.w.line(at + "start()")', '')):
        add('plain+fallback', 'compiler/backend-godot/effects.go', 'effect: ' + label, (a, b))
    add('plain+fallback', HITDEF_GO, 'effect: a HitDef\'s on the attacker', ('"e.hd_palfx()"', '"e.palfx"'))
    add('plain+fallback', GODOT_GO, 'effect: invisible not taken', ('"invisible": "invisible"', '"invisible": noShadow'))
    for label, a, b in (('time for the period', '\t\t\tfx.time = Exp', '\t\t\tfx.sin_period = Exp'), ('the colour not divided', 'fx.set_color(Exp.eval_f(v[0], c))', 'fx.color = Exp.eval_f(v[0], c)'),
                        ('add for mul', 'fx.mul[i] = ', 'fx.add[i] = '), ('mul for add', 'fx.add[i] = ', 'fx.mul[i] = '), ('sinadd as add', 'fx.sinadd[i] = ', 'fx.add[i] = '),
                        ('the wave as it stands', 'fx.set_sin_period(Exp.eval_i(v[3], c) if v.size() > 3 else 0)', 'fx.sin_period = absi(Exp.eval_i(v[3], c) if v.size() > 3 else 0)'), ('invertall not taken', 'fx.invertall = Exp', 'fx.enable = Exp'),
                        ('PalFX by the character\'s own version', 'crun.palfx.begin(c.st_wgi())', 'crun.palfx.begin(c.char_data)'), ('AllPalFX keeps what was', '\t\t\tc.world.all_palfx.clear()\n', ''),
                        ('AllPalFX on the character', '_palfx_param(c.world.all_palfx, p, c)', '_palfx_param(c.palfx, p, c)'), ('BGPalFX on everything', '_palfx_param(c.world.bg_palfx, p, c)', '_palfx_param(c.world.all_palfx, p, c)'),
                        ('BGPalFX\'s blend as everything\'s', 'c.world.bg_palfx.begin_stage()', 'c.world.bg_palfx.clear()'), ('a HitDef\'s on the attacker', '_palfx_param(crun.hd_palfx(hd), p, c)', '_palfx_param(crun.palfx, p, c)'),
                        ('afterimages\' time for their length', '\t\t\t\tai.time = ', '\t\t\t\tai.length = '), ('length for framegap', 'ai.framegap = ', 'ai.length = '), ('framegap for length', 'ai.length = ', 'ai.framegap = '),
                        ('timegap 0 kept', 'ai.timegap = maxi(1, Exp.eval_i(v[0], c))', 'ai.timegap = Exp.eval_i(v[0], c)'), 
                        ('alpha\'s two exchanged', 'Vector2i(Exp.eval_i(v[0], c), Exp.eval_i(v[1], c)) # trans', 'Vector2i(Exp.eval_i(v[1], c), Exp.eval_i(v[0], c)) # trans'), ('trans not taken', 'ai.trans = TRANS[Exp.eval_i(v[2], c)]', 'Exp.eval_i(v[2], c)'),
                        ('palcolor not taken', 'ai.set_color(Exp.eval_i(v[0], c))', 'Exp.eval_i(v[0], c)'), ('palinvertall not taken', 'ai.pal_invert = Exp.eval_b(v[0], c)', 'Exp.eval_b(v[0], c)'),
                        ('palbright for palcontrast', 'ai.pal_bright[i]', 'ai.pal_contrast[i]'), ('palcontrast for palbright', 'ai.pal_contrast[i]', 'ai.pal_bright[i]'), ('palpostbright for paladd', 'ai.pal_postbright[i]', 'ai.pal_add[i]'),
                        ('paladd for palpostbright', 'ai.pal_add[i]', 'ai.pal_postbright[i]'), ('palmul\'s green for its red', 'ai.pal_mul[i] = Exp.eval_f(v[i], c)', 'ai.pal_mul[(i + 1) % 3] = Exp.eval_f(v[i], c)'),
                        ('ignorehitpause not taken', 'ai.ignore_hit_pause = Exp', 'ai.pal_invert = Exp'), ('no steps made', '\tai.setup()\n', ''), ('AfterImageTime not taken', 'crun.after_image.set_time(Exp.eval_i(p[1][0], c))', 'Exp.eval_i(p[1][0], c)'),
                        ('AfterImageTime worked out without afterimages', 'if crun != null and crun.has_after_image():', 'if crun != null and Exp.eval_i(ctrl["params"][-1][1][0], c) != -77 and crun.has_after_image():'),
                        ('the shake\'s size in one unit', 'shake.set_ampl(Exp.eval_i(p[1][0], c), c.local_scale)', 'shake.set_ampl(Exp.eval_i(p[1][0], c), 1.0)'), ('freq below 0', 'maxf(0.0, Exp.eval_f(p[1][0], c))', 'Exp.eval_f(p[1][0], c)'),
                        ('phase past a half turn', 'clampf(Exp.eval_f(p[1][0], c), -180.0, 180.0)', 'Exp.eval_f(p[1][0], c)'), ('the shake\'s time not taken', 'shake.time = Exp', 'shake.cur_time = Exp'),
                        ('the shake keeps what was', '\tshake.clear()\n', ''), ('the shake never starts', '\tshake.start()\n', ''), ('invisible not taken', 'crun.invisible = enable', 'pass')):
        add('interpreter', CTRL, f'effect: {label}, in the interpreter', (a, b))
    # what they come to: PalFx, AfterImage, EnvShake, and where a turn and a frame run them
    for label, a, b in (('no 1.1 character\'s blend inverted', 'return -2 if eleven and', 'return 0 if eleven and'), ('an IKEMEN GO character\'s inverted too', ' and owner.ikemen_version[0] == 0 and owner.ikemen_version[1] == 0', ''),
                        ('the stage\'s blend as a character\'s', '\tinvertblend = -3\n', '\tinvertblend = -2\n'), ('the wave begins the same way below 0', '\tif ticks < 0:\n\t\tsinadd = -sinadd\n', ''),
                        ('color in 255ths', 'color = Support.f32(x / 256.0)', 'color = Support.f32(x / 255.0)'), ('a hit gives no time', '\ttime = from.time\n', ''), ('a hit gives no colour', '\tcolor = from.color\n', ''),
                        ('a hit gives no add', '\tadd = from.add\n', ''), ('a hit gives no mul', '\tmul = from.mul\n', ''), ('a hit gives no wave', '\tsinadd = from.sinadd\n', ''), ('a hit gives no period', '\tsin_period = from.sin_period\n', ''),
                        ('a hit does not invert', '\tinvertall = from.invertall\n', ''), ('a hit\'s blend not inverted', '\tinvertblend = from.invertblend\n', ''), ('the wave does not go on', 'sin_time = (sin_time + 1) % sin_period', 'pass'),
                        ('no tick less', '\tif time > 0:\n\t\ttime -= 1\n', ''), ('one for ever ends', 'enable = time != 0', 'enable = time > 0'), ('no wave of two ticks', '\t\tif sin_period == 2:\n\t\t\tangle += PI / 2.0\n', ''),
                        ('no wave below three ticks', 'if sin_period > 1:', 'if sin_period > 2:'), ('the wave rounded, not cut', 'int(wave * sinadd[i])', 'roundi(wave * sinadd[i])'), ('the blend as it stands', '3 if invertblend <= -2 and invertall else invertblend\n\tif', 'invertblend\n\tif'),
                        ('this tick\'s mul the last one\'s', '\te_mul = mul\n\te_add = add\n\te_color = color\n\te_hue = hue\n\te_allow', '\te_add = add\n\te_color = color\n\te_hue = hue\n\te_allow'),
                        ('no colours worked out as MUGEN does', 'e_allow_neg = allow_neg', 'e_allow_neg = false')):
        add('all three', PALFX, 'effect: ' + label, (a, b))
    for label, a, b in (('more than there may be', 'const MAX_LENGTH := 60', 'const MAX_LENGTH := 61'), ('AfterImageTime 1 is one tick', '0 if ticks == 1 else ticks', 'ticks'), ('AfterImageTime goes on from there', '\ttime = 0 if ticks == 1 else ticks\n\tclock = 0\n', '\ttime = 0 if ticks == 1 else ticks\n'),
                        ('palcolor past 256', 'clampi(x, 0, 256)', 'maxi(x, 0)'), ('palcolor below 0', 'clampi(x, 0, 256)', 'mini(x, 256)'), ('length below 0', 'clampi(length, 0, MAX_LENGTH)', 'mini(length, MAX_LENGTH)'),
                        ('no place for one of none', 'kept.resize(maxi(1, length))', 'kept.resize(length)'), ('palpostbright on every step', 'if i == 1 else 0', 'if i >= 1 else 0'), ('palpostbright on the first', '\t\tif i > 0:\n', '\t\tif i >= 0:\n'),
                        ('palmul in float64', 'Support.f32(Support.f32(float(contrast[j])) * pal_mul[j])', 'float(contrast[j]) * snappedf(pal_mul[j], 0.0001)'), ('the steps not inverted', '\t\tfx.e_invertall = pal_invert\n', ''),
                        ('their blend as it stands', '3 if invertblend <= -2 and pal_invert else invertblend', 'invertblend'), ('those for ever end', '(time < 0 or clock <', '(time < -9 or clock <'), ('active a tick longer', 'clock < timegap * length + time - 1', 'clock <= timegap * length + time - 1'),
                        ('framegap 0 active', 'framegap >= 1', 'framegap >= 0'), ('every one drawn', '/ framegap * framegap', '/ framegap'), ('the one kept first not drawn', 'range(framegap, last + 1, framegap)', 'range(framegap, last, framegap)'),
                        ('before the character', '\t\tif p.priority >= now.priority: # never before the character\n\t\t\tp.priority = now.priority - 2\n', ''), ('the last drawn a gap longer', '(time - 2) / timegap + 1', '(time - 2) / timegap + 2'),
                        ('the steps of one priority', 'one.priority -= step', 'pass'), ('kept as near as the character', '\t\tp.priority -= 2\n', ''),
                        ('one kept every tick', '\t\twait = timegap\n', ''), ('its clock stands', '\tclock += 1\n', '')):
        add('all three', AFTER_IMAGE, 'effect: ' + label, (a, b))
    for label, a, b in (('the size not cut', 'ampl = Support.f32(float(Support.i32_of(Support.f32(Support.f32(float(x)) * scale))))', 'ampl = Support.f32(Support.f32(float(x)) * scale)'), ('a tick longer', '\tif cur_time <= 0:\n\t\tif time', '\tif cur_time < 0:\n\t\tif time'),
                        ('it never goes back', '\t\tif time > 0:\n\t\t\tclear()\n\t\treturn\n', '\t\treturn\n'), ('from the tick after', 'var elapsed := float(time - cur_time)', 'var elapsed := float(time - cur_time + 1)'),
                        ('its phase left out', 'Support.f32(phase + Support.f32(freq * elapsed))', 'Support.f32(freq * elapsed)'), ('it does not turn', 'Support.f32(dir + Support.f32(diradd * elapsed))', 'dir'), ('mul every tick', 'floorf(Support.f32(freq * elapsed) / 360.0)', 'elapsed'),
                        ('no decay', '\tif decay != 0:\n\t\tfactor *= pow(float(cur_time) / float(time), decay)\n', ''), ('its direction the other way', 'towards = -(towards * PI / 180.0)', 'towards = towards * PI / 180.0'),
                        ('x for y', 'Vector2(size * sin(towards), size * cos(towards))', 'Vector2(size * cos(towards), size * sin(towards))'), ('it does not count down', '\tcur_time -= 1\n', '')):
        add('all three', SHAKE, 'effect: ' + label, (a, b))
    for label, a, b in (('a HitDef\'s by the character\'s own version', 'hd.palfx.begin(st_wgi())', 'hd.palfx.begin(char_data)'), ('a HitDef\'s mul 256', 'hd.palfx.mul = Vector3i(255, 255, 255)', 'pass'),
                        ('afterimages by the character\'s own version', 'AfterImage.new(st_wgi())', 'AfterImage.new(char_data)'),
                        ('ended ones stay', '\tif not after_image.active():\n\t\tafter_image = null\n\t\treturn\n', '\tif not after_image.active():\n\t\treturn\n'),
                        ('kept on every frame', 'after_image.cue(now, ends and (', 'after_image.cue(now, (ends or true) and ('), ('kept while a pause holds it', '(act_tmp > 0 or hit_pause()', '(true or hit_pause()'),
                        ('never kept in a hit pause', ' or hit_pause() and after_image.ignore_hit_pause', ''), ('kept in every hit pause', 'hit_pause() and after_image.ignore_hit_pause', 'hit_pause()'),
                        ('kept where a hit shook it', 'now.place = _picture_pos()', 'now.place = draw_pos()'), ('always undarkened', 'now.undarkened = ignore_darken_time > 0', 'now.undarkened = true'), ('kept as if of priority 0', '\tnow.priority = spr_priority\n', ''),
                        ('kept facing right', '\tnow.facing = facing\n', ''), ('a hit does not shake it', 'if ghv.hitshaketime > 0 and state_time & 1:', 'if false:'), ('shaken on the even ticks', 'ghv.hitshaketime > 0 and state_time & 1:', 'ghv.hitshaketime > 0 and not state_time & 1:'),
                        ('shaken ahead', '\t\tat.x -= facing\n', '\t\tat.x += facing\n'), ('drawn in its own units', 'Vector2(Support.f32(inter_pos.x * local_scale) +', 'Vector2(inter_pos.x +'), ('without its Offset', '+ Support.f32(offset_x() * local_scale)', ''),
                        ('as big as in the other\'s state', 'return Vector2(Support.f32(char_data.local_scale * facing)', 'return Vector2(Support.f32(local_scale * facing)'), ('drawn facing right', 'Support.f32(char_data.local_scale * facing) *', 'char_data.local_scale *'),
                        ('without its xscale', ' * constants["size.xscale"], char_data', ', char_data'), ('without its yscale', 'char_data.local_scale * constants["size.yscale"])', 'char_data.local_scale)')):
        add('all three', ENTITY, 'effect: ' + label, (a, b))
    add('all three', HIT_RESULT, 'effect: a hit\'s effect on the attacker', ('getter.palfx.take(hd.palfx)', 'hd.palfx.take(getter.palfx)'))
    add('all three', HIT_RESULT, 'effect: a HitDef\'s for ever not given', ('hd.palfx.time > 0', 'hd.palfx.time > 1'))
    add('all three', WORLD, 'effect: AllPalFX not stepped', ('\t\tall_palfx.step()', '\t\tpass'))
    add('all three', WORLD, 'effect: BGPalFX not stepped', ('\t\tbg_palfx.step()\n', ''))
    for who in ('all', 'bg'):
        add('all three', WORLD, f'effect: {who}_palfx held by a pause', (f'\t\t{who}_palfx.step()', f'\t\tif super_time <= 0 and pause_time <= 0:\n\t\t\t{who}_palfx.step()'))
    add('all three', WORLD, 'effect: a held character\'s goes on', ('\tif not e.pause_bool:\n\t\tif e.own_palette: # one that several share is stepped once\n\t\t\te.palfx.step()\n', '\tif e.own_palette:\n\t\te.palfx.step()\n\tif not e.pause_bool:\n'))
    add('all three', HIT_DEF, 'effect: a HitDef keeps the last one\'s', ('\t\t\tset(p["name"], v.duplicate()', '\t\t\tif p["name"] != "palfx": set(p["name"], v.duplicate()'))
    add('all three', RUNNER, 'effect: the dust\'s count waits in a hit pause', ('\t\te.dust_count += 1', '\t\tif not e.hit_pause(): e.dust_count += 1'))
    add('all three', RUNNER, 'effect: the dust\'s count goes on while held', ('\t\te.dust_count += 1', '\te.dust_count += 1'))
    add('all three', WORLD, 'effect: a round begins with the last one\'s', ('\tall_palfx.clear() # resetGblEffect (2256-2265)\n\tbg_palfx.clear()\n', ''))
    add('all three', WORLD, 'effect: PalFX not stepped', ('\t\te.palfx.step()\n', '\t\tpass\n'))
    # the movement mechanics (1b step 3, part 1, labelled "phys:"): PosSet's axes, and each part's decisions
    add('plain+fallback', GODOT_GO, 'phys: PosSet y written as z', ('\t\t\t\tf.w.line("e.pos_set_%s(%s)", a, code)', '\t\t\t\tif a == "y" {\n\t\t\t\t\ta = "z"\n\t\t\t\t}\n\t\t\t\tf.w.line("e.pos_set_%s(%s)", a, code)'))
    add('interpreter', CTRL, 'phys: PosSet y as z', ('crun.pos_set_y_by(v, null if Exp.other_x == null else Exp.other_y)', 'crun.pos_set_z(v)'))
    add('all three', ENTITY, 'phys: the turn when P2 is ahead, not behind', ('return e != null and rd_dist_x(e, self) < 0', 'return e != null and rd_dist_x(e, self) > 0'))
    add('all three', WORLD, 'phys: the turn after the facing read for the keys', ('\t\tenvironment.turn(e)\n\te.update_fb_flip()', '\t\tpass\n\te.update_fb_flip()\n\tif e.helper_index == 0 and e.ctrl and e.state_no in [0, 11, 20]:\n\t\te.auto_turn()'))
    add('all three', RUNNER, 'phys: the brake while walking, not when both or neither held', ('if e.state_no == 20 and (b.b_buf > 0) == (b.f_buf > 0):', 'if e.state_no == 20 and (b.b_buf > 0) != (b.f_buf > 0):'))
    add('all three', RUNNER, 'phys: the jump key on a release', ('elif e.state_type == "S" and b.u_buf > 0 and not', 'elif e.state_type == "S" and b.u_buf < 0 and not'))
    add('all three', RUNNER, 'phys: the air jump only from 100 up', ('e.pos.y - e.ground_y <= -float(e.char_data.constants["movement.airjump.height"])', 'e.pos.y - e.ground_y <= -100.0'))
    add('all three', RUNNER, 'phys: crouch to stand while down is held', ('elif e.state_type == "C" and b.d_buf <= 0:', 'elif e.state_type == "C" and b.d_buf > 0:'))
    add('all three', ENTITY, 'phys: stand friction where crouch friction is', ('return char_data.constants["movement.stand.friction"]', 'return char_data.constants["movement.crouch.friction"]'))
    add('all three', ENTITY, 'phys: the stand friction stop at 2, not 1', ('if absf(vel.x) < Support.f32(1.0 / origin_ls):', 'if absf(vel.x) < Support.f32(2.0 / origin_ls):'))
    add('all three', ENTITY, 'phys: gravity upward', ('vel.y = Support.f32(vel.y + Support.f32(char_data.constants["movement.yaccel"] * scale))', 'vel.y = Support.f32(vel.y - Support.f32(char_data.constants["movement.yaccel"] * scale))'))
    add('all three', RUNNER, 'phys: the landing while rising', ('if e.physics == "A" and e.vel.y > 0 and e.pos.y >= e.ground_y', 'if e.physics == "A" and e.vel.y < 0 and e.pos.y >= e.ground_y'))
    # step 3's second part (labelled "3b:"): the triggers, redirects, controllers and Statedef parameters it ports
    PF, I = 'plain+fallback', 'interpreter'
    add(PF, TRIGGERS, '3b: Vel y reads x', ('return e + ".vel.y" }', 'return e + ".vel.x" }'))
    add(I, EXP, '3b: Vel y reads x', ('push_f(Support.f32(c.vel.y * Support.f32(c.local_scale', 'push_f(Support.f32(c.vel.x * Support.f32(c.local_scale'))
    add(PF, TRIGGERS, '3b: Pos y reads z', ('return e + ".pos.y - " + e', 'return e + ".pos.z - " + e'))
    add(I, EXP, '3b: Pos y reads z', ('push_f(Support.f32(Support.f32(c.pos.y - c.ground_y)', 'push_f(Support.f32(Support.f32(c.pos.z - c.ground_y)'))
    add(PF, TRIGGERS, '3b: Ctrl negated', ('return e + ".ctrl_trigger()" }', 'return "not " + e + ".ctrl_trigger()" }'))
    add(I, EXP, '3b: Ctrl negated', ('push_b(c.ctrl_trigger())', 'push_b(not c.ctrl_trigger())'))
    add(PF, TRIGGERS, '3b: PrevStateNo reads StateNo', ('return e + ".prev_state_no" }', 'return e + ".state_no" }'))
    add(I, EXP, '3b: PrevStateNo reads StateNo', ('push_i(c.prev_state_no)', 'push_i(c.state_no)'))
    add(PF, TRIGGERS, '3b: Power reads Life', ('return e + ".get_power()" }', 'return e + ".life" }'))
    add(I, EXP, '3b: Power reads Life', ('push_i(c.get_power())', 'push_i(c.life)'))
    add(PF, TRIGGERS, '3b: Facing negated', ('return "int(" + e + ".facing)" }', 'return "-int(" + e + ".facing)" }'))
    add(I, EXP, '3b: Facing negated', ('push_i(int(c.facing))', 'push_i(-int(c.facing))'))
    add(PF, TRIGGERS, '3b: ID reads the player number', ('return e + ".id" }', 'return e + ".player_no" }'))
    add(I, EXP, '3b: ID reads the player number', ('push_i(c.id)', 'push_i(c.player_no)'))
    add(PF, TRIGGERS, '3b: GameTime one ahead', ('return "e.world.match_time" }', 'return "(e.world.match_time + 1)" }'))
    add(I, EXP, '3b: GameTime one ahead', ('push_i(c.world.match_time)', 'push_i(c.world.match_time + 1)'))
    add(PF, TRIGGERS, '3b: size.ground.front reads ground.back', ('\t\ttrigs["Const "+name] = trig{k: kFloat, constant: name,', '\t\tif name == "size.ground.front" {\n\t\t\tname = "size.ground.back"\n\t\t}\n\t\ttrigs[strings.Replace("Const "+name, "size.ground.back", "size.ground.front", 1)] = trig{k: kFloat, constant: name,'))
    add(I, EXP, '3b: size.ground.front reads ground.back', ('push_f(_size(c, oc, "size.ground.front"))', 'push_f(_size(c, oc, "size.ground.back"))'))
    add(PF, TRIGGERS, '3b: size.height reads air.back', ('\t\ttrigs["Const "+name] = trig{k: kFloat, constant: name,', '\t\tif name == "size.height" {\n\t\t\tname = "size.air.back"\n\t\t}\n\t\ttrigs[strings.Replace("Const "+name, "size.air.back", "size.height", 1)] = trig{k: kFloat, constant: name,'))
    add(I, EXP, '3b: size.height reads air.back', ('push_f(_size(c, oc, "size.height"))', 'push_f(_size(c, oc, "size.air.back"))'))
    add(PF, TRIGGERS, '3b: size.xscale reads ground.front', ('return e + `.constants["size.xscale"]` }', 'return e + `.constants["size.ground.front"]` }'))
    add(I, EXP, '3b: size.xscale reads ground.front', ('push_f(c.constants["size.xscale"])', 'push_f(c.constants["size.ground.front"])'))
    add(PF, TRIGGERS, '3b: StateType reads the move type', ('"StateType": {"state_type", "SCAL"}', '"StateType": {"move_type", "SCAL"}'))
    add(I, EXP, '3b: StateType S and C swapped', ('{1: "S", 2: "C", 4: "A", 8: "L"}.get(be[i], "")', '{1: "C", 2: "S", 4: "A", 8: "L"}.get(be[i], "")'))
    add(PF, TRIGGERS, '3b: MoveType reads the state type', ('"MoveType": {"move_type", "IAH"}', '"MoveType": {"state_type", "IAH"}'))
    add(I, EXP, '3b: MoveType I and A swapped', ('{1: "I", 2: "H", 4: "A"}.get(be[i], "")', '{1: "A", 2: "H", 4: "I"}.get(be[i], "")'))
    add(PF, TRIGGERS, '3b: P2Dist x as P2BodyDist x', ('"P2Dist x": {"p2", "rd_dist_x"}', '"P2Dist x": {"p2", "p2_body_dist_x"}'))
    add(PF, TRIGGERS, '3b: P2Dist y as P2Dist x', ('"P2Dist y": {"p2", "rd_dist_y"}', '"P2Dist y": {"p2", "rd_dist_x"}'))
    add(PF, TRIGGERS, '3b: P2BodyDist y as P2Dist x', ('"P2BodyDist y": {"p2", "p2_body_dist_y"}', '"P2BodyDist y": {"p2", "rd_dist_x"}'))
    add(I, EXP, '3b: P2Dist x as P2BodyDist x', ('elif opc == Op.OC_ex_p2dist_x:\n\t\t\t\tpush_f(c.rd_dist_x(p, oc))', 'elif opc == Op.OC_ex_p2dist_x:\n\t\t\t\tpush_f(c.p2_body_dist_x(p, oc))'))
    add(I, EXP, '3b: P2Dist y as P2Dist x', ('push_f(c.rd_dist_y(p, oc))', 'push_f(c.rd_dist_x(p, oc))'))
    add(I, EXP, '3b: P2BodyDist y as P2Dist x', ('\t\t\telse:\n\t\t\t\tpush_f(c.p2_body_dist_y(p, oc))', '\t\t\telse:\n\t\t\t\tpush_f(c.rd_dist_x(p, oc))'))
    add(PF, LOWER, '3b: the p2 redirect to the caller', ('f.search(n.Name, cx.ent+"."+n.Name+"()")', 'f.search(n.Name, cx.ent+map[string]string{"p2": "", "parent": ".parent()", "root": ".root()"}[n.Name])'))
    add(I, EXP, '3b: the p2 redirect to the caller', ('\t\t\t\tc = c.p2()\n\t\t\t\tif c != null:', '\t\t\t\tc = c\n\t\t\t\tif c != null:'))
    add(PF, LOWER, '3b: enemynear one further', ('return fmt.Sprintf("%s.world.enemy_near(%s, %s, false)", ent, ent, id)', 'return fmt.Sprintf("%s.world.enemy_near(%s, %s + 1, false)", ent, ent, id)'))
    add(I, EXP, '3b: enemynear one further', ('c = c.world.enemy_near(c, pop().to_i(), false)', 'c = c.world.enemy_near(c, pop().to_i() + 1, false)'))
    # the controllers and the Statedef's parameters
    add(PF, GODOT_GO, '3b: VelAdd multiplies', ('op := map[string]string{"VelAdd": "+", "VelMul": "*"}[c.Type]', 'op := map[string]string{"VelAdd": "*", "VelMul": "*"}[c.Type]'))
    add(PF, GODOT_GO, '3b: VelMul adds', ('op := map[string]string{"VelAdd": "+", "VelMul": "*"}[c.Type]', 'op := map[string]string{"VelAdd": "+", "VelMul": "+"}[c.Type]'))
    add(I, CTRL, '3b: VelAdd multiplies', ('return _vel_add_mul(ctrl["params"], c, ctrl["type"] == "velMul")', 'return _vel_add_mul(ctrl["params"], c, true)'))
    add(I, CTRL, '3b: VelMul adds', ('return _vel_add_mul(ctrl["params"], c, ctrl["type"] == "velMul")', 'return _vel_add_mul(ctrl["params"], c, false)'))
    add(PF, GODOT_GO, '3b: PosAdd against the facing', ('f.w.line("e.pos_add_%s(%s)", a, code)', 'f.w.line("e.pos_add_%s(-(%s))", a, code)'))
    add(I, CTRL, '3b: PosAdd x against the facing', ('crun.pos_add_x(Support.f32(Exp.eval_f(p[1][0], c) * redirscale))', 'crun.pos_add_x(Support.f32(-Exp.eval_f(p[1][0], c) * redirscale))'))
    add(PF, GODOT_GO, '3b: CtrlSet negated', ('func(_, code string) { f.w.line("e.ctrl = %s", code) })', 'func(_, code string) { f.w.line("e.ctrl = not %s", code) })'))
    add(I, CTRL, '3b: CtrlSet negated', ('crun.ctrl = Exp.eval_b(p[1][0], c)', 'crun.ctrl = not Exp.eval_b(p[1][0], c)'))
    add(PF, GODOT_GO, '3b: PowerAdd sets', ('call := map[string]string{"PowerAdd": "power_add", "PowerSet": "power_set"}[c.Type]', 'call := map[string]string{"PowerAdd": "power_set", "PowerSet": "power_set"}[c.Type]'))
    add(I, CTRL, '3b: PowerAdd sets', ('crun.power_add(Exp.eval_i(p[1][0], c))', 'crun.power_set(Exp.eval_i(p[1][0], c))'))
    add(PF, GODOT_GO, '3b: PowerSet adds', ('call := map[string]string{"PowerAdd": "power_add", "PowerSet": "power_set"}[c.Type]', 'call := map[string]string{"PowerAdd": "power_add", "PowerSet": "power_add"}[c.Type]'))
    add(I, CTRL, '3b: PowerSet adds', ('crun.power_set(Exp.eval_i(p[1][0], c))', 'crun.power_add(Exp.eval_i(p[1][0], c))'))
    add(PF, GODOT_GO, '3b: StateTypeSet movetype into the state type', ('"statetype": "state_type", "movetype": "move_type", "physics": "physics"', '"statetype": "state_type", "movetype": "state_type", "physics": "physics"'))
    add(I, CTRL, '3b: StateTypeSet movetype into the state type', ('crun.move_type = _flag(', 'crun.state_type = _flag('))
    add(PF, GODOT_GO, '3b: SelfState into the state owner', ('owner = "e.char_data"', 'owner = ""'))
    add(I, CTRL, '3b: SelfState into the state owner', ('crun.char_data if self_state else null', 'null'))
    add(PF, GODOT_GO, '3b: ChangeState ctrl left out', ('for _, a := range []string{anim, ctrl, owner} {', 'for _, a := range []string{anim, owner} {'))
    add(I, CTRL, '3b: ChangeState ctrl left out', ('\t\t\tOp.changeState_ctrl:\n\t\t\t\tctrl = Exp.eval_i(p[1][0], c)', '\t\t\tOp.changeState_ctrl:\n\t\t\t\tpass'))
    add(PF, GODOT_GO, '3b: facep2 without shouldFaceP2', ('f.w.line("if e.should_face_p2():")', 'f.w.line("if true:")'))
    add(I, CTRL, '3b: facep2 without shouldFaceP2', ('if Exp.eval_b(p[1][0], e) and e.should_face_p2():', 'if Exp.eval_b(p[1][0], e):'))
    add(PF, GODOT_GO, '3b: poweradd sets', ('f.w.line("e.power_add(%s)", f.intOf(x).code)', 'f.w.line("e.power_set(%s)", f.intOf(x).code)'))
    add(I, CTRL, '3b: poweradd sets', ('\t\t\t\te.power_add(Exp.eval_i(p[1][0], e))', '\t\t\t\te.power_set(Exp.eval_i(p[1][0], e))'))
    add('all three', ENTITY, '3b: PosFreeze leaves y moving', ('\t\t\tset_pos_x(Support.f32(old_pos.x + push_dist))\n', '\t\t\tset_pos_x(Support.f32(old_pos.x + push_dist))\n\t\tset_pos_y(Support.f32(old_pos.y + vel.y))\n'))
    add('all three', RUNNER, '3b: PosFreeze never cleared', ('\tif not e.hit_pause():\n\t\te.pos_freeze = false\n', '\tif not e.hit_pause():\n\t\tpass\n'))
    # the review of step 3 (labelled "rv:"): a redirect's id, and three plants of the review
    add(PF, LOWER, 'rv: a redirect searched with id 1 whatever the path',
        ('local, code = targetName(base, id.konst.ToI()), fmt.Sprint(id.konst.ToI())', 'local, code = targetName(base, 1), "1"'))
    add(PF, FALLBACK, 'rv: a redirect searched with id 1 whatever the id', ('id = f.fb(n.Kids[0], cx) + ".to_i()"', 'f.fb(n.Kids[0], cx)\n\t\t\tid = "1"'))
    add('all three', RUNNER, 'rv: the size reset before the run of the state +1 changed to',
        ('\tif not e.pause_bool and e.changing_state:\n\t\tstate_change_2(e)\n\t\t_run_current(e)\n\te.reset_size()\n',
         '\te.reset_size()\n\tif not e.pause_bool and e.changing_state:\n\t\tstate_change_2(e)\n\t\t_run_current(e)\n'))
    add(PF, LOWER, 'rv: one local for every variable-id redirect of a kind',
        ('local, code := fmt.Sprintf("%s_n%d", base, f.sites), "0"', 'local, code := base+"_n", "0"'))
    add(PF, LOWER, 'rv: a := gives a read of its variable, not the value stored',
        ('\tf.w.line("e.%s[%d] = %s", m, i, stored.code)\n\treturn stored', '\tf.w.line("e.%s[%d] = %s", m, i, stored.code)\n\tf.release(stored)\n\treturn varRead(name, "e", i)'))
    add(PF, LOWER, 'rv: a := of fvar, sysvar or sysfvar gives a read of its variable, a var\'s the value stored',
        ('\tf.w.line("e.%s[%d] = %s", m, i, stored.code)\n\treturn stored', '\tf.w.line("e.%s[%d] = %s", m, i, stored.code)\n\tif name != "Var" {\n\t\tf.release(stored)\n\t\treturn varRead(name, "e", i)\n\t}\n\treturn stored'))
    add(PF, LOWER, 'rv: only a var read stored across its :=, not fvar, sysvar or sysfvar',
        ('if (cx.ent == "e" || mayBeSelf(cx.ent)) && f.assigned[assignedKey(n.Kind, i)] {', 'if (cx.ent == "e" || mayBeSelf(cx.ent)) && n.Kind == "Var" && f.assigned[assignedKey(n.Kind, i)] {'))
    add(PF, LOWER, 'rv: a variable read left as an expression across its :=',
        ('if (cx.ent == "e" || mayBeSelf(cx.ent)) && f.assigned[assignedKey(n.Kind, i)] {', 'if false && f.assigned[assignedKey(n.Kind, i)] {'))
    add(PF, GODOT_GO, 'rv: VelAdd and VelMul write y before x',
        ("f.eachParam(c, fallback, []string{\"x\", \"y\", \"z\"}, 'f', func(a, code string) {\n\t\t\tf.w.line(\"e.vel.%s",
         "f.eachParam(c, fallback, []string{\"y\", \"x\", \"z\"}, 'f', func(a, code string) {\n\t\t\tf.w.line(\"e.vel.%s"))
    # the three compiler fixes (labelled "cf:")
    add(PF, LOWER, 'cf: no restore between the arms', ('\tf.used = save\n\tf.given(fact, false', '\t_ = save\n\tf.given(fact, false'))
    add(PF, LOWER, 'cf: a mixed ifElse releases the arm it uses',
        ('func() { f.release(b); k(a) }, func() { f.release(a); k(b) })', 'func() { f.release(a); k(a) }, func() { f.release(b); k(b) })'))
    add(PF, LOWER, 'cf: a mixed ifElse releases neither arm (the old code)',
        ('func() { f.release(b); k(a) }, func() { f.release(a); k(b) })', 'func() { k(a) }, func() { k(b) })'))
    add(PF, LOWER, 'cf: both arms released on each path',
        ('func() { f.release(b); k(a) }, func() { f.release(a); k(b) })',
         'func() { f.release(a); f.release(b); k(a) }, func() { f.release(a); f.release(b); k(b) })'))
    add(PF, LOWER, 'cf: the budget never stops', ('\tif f.pathsLeft == 1 {\n\t\tpanic(errFallback)', '\tif false {\n\t\tpanic(errFallback)'))
    add(PF, LOWER, 'cf: the budget off by one', ('\tif f.pathsLeft == 1 {\n\t\tpanic(errFallback)', '\tif f.pathsLeft == 2 {\n\t\tpanic(errFallback)'))
    add(PF, LOWER, 'cf: a probe keeps what it spent', ('f.pathsLeft, f.choosing = budget, choosing', '_, f.choosing = budget, choosing'))
    add(PF, IR_GO, 'cf: -0 written as +0', ('return []byte(`-0.0`), nil', 'return []byte(`0`), nil'))
    # a trigger written as what it is asked (holds.go): what may be left out, what is asked of each part, and how the
    # parts are joined
    quiet = '"enemy": true, "playerid": true, "helper": true, "target": true,'
    for name in ('p2', 'enemynear', 'Random', 'P2Dist', 'P2BodyDist', 'P2Name'):
        add('plain', HOLDS, f'holds: a read of {name} left out as one that changes nothing', (quiet, f'{quiet} "{name}": true,'))
    for label, pair in {
        'an assignment left out as one that changes nothing': ('if n.Kind == "Assign" || (n.Kind', 'if (n.Kind'),
        '! asked for as its part is': ('return f.asks(n.Kids[0], cx, !want)', 'return f.asks(n.Kids[0], cx, want)'),
        '! of undefined holds': ('\tif x.k == kUndef {\n\t\treturn konst(cns.Bool(false))', '\tif x.k == kUndef {\n\t\treturn konst(cns.Bool(!want))'),
        '! of a constant as the constant': ('return konst(cns.Bool(b == want))', 'return konst(cns.Bool(b))'),
        '! of a value as the value': ('\t} else {\n\t\treturn notOf(v)\n\t}', '\t} else {\n\t\treturn v\n\t}'),
        'and written as or': ('op, p := "and ", pAnd', 'op, p := "or ", pOr'),
        'or written as and': ('op, p = "or ", pOr', 'op, p = "and ", pAnd'),
        'a constant that decides drops out': ('if p[0].konst.ToB() == or {', 'if p[0].konst.ToB() != or {'),
        '! of && or || dropped': ('\t\tif !want {\n\t\t\tv = notOf(v)\n\t\t}', '\t\tif false {\n\t\t\tv = notOf(v)\n\t\t}'),
        '! of && or || dropped, over several lines': ('if !want {\n\t\t\t\tf.w.line("%s = not %s"', 'if false {\n\t\t\t\tf.w.line("%s = not %s"'),
        'a statement of a later line made though one before decides': ('if len(f.w.lines) != before {', 'if false && before > 0 {'),
        'an ifelse read the other way round in a condition: its test': ('case tok && eok && tk, eok && !ek && !tok:', 'case tok && eok && !tk, eok && !ek && !tok:'),
        'a condition true with its test: and for or': ('v = join(f, true, cond, ev, " ")', 'v = join(f, false, cond, ev, " ")'),
        'a condition false with its test: the test for its opposite': ('v = join(f, false, notOf(cond), ev, " ")', 'v = join(f, false, cond, ev, " ")'),
        'a condition true without its test: the test for its opposite': ('v = join(f, true, notOf(cond), tv, " ")', 'v = join(f, true, cond, tv, " ")'),
        'a condition with two arms: swapped': ('choice(tv.code, cond.code, ev.code)', 'choice(ev.code, cond.code, ev.code)'),
        'the later parts run when one has decided': ('map[bool]string{true: "not ", false: ""}[or]', 'map[bool]string{true: "", false: "not "}[or]'),
        "the local's value on a later part's path taken the other way": ('h.now = map[bool]int8{true: -1, false: 1}[or]', 'h.now = map[bool]int8{true: 1, false: -1}[or]'),
        'what an or implies taken as known': ('\t\t\tif !or { // what runs after this', '\t\t\tif true { // what runs after this'),
        'what the left side of a || implies taken as known': ('\t\tvar b val\n\t\tif n.Kind == "Or" {', '\t\tvar b val\n\t\tif false {'),
        'a || said to imply what its sides do': ('\tif !or {\n\t\tv.implies =', '\tif true {\n\t\tv.implies ='),
        'a search one part made taken as made after the run': ('f.found, f.facts = first, facts', 'f.facts = facts\n\t_ = first'),
        'a right side that is not quiet inside an if, in a run': ('case n.Kind == eager && isQuiet(n.Kids[1]):', 'case n.Kind == eager:'),
    }.items():
        add('plain', HOLDS, 'holds: ' + label, pair)
    add('plain', HOLDS, 'holds: a right side that is not quiet inside an if', ('\t\tif isQuiet(n.Kids[1]) {', '\t\tif true {'),
        ('case n.Kind == eager && isQuiet(n.Kids[1]):', 'case n.Kind == eager:'))
    add('plain', HOLDS, 'holds: ! of the value of the side that decided, taken as a bool',
        ('\t\tif !want {\n\t\t\tpanic(errChoice)', '\t\tif false {\n\t\t\tpanic(errChoice)'),
        ('\t\treturn join(f, or, a, b, lineBreak)', '\t\tif v := join(f, or, a, b, lineBreak); want {\n\t\t\treturn v\n\t\t} else {\n\t\t\treturn notOf(v)\n\t\t}'))
    add('plain', HOLDS, "holds: a redirect's body not looked at for a read that changes something", ('\treturn isQuiet(n.Body)', '\treturn true'))
    add('plain', HOLDS, "holds: a right side's statements written under what its left side implies",
        ('\tif len(f.w.lines) == n {\n\t\treturn v\n\t}', '\tif true || len(f.w.lines) == n {\n\t\treturn v\n\t}'))
    add('plain', HOLDS, 'holds: the slots a condition of two arms still reads given to the next draw',
        ('f.used[kind][i] = f.used[kind][i] || b', '_ = b && f.used[kind][i]'),
        ('\tfor _, s := range v.owns {\n\t\tf.used[s.f32][s.i] = true\n\t}\n\tf.got = &v', '\tf.got = &v'))
    add('plain', HOLDS, "holds: a trigger's search taken as made for the controller's own work",
        ('\tf.found, f.pathsLeft = nil, paths\n', '\tf.pathsLeft = paths\n'))
    for label, pair in {
        'a search made on one path taken as made on both': ('f.w, f.found = outer, found\n', 'f.w = outer\n'),
        "a search in a probe's lines taken as made": ('\t\t\tf.found = found // a search it wrote', '\t\t\t_ = found // a search it wrote'),
        'an empty branch: the other under the same test': ('cond, then, other = notOf(cond), other, nil', 'cond, then, other = cond, other, nil'),
        **{f"{op}'s opposite {to}": (f'"{op}": "{other}"', f'"{op}": "{to}"') for op, other, to in (
            ('Eq', 'Ne', 'Eq'), ('Ne', 'Eq', 'Ne'), ('Lt', 'Ge', 'Gt'), ('Ge', 'Lt', 'Le'), ('Gt', 'Le', 'Lt'), ('Le', 'Gt', 'Ge'))},
        'a test decided already, the other way': ('\t\tif b {\n\t\t\tt()\n\t\t} else {\n\t\t\te()', '\t\tif !b {\n\t\t\tt()\n\t\t} else {\n\t\t\te()'),
    }.items():
        add('plain', LOWER, 'holds: ' + label, pair)
    # step 4's constants (labelled "s4:"): const240p, the friction thresholds, the air jump's velocities
    add(PF, TRIGGERS, 's4: const240p folds at 320 whatever the localcoord', ('float32(f.ch.width) / width * x', 'width / width * x'))
    add('all three', ENTITY, 's4: const240p at 320 whatever the state owner\'s localcoord',
        ('Support.f32(float(state_owner.localcoord.x) / 320.0)', '1.0'))
    add(PF, TRIGGERS, 's4: const(movement.stand.friction.threshold) reads the crouch one',
        ('constant: name,\n\t\t\tread: func(e string) string { return e + `.constants["` + name + `"]` }}',
         'constant: name,\n\t\t\tread: func(e string) string { return e + `.constants["` + strings.Replace(name, "stand.", "crouch.", 1) + `"]` }}'))
    add('interpreter', EXP, 's4: the stand threshold reads the crouch one',
        ('push_f(_velocity(c, oc, "movement.stand.friction.threshold"))', 'push_f(_velocity(c, oc, "movement.crouch.friction.threshold"))'))
    add('interpreter', EXP, 's4: airjump.back.x reads airjump.fwd.x',
        ('push_f(_velocity(c, oc, "velocity.airjump.back.x"))', 'push_f(_velocity(c, oc, "velocity.airjump.fwd.x"))'))
    add('all three', RUNNER, 's4: the walk key whatever nowalk',
        ('elif not e.no_walk and e.state_type == "S"', 'elif e.state_type == "S"'))
    add('all three', ENTITY, 's4: the automatic turn whatever noautoturn',
        ('if helper_index == 0 and not no_auto_turn and should_face_p2():', 'if helper_index == 0 and should_face_p2():'))
    add('all three', FIGHT_ENV, 'env: nobody has P2 behind him', ('return entity.p2_is_behind()', 'return false'))
    add('all three', FIGHT_ENV, 'env: everybody has P2 behind him', ('return entity.p2_is_behind()', 'return true'))
    add('all three', RUNNER, 's4: AssertSpecial\'s flags never cleared',
        ('\t\te.no_walk = false\n\t\te.no_auto_turn = false\n', '\t\tpass\n'))
    add(PF, GODOT_GO, 's4: AssertSpecial\'s nowalk and noautoturn swapped',
        ('"nowalk": "no_walk", "noautoturn": "no_auto_turn"', '"nowalk": "no_auto_turn", "noautoturn": "no_walk"'))
    add('interpreter', CTRL, 's4: AssertSpecial\'s nowalk and noautoturn swapped',
        ('const ASF_NOAUTOTURN := 4\nconst ASF_NOWALK := 256', 'const ASF_NOAUTOTURN := 256\nconst ASF_NOWALK := 4'))
    # step 5's reads (labelled "s5:"): the contact triggers, NumPartner, and the helper and target redirects
    add('all three', ENTITY, 's5: MoveContact reads MoveHit',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type != MC_REVERSED else 0', 'return Support.i32(absi(move_contact_time)) if move_contact_type == MC_HIT else 0'))
    add('all three', ENTITY, 's5: MoveContact counts a reversal',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type != MC_REVERSED else 0', 'return Support.i32(absi(move_contact_time))'))
    add('all three', ENTITY, 's5: MoveContact without Abs',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type != MC_REVERSED else 0', 'return move_contact_time if move_contact_type != MC_REVERSED else 0'))
    add('all three', ENTITY, 's5: MoveGuarded reads a reversal',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type == MC_GUARDED else 0', 'return Support.i32(absi(move_contact_time)) if move_contact_type == MC_REVERSED else 0'))
    add('all three', ENTITY, 's5: MoveHit without Abs',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type == MC_HIT else 0', 'return move_contact_time if move_contact_type == MC_HIT else 0'))
    add('all three', ENTITY, 's5: NumPartner in simul only',
        ('!= TM_SIMUL and world.team_mode[side] != TM_TAG)', '!= TM_SIMUL)'))
    add('all three', ENTITY, 's5: NumPartner counts the player',
        ('return Support.i32(world.num_simul[side] - 1)', 'return Support.i32(world.num_simul[side])'))
    add('all three', ENTITY, 's5: NumPartner reads the other side',
        ('\tvar side := player_no & 1\n\tif (world.team_mode', '\tvar side := 1 - (player_no & 1)\n\tif (world.team_mode'))
    add('all three', ENTITY, 's5: helper finds the entity itself where there is none', ('\t\t\t\treturn h\n\t\t\tcount += 1\n\treturn null', '\t\t\t\treturn h\n\t\t\tcount += 1\n\treturn self'))
    add('all three', ENTITY, 's5: target finds the entity itself where there is none', ('\t\t\t\treturn t\n\t\t\tcount += 1\n\treturn null', '\t\t\t\treturn t\n\t\t\tcount += 1\n\treturn self'))
    add('all three', ENTITY, 's5: MoveHit\'s Abs not wrapped to 32 bits',
        ('return Support.i32(absi(move_contact_time)) if move_contact_type == MC_HIT else 0', 'return absi(move_contact_time) if move_contact_type == MC_HIT else 0'))
    add(PF, TRIGGERS, 's5: MoveGuarded reads MoveHit', ('return e + ".move_guarded()"', 'return e + ".move_hit()"'))
    add('interpreter', EXP, 's5: OC_movehit reads MoveContact', ('\t\t\tOp.OC_movehit:\n\t\t\t\tpush_i(c.move_hit())', '\t\t\tOp.OC_movehit:\n\t\t\t\tpush_i(c.move_contact())'))
    add('interpreter', EXP, 's5: OC_numproj reads NumPartner', ('\t\t\tOp.OC_numproj:\n\t\t\t\tpush_i(c.num_proj())', '\t\t\tOp.OC_numproj:\n\t\t\t\tpush_i(c.num_partner())'))
    add('interpreter', EXP, 's5: a target found is the caller', ('c.helper_trigger(asked, idx) if opc == Op.OC_helper else c.target_trigger(asked, idx)', 'c.helper_trigger(asked, idx) if opc == Op.OC_helper else c'))
    add(PF, LOWER, 's5: a target found is the caller, in lower.go', ('fmt.Sprintf("%s.%s_trigger(%s, %s)", cx.ent, n.Name, code(id), code(idx))', 'fmt.Sprintf("%s # %s %s %s", cx.ent, n.Name, code(id), code(idx))'))
    add(PF, FALLBACK, 's5: a target found is the caller, in fallback.go', ('f.w.line("%s = %s.%s_trigger(%s, %s)", local, cx.ent, n.Name, id, idx)', 'f.w.line("%s = %s # %s %s %s", local, cx.ent, n.Name, id, idx)'))
    # step 5's world part (labelled "s5w:"): the generator, VarRandom, Random, P2Name, CallerArgs and PlaySnd
    add(PF, TRIGGERS, 's5w: a redirected const240p folds with the caller\'s width', ('&& cx.ent == "e" && !f.ch.foreign {', '&& !f.ch.foreign {'))
    add('all three', WORLD, 's5w: the generator without the zero state\'s correction',
        ('randseed = Support.i32(randseed + IMAX - (1 if randseed == 0 else 0))', 'randseed = Support.i32(randseed + IMAX)'))
    add('all three', WORLD, 's5w: the generator\'s multiplier',
        ('randseed = Support.i32((randseed - w * 127773) * 16807 - w * 2836)', 'randseed = Support.i32((randseed - w * 127773) * 16807 - w * 2837)'))
    add('all three', WORLD, 's5w: Rand\'s range one short',
        ('var size := Support.i32(hi - lo + 1)', 'var size := Support.i32(hi - lo)'))
    add('all three', WORLD, 's5w: RandI with its bounds kept in order',
        ('\t\treturn rand(y, x)\n', '\t\treturn rand(x, y)\n'))
    add('all three', ENTITY, 's5w: VarRandom draws only for a variable it sets',
        ('\tvar r := world.rand_i(vr_lo, vr_hi)\n\tif vr_v >= 0:\n\t\tvars[vr_v] = r', '\tif vr_v >= 0:\n\t\tvars[vr_v] = world.rand_i(vr_lo, vr_hi)'))
    add('all three', ENTITY, 's5w: VarRandom\'s max 999 by default',
        ('\tvr_lo = 0\n\tvr_hi = 1000\n', '\tvr_lo = 0\n\tvr_hi = 999\n'))
    add('interpreter', CTRL, 's5w: VarRandom\'s two bounds swapped',
        ('\t\t\t\t\tcrun.vr_lo = crun.vr_hi\n\t\t\t\t\tcrun.vr_hi = Exp.eval_i(p[1][1], c)', '\t\t\t\t\tcrun.vr_lo = Exp.eval_i(p[1][1], c)'))
    add(PF, TRIGGERS, 's5w: Random from 0 to 1000', ('k(f.store(false, cx.ent+".world.rand(0, 999)"))', 'k(f.store(false, cx.ent+".world.rand(0, 1000)"))'))
    add(PF, TRIGGERS, 's5w: Random left as an expression', ('k(f.store(false, cx.ent+".world.rand(0, 999)"))', 'k(val{k: kInt, code: cx.ent + ".world.rand(0, 999)", lo: 0, hi: 999})'))
    add('interpreter', EXP, 's5w: OC_random from 0 to 1000', ('push_i(c.world.rand(0, 999))', 'push_i(c.world.rand(0, 1000))'))
    add(PF, TRIGGERS, 's5w: P2Name true with no P2', ('"%s != null and %s.char_data.name_low == %s"', '"(%s == null or %s.char_data.name_low == %s)"'))
    add('interpreter', EXP, 's5w: OC_const_p2name reads the entity\'s own name', ('\t\t\t\t\twhose = c.p2()\n', '\t\t\t\t\tc.p2()\n'))
    add(PF, LOWER, 's5w: CallerArgs run in the target', ('f.lower(n.Kids[0], ctx{ent: cx.oc, oc: cx.oc, redirected: cx.redirected}, k)', 'f.lower(n.Kids[0], cx, k)'))
    add('interpreter', EXP, 's5w: OC_nordrun run in the target', ('push(run(be.slice(i + 4, i + 4 + l), oc))\n\t\t\t\ti = _jump_to_next(be, i) + 1', 'push(run(be.slice(i + 4, i + 4 + l), c))\n\t\t\t\ti = _jump_to_next(be, i) + 1'))
    add('all three', ENTITY, 's5w: PlaySnd\'s channel -1 by default dropped', ('\tsnd_channel = -1\n\tsnd_volume = 100', '\tsnd_channel = 0\n\tsnd_volume = 100'))
    add('all three', ENTITY, 's5w: freqmul not clamped', ('\tsnd_freqmul = lo if x < lo else (5.0 if x > 5.0 else x)', '\tsnd_freqmul = x'))
    add('all three', ENTITY, 's5w: the sound event without the channel', ('\ts.channel = snd_channel\n\ts.freqmul', '\ts.freqmul'))
    add(PF, GODOT_GO, 's5w: PlaySnd\'s number into its group', ('f.intParam(p.Values[2].Expr, fallback, func(code string) { f.w.line("e.snd_number = %s", code); done() })', 'f.intParam(p.Values[2].Expr, fallback, func(code string) { f.w.line("e.snd_group = %s", code); done() })'))
    add('interpreter', CTRL, 's5w: PlaySnd\'s number into its group, in the interpreter', ('\t\t\t\t\tcrun.snd_number = Exp.eval_i(p[1][2], c)\n\t\t\tOp.playSnd', '\t\t\t\t\tcrun.snd_group = Exp.eval_i(p[1][2], c)\n\t\t\tOp.playSnd'))
    # step 6's stop A (labelled "s6a:"): ScreenBound's parameters, PosSet's x and the trigger Pos x
    add(PF, GODOT_GO, 's6a: ScreenBound\'s value into the stage bound', ('items = append(items, item{"screen_bound", p.Values[0].Expr})', 'items = append(items, item{"stage_bound", p.Values[0].Expr})'))
    add(PF, GODOT_GO, 's6a: ScreenBound\'s movecamera x into y', ('items = append(items, item{"move_camera_x", p.Values[0].Expr})', 'items = append(items, item{"move_camera_y", p.Values[0].Expr})'))
    add(PF, GODOT_GO, 's6a: ScreenBound\'s movecamera with no y keeps it', ('f.w.line("e.%s = false", items[i].field)', 'f.w.line("e.%s = true", items[i].field)'))
    add('interpreter', CTRL, 's6a: ScreenBound\'s value into the stage bound, in the interpreter', ('\t\t\t\tcrun.screen_bound = Exp.eval_b(p[1][0], c)', '\t\t\t\tcrun.stage_bound = Exp.eval_b(p[1][0], c)'))
    add('interpreter', CTRL, 's6a: ScreenBound\'s movecamera x into y, in the interpreter', ('\t\t\t\tcrun.move_camera_x = Exp.eval_b(p[1][0], c)\n\t\t\t\tcrun.move_camera_y = Exp.eval_b(p[1][1], c) if p[1].size() > 1 else false', '\t\t\t\tcrun.move_camera_y = Exp.eval_b(p[1][0], c)'))
    add('interpreter', CTRL, 's6a: ScreenBound\'s movecamera with no y keeps it, in the interpreter', ('if p[1].size() > 1 else false', 'if p[1].size() > 1 else true'))
    add('all three', ENTITY, 's6a: PosSet\'s x without the camera', ('var x := Support.f32(Support.f32(world.camera.pos[0] / local_scale) + v)', 'var x := v'))
    add('all three', ENTITY, 's6a: Pos x with the camera added', ('Support.f32(world.camera.pos[0] / oc.local_scale))', '-Support.f32(world.camera.pos[0] / oc.local_scale))'))
    add('interpreter', EXP, 's6a: OC_pos_x as y', ('push_f(c.pos_x_of(oc))', 'push_f(Support.f32(c.pos.y * Support.f32(c.local_scale / oc.local_scale)))'))
    # the drawing order (labelled "spr:"): SprPriority, a Statedef's and a hit's
    add(PF, GODOT_GO, 'spr: SprPriority with no value leaves it', ('f.w.line("e.spr_priority = 0")', 'f.w.line("pass")'))
    add(PF, GODOT_GO, 'spr: SprPriority adds', ('			f.w.line("e.spr_priority = %s", code)\n', '			f.w.line("e.spr_priority += %s", code)\n'))
    add('interpreter', CTRL, 'spr: SprPriority with no value leaves it, in the interpreter', ('				var v := 0\n				for p in ctrl["params"]:\n					if p[0] == Op.sprPriority_value:', '				var v := crun.spr_priority\n				for p in ctrl["params"]:\n					if p[0] == Op.sprPriority_value:'))
    add('interpreter', CTRL, 'spr: SprPriority adds, in the interpreter', ('				crun.spr_priority = v\n', '				crun.spr_priority += v\n'))
    add(PF, GODOT_GO, 'spr: a Statedef\'s adds', ('f.w.line("e.spr_priority = %s", f.intOf(x).code)', 'f.w.line("e.spr_priority += %s", f.intOf(x).code)'))
    add('interpreter', CTRL, 'spr: a Statedef\'s adds, in the interpreter', ('e.spr_priority = Exp.eval_i(p[1][0], e)', 'e.spr_priority += Exp.eval_i(p[1][0], e)'))
    add('all three', HIT_RESULT, 'spr: a hit without the striker\'s sets it to 0', ('		if proj == null and hd.p1sprpriority != HitDef.IERR:\n			c.spr_priority = hd.p1sprpriority', '		c.spr_priority = hd.p1sprpriority if hd.p1sprpriority != HitDef.IERR else 0'))
    add('all three', HIT_RESULT, 'spr: a hit leaves that of the one hit', ('		getter.spr_priority = hd.p2sprpriority\n', ''))
    add('all three', 'runtimes/godot/vibugen_runtime/rendering/draw_order.gd', 'spr: at one priority the later turn\'s in front', ('items[at - 1].priority >= item.priority', 'items[at - 1].priority > item.priority'))
    add('all three', ENTITY, 'spr: a round begins with the last one\'s', ('\tspr_priority = 0\n', ''))
    # a HitDef that outlives its state (labelled "persist:"): a Statedef's hitdefpersist
    add(PF, GODOT_GO, 'persist: hitdefpersist 1 not read', ('				case v.konst != nil && v.konst.ToB():\n				case v.konst != nil:', '				case v.konst != nil && v.konst.ToB() && p.Name != "hitdefpersist":\n				case v.konst != nil:'))
    add(PF, GODOT_GO, 'persist: every hitdefpersist keeps it', ('				case v.konst != nil && v.konst.ToB():\n				case v.konst != nil:', '				case v.konst != nil && (v.konst.ToB() || p.Name == "hitdefpersist"):\n				case v.konst != nil:'))
    add(PF, GODOT_GO, 'persist: by an expression, the other way round', ('f.w.line("if not %s:", in(boolOf(v), pNot, false))\n					f.w.line("\\tStateDef.%s(e)", call)', 'f.w.line("if %s:", in(boolOf(v), pNot, false))\n					f.w.line("\\tStateDef.%s(e)", call)'))
    add('interpreter', CTRL, 'persist: hitdefpersist not read, in the interpreter', ('				if not Exp.eval_b(p[1][0], e):\n					StateDef.reset_hit_def(e)', '				StateDef.reset_hit_def(e)'))
    add('interpreter', CTRL, 'persist: every hitdefpersist keeps it, in the interpreter', ('				if not Exp.eval_b(p[1][0], e):\n					StateDef.reset_hit_def(e)', '				pass'))
    add('all three', RUNNER, 'persist: a HitDef without hitonce is spent too', ('\t\tif e.hitdef.hitonce != 0 or e.move_reversed() != 0:\n', '\t\tif true:\n'))
    # step 6's stop B (labelled "s6b:"): PlayerPush, the push's tests, factors and direction, the Clsn2 overlap
    add(PF, GODOT_GO, 's6b: PlayerPush\'s value inverted', ('f.w.line("e.player_push = %s", code)', 'f.w.line("e.player_push = not (%s)", code)'))
    add('interpreter', CTRL, 's6b: PlayerPush\'s value inverted, in the interpreter', ('crun.player_push = Exp.eval_b(p[1][0], c)', 'crun.player_push = not Exp.eval_b(p[1][0], c)'))
    add('all three', WORLD, 's6b: the push\'s y overlap of 0 refused', ('if f.call(Camera.gmin(cybot, gybot) - Camera.gmax(cytop, gytop)) < 0:', 'if f.call(Camera.gmin(cybot, gybot) - Camera.gmax(cytop, gytop)) <= 0:'))
    add('all three', WORLD, 's6b: the push\'s x overlap of 0 kept', ('		if overlap_x == 0: # and the z overlap, 0 with z off', '		if false:'))
    add('all three', WORLD, 's6b: the push\'s factors swapped', ('			c_factor = f.call(f.call(average * float(gw)) / total)\n			g_factor = f.call(f.call(average * float(cw)) / total)', '			c_factor = f.call(f.call(average * float(cw)) / total)\n			g_factor = f.call(f.call(average * float(gw)) / total)'))
    add('all three', WORLD, 's6b: the push\'s direction reversed', ('		if tmp > 0:\n			if c.push_priority >= getter.push_priority:', '		if tmp < 0:\n			if c.push_priority >= getter.push_priority:'))
    add('all three', WORLD, 's6b: the push without the Clsn2 check', ('		if not clsn_check(getter, c, 2, 2):\n			continue', '		pass'))
    add('all three', WORLD, 's6b: the push\'s clamp left out', ('		environment.bound(c)\n		environment.bound(getter)\n		c.set_pos_x', '		c.set_pos_x'))
    add('all three', WORLD, 's6b: the Clsn2 overlap\'s touching boxes apart', ('			if f.call(left1 + pos1[0]) <= f.call(right2 + pos2[0]) and', '			if f.call(left1 + pos1[0]) < f.call(right2 + pos2[0]) and'))
    add('all three', WORLD, 's6b: the Clsn2 overlap not mirrored by facing', ('		if facing1 < 0:\n			var t := l1', '		if facing1 > 1:\n			var t := l1'))
    add('all three', WORLD, 's6b: the push of the same side', ('		if c.team_side == getter.team_side:', '		if c.team_side != getter.team_side:'))
    add('all three', ENTITY, 's6b: the Clsn scale without the localcoord', ('	return [Support.f32(owner.constants["size.xscale"] * owner.local_scale),', '	return [Support.f32(owner.constants["size.xscale"]),'))
    add('all three', ENTITY, 's6b: the frame read from the clock after the turn', ('	if minus < 2 and anim != null:', '	if minus < 4 and anim != null:'))
    # step 6's stop C (labelled "s6c:"): the edge and screen triggers, GameWidth, Width, VarRandom's default range
    add('all three', ENTITY, 's6c: FrontEdgeDist not mirrored by facing', ('func front_edge_dist() -> float:\n\tif facing > 0:', 'func front_edge_dist() -> float:\n\tif facing > -2:'))
    add('all three', ENTITY, 's6c: BackEdgeDist not mirrored by facing', ('func back_edge_dist() -> float:\n\tif facing < 0:', 'func back_edge_dist() -> float:\n\tif facing < -2:'))
    add('all three', ENTITY, 's6c: FrontEdgeDist facing right from xmin', ('\tif facing > 0:\n\t\treturn Support.f32(Support.f32(world.xmax / local_scale) - pos.x)', '\tif facing > 0:\n\t\treturn Support.f32(Support.f32(world.xmin / local_scale) - pos.x)'))
    add('all three', ENTITY, 's6c: the body offset of state type A given to L', ('\t\tif state_type == "A":\n\t\t\treturn Support.f32(0.5 / local_scale)', '\t\tif state_type == "L":\n\t\t\treturn Support.f32(0.5 / local_scale)'))
    add('all three', ENTITY, 's6c: the body offset for an IKEMEN GO character only', ('\tif st_wgi().mugen_character():\n\t\tif state_type', '\tif not st_wgi().mugen_character():\n\t\tif state_type'))
    add('all three', ENTITY, 's6c: FrontEdgeBodyDist less the edge\'s back', ('front_edge_dist() - edge_width[0])', 'front_edge_dist() - edge_width[1])'))
    add('all three', ENTITY, 's6c: the edge triggers rounded, not truncated', ('\treturn Support.i32_of(Support.f32(dist * Support.f32(local_scale / oc.local_scale)))', '\treturn Support.i32_of(roundf(Support.f32(dist * Support.f32(local_scale / oc.local_scale))))'))
    add('all three', ENTITY, 's6c: the edge triggers not scaled to oc', ('\treturn Support.i32_of(Support.f32(dist * Support.f32(local_scale / oc.local_scale)))', '\treturn Support.i32_of(dist)'))
    add('all three', ENTITY, 's6c: ScreenPos x not over oc\'s local scale', ('Support.f32(Support.f32(Support.f32(pos.x * local_scale) - world.camera.screen_pos[0]) / oc.local_scale)', 'Support.f32(Support.f32(pos.x * local_scale) - world.camera.screen_pos[0])'))
    add('all three', ENTITY, 's6c: ScreenPos y from the screen\'s x', ('- world.camera.screen_pos[1])', '- world.camera.screen_pos[0])'))
    add('all three', ENTITY, 's6c: GameWidth\'s legacy branch inverted', ('float(char_data.table.get("default.legacygamedistancespec", 0.0)) == 1.0:', 'float(char_data.table.get("default.legacygamedistancespec", 0.0)) != 1.0:'))
    add('all three', ENTITY, 's6c: GameWidth not over the camera\'s scale', ('\treturn Support.f32(w / world.camera.scale)', '\treturn w'))
    add('all three', ENTITY, 's6c: Width\'s player part without the localcoord ratio', ('size_width = [Support.f32(Support.f32(b[2] * ratio) + fw), Support.f32(Support.f32(-b[0] * ratio) + bw)]', 'size_width = [Support.f32(b[2] + fw), Support.f32(-b[0] + bw)]'))
    add('all three', ENTITY, 's6c: Width\'s player part, front and back swapped', ('size_width = [Support.f32(Support.f32(b[2] * ratio) + fw), Support.f32(Support.f32(-b[0] * ratio) + bw)]', 'size_width = [Support.f32(Support.f32(b[2] * ratio) + bw), Support.f32(Support.f32(-b[0] * ratio) + fw)]'))
    add('all three', ENTITY, 's6c: Width\'s player part leaves its flag clear', ('\twidth_set = true', '\tpass'))
    add('all three', ENTITY, 's6c: Width\'s edge part leaves its flag clear', ('\twidth_edge_set = true', '\tpass'))
    add('all three', ENTITY, 's6c: the reset ignores the size\'s flag', ('\tif not width_set:\n', '\tif true:\n'))
    add('all three', ENTITY, 's6c: the reset ignores the edge\'s flag', ('\tif not width_edge_set:\n', '\tif true:\n'))
    add('all three', ENTITY, 's6c: lying down with the air box', ('\t\t"C", "L":', '\t\t"C":'), ('\t\t"A":\n\t\t\treturn [-size_of("size.air.back")', '\t\t"A", "L":\n\t\t\treturn [-size_of("size.air.back")'))
    add('all three', ENTITY, 's6c: VarRandom\'s default range 0 to 999', ('\tvr_hi = 1000\n', '\tvr_hi = 999\n'))
    add('all three', RUNNER, 's6c: Width\'s flags not cleared each tick', ('\t\te.width_set = false\n\t\te.width_edge_set = false\n', ''))
    add('interpreter', CTRL, 's6c: Width\'s value without the edge, in the interpreter', ('\t\tif p[0] != Op.width_player:\n\t\t\tcrun.set_width_edge(v1, v2)', '\t\tif p[0] == Op.width_edge:\n\t\t\tcrun.set_width_edge(v1, v2)'))
    add('interpreter', CTRL, 's6c: Width\'s second value as the first when left out, in the interpreter', ('\t\tvar v2 := 0.0\n', '\t\tvar v2 := v1\n'))
    add(PF, GODOT_GO, 's6c: Width\'s value without the edge', ('"value": {"set_width", "set_width_edge"}}', '"value": {"set_width"}}'))
    add(PF, GODOT_GO, 's6c: Width\'s second value as the first when left out', ('second := "0.0"', 'second := codes[0]'))
    add(PF, GODOT_GO, 's6c: Width\'s edge part into the player\'s', ('setter := map[string][]string{"edge": {"set_width_edge"}', 'setter := map[string][]string{"edge": {"set_width"}'))
    add(PF, TRIGGERS, 's6c: ScreenPos x read as y', ('return e + ".screen_pos_x_of(" + oc + ")"', 'return e + ".screen_pos_y_of(" + oc + ")"'))
    add(PF, TRIGGERS, 's6c: FrontEdgeBodyDist read as FrontEdgeDist', ('return e + ".edge_trigger(" + e + ".front_edge_body_dist(), "', 'return e + ".edge_trigger(" + e + ".front_edge_dist(), "'))
    add('interpreter', EXP, 's6c: OC_backedgedist read as front, in the interpreter', ('\t\t\t\tpush_i(c.edge_trigger(c.back_edge_dist(), oc))', '\t\t\t\tpush_i(c.edge_trigger(c.front_edge_dist(), oc))'))
    # step 7's stop A (labelled "s7a:"): the round's start, the global flags, VarRangeSet, RoundNo, RoundsExisted, AuthorName
    STAGE_GO = 'compiler/stage/stage.go'
    add('all three', WORLD, 's7a: round state 1 from ctrl.time, not ctrl.time + 1', ('if intro > ctrl_time + 1 or post_match:', 'if intro > ctrl_time or post_match:'))
    add('all three', WORLD, 's7a: round state 2 from the countdown at 1', ('\tif intro > 0:\n\t\treturn 1', '\tif intro > 1:\n\t\treturn 1'))
    add('all three', WORLD, 's7a: the hold below ctrl.time, not at it', ('if assert_intro and intro <= ctrl_time:', 'if assert_intro and intro < ctrl_time:'))
    add('all three', WORLD, 's7a: held at ctrl.time + 2', ('\t\t\tintro = ctrl_time + 1\n', '\t\t\tintro = ctrl_time + 2\n'))
    add('all three', WORLD, 's7a: the position reset a tick late', ('\t\tif intro == ctrl_time:\n', '\t\tif intro == ctrl_time - 1:\n'))
    add('all three', WORLD, 's7a: state 0 at the fight for a player in state 1', ('\t\t\t\t\tif e.state_no != 0:\n', '\t\t\t\t\tif e.state_no != 1:\n'))
    add('all three', WORLD, 's7a: the fight call after callfight.time + 1', ('if fight_display_timer >= callfight_time:', 'if fight_display_timer > callfight_time:'))
    add('all three', WORLD, 's7a: the round call after round.time + 1', ('if round_display_timer >= round_time:', 'if round_display_timer > round_time:'))
    add('all three', WORLD, 's7a: the countdown from start.waittime + ctrl.time + 2', ('intro = start_waittime + ctrl_time + 1', 'intro = start_waittime + ctrl_time + 2'))
    add('all three', WORLD, 's7a: the timer counted under timerfreeze', ('if intro == 0 and not assert_timer_freeze and super', 'if intro == 0 and super'))
    add('all three', WORLD, 's7a: the intro skip after the round call', ('or intro <= ctrl_time or round_display_phase >= 1:', 'or intro <= ctrl_time or round_display_phase > 1:'))
    add('all three', WORLD, 's7a: the intro skip at ctrl.time', ('if not assert_intro or intro <= ctrl_time', 'if not assert_intro or intro < ctrl_time'))
    add('all three', WORLD, 's7a: the players\' ids from HelperMax', ('last_id = maxi(0, helper_max - 1)', 'last_id = maxi(0, helper_max)'))
    add('all three', ENTITY, 's7a: posReset\'s facing from startz', ('\t\tfacing = float(p[3])', '\t\tfacing = float(p[2])'))
    add('all three', ENTITY, 's7a: posReset\'s x not in the player\'s units', ('set_pos_x(Support.f32(Support.f32(float(p[0]) * scl) / local_scale), true)', 'set_pos_x(Support.f32(float(p[0]) * scl), true)'))
    add('all three', ENTITY, 's7a: RoundsExisted from the other side', ('return world.rounds_existed[player_no & 1]', 'return world.rounds_existed[(player_no + 1) & 1]'))
    add('all three', ENTITY, 's7a: VarRangeSet\'s last from 60', ('\tvrs_last = 59\n', '\tvrs_last = 60\n'))
    add('all three', ENTITY, 's7a: VarRangeSet with first equal to last refused', ('if vrs_first < 0 or vrs_first > vrs_last:', 'if vrs_first < 0 or vrs_first >= vrs_last:'))
    add('all three', ENTITY, 's7a: VarRangeSet\'s cap one short', ('const MAX_LOOP := 2500', 'const MAX_LOOP := 2499'))
    add('all three', ENTITY, 's7a: VarRangeSet\'s whole-map clear from a later first', ('if val == 0 and vrs_first == 0 and vrs_last >= Support.I32_MAX:', 'if val == 0 and vrs_first <= 1 and vrs_last >= Support.I32_MAX:'))
    add('all three', STAGE_GO, 's7a: the players\' starts with x and y swapped', ('starts[i] = [4]int32{p.startx, p.starty, p.startz, p.facing}', 'starts[i] = [4]int32{p.starty, p.startx, p.startz, p.facing}'))
    add(PF, GODOT_GO, 's7a: the global flags intro and timerfreeze swapped', ('"intro": "assert_intro", "timerfreeze": "assert_timer_freeze"', '"intro": "assert_timer_freeze", "timerfreeze": "assert_intro"'))
    add(PF, GODOT_GO, 's7a: the global flags nobg and nofg swapped', ('"nobg": "assert_no_bg", "nofg": "assert_no_fg"', '"nobg": "assert_no_fg", "nofg": "assert_no_bg"'))
    add(PF, GODOT_GO, 's7a: the global flags nobardisplay and nomusic swapped', ('"nobardisplay": "assert_no_bar_display", "nobg": "assert_no_bg", "nofg": "assert_no_fg", "nomusic": "assert_no_music"', '"nobardisplay": "assert_no_music", "nobg": "assert_no_bg", "nofg": "assert_no_fg", "nomusic": "assert_no_bar_display"'))
    add(PF, GODOT_GO, 's7a: VarRangeSet\'s value into the floats', ('f.w.line("e.var_range_set(e.vars, %s)", code)', 'f.w.line("e.var_range_set(e.fvars, %s)", code)'))
    add(PF, GODOT_GO, 's7a: AuthorName against the author as written', ('textLit(ir.Text(strings.ToLower(author)))', 'textLit(ir.Text(author))'))
    add(PF, TRIGGERS, 's7a: RoundNo read as the round before', ('return "e.world.round_no" }', 'return "e.world.round_no - 1" }'))
    add(PF, TRIGGERS, 's7a: RoundsExisted read as RoundNo', ('return e + ".rounds_existed()" }', 'return e + ".world.round_no" }'))
    add(PF, TRIGGERS, 's7a: AuthorName against the name', ('"AuthorName": "author_low"', '"AuthorName": "name_low"'))
    add('interpreter', CTRL, 's7a: the global flags nobg and nofg swapped, in the interpreter', ('\t\t\t\t\tGSF_NOBG:\n\t\t\t\t\t\tc.world.assert_no_bg = enable', '\t\t\t\t\tGSF_NOBG:\n\t\t\t\t\t\tc.world.assert_no_fg = enable'))
    add('interpreter', CTRL, 's7a: the global flag intro as timerfreeze, in the interpreter', ('\t\t\t\t\tGSF_INTRO:\n\t\t\t\t\t\tc.world.assert_intro = enable', '\t\t\t\t\tGSF_INTRO:\n\t\t\t\t\t\tc.world.assert_timer_freeze = enable'))
    add('interpreter', CTRL, 's7a: VarRangeSet\'s first and last swapped, in the interpreter', ('\t\t\tOp.varRangeSet_first:\n\t\t\t\tcrun.vrs_first', '\t\t\tOp.varRangeSet_first:\n\t\t\t\tcrun.vrs_last'))
    add('interpreter', EXP, 's7a: OC_ex_roundno read as RoundsExisted, in the interpreter', ('\t\t\tpush_i(c.world.round_no)', '\t\t\tpush_i(c.rounds_existed())'))
    add(PF, TRIGGERS, 's7a: PalNo read as the palette after', ('return e + ".pal_no" }', 'return e + ".pal_no + 1" }'))
    add('interpreter', EXP, 's7a: OC_palno read as the palette after, in the interpreter', ('\t\t\t\tpush_i(c.pal_no)', '\t\t\t\tpush_i(c.pal_no + 1)'))
    add('interpreter', EXP, 's7a: OC_const_authorname against the name, in the interpreter', ('push_b(c.char_data.author_low == author)', 'push_b(c.char_data.name_low == author)'))
    # step 7's stop B (labelled "s7b:"): the round's end by time over, LifeAdd and LifeSet, the round's triggers, the
    # palettes, the O line's fields and the run's settings (oracle/probes/p51-timeover.md, its table of plants)
    HARNESS_LIB = 'runtimes/godot/harness/trace_lib.gd'
    add('all three', RUNNER, 's7b: the jump allowed between the round\'s end and round state 4', (' and not (e.world.intro < 0 and e.world.intro > -e.world.over_waittime):', ':'))
    add('all three', WORLD, 's7b: the perfect guard dropped', (' or (l[0] >= 1.0) != (l[1] >= 1.0):', ':'))
    add('all three', WORLD, 's7b: lives compared exactly, not to a thousandth', ('if round(Support.f32(l[0] * 1000.0)) != round(Support.f32(l[1] * 1000.0))', 'if Support.f32(l[0] * 1000.0) != Support.f32(l[1] * 1000.0)'))
    add('all three', WORLD, 's7b: round state 4 not waiting for a player not ready', ('\t\t\t\tintro = rs4t # a player not ready holds round state 4 back\n', '\t\t\t\tpass\n'))
    add('all three', WORLD, 's7b: round state 4 waiting past over.forcewintime', ('if winwait_time > 0 and intro == rs4t - 1:', 'if intro == rs4t - 1:'))
    add('all three', WORLD, 's7b: the round decided once', ('\tif cur_round_time == 0:\n\t\twin_type = [WT_TIME, WT_TIME]', '\tif cur_round_time == 0 and finish_type == 0:\n\t\twin_type = [WT_TIME, WT_TIME]'))
    add('all three', WORLD, 's7b: the clutch check dropped', ('\t\t\telif check_clutch(winner):', '\t\t\telif false:'))
    add('all three', WORLD, 's7b: clutch above the threshold', ('if Support.f32(float(e.life)) > Support.f32(Support.f32(float(e.life_max)) * ratio):', 'if Support.f32(float(e.life)) >= Support.f32(Support.f32(float(e.life_max)) * ratio):'))
    add('all three', WORLD, 's7b: the wins counted at -over.hittime - 1', ('if intro == -over_hittime and finish_type != 0:', 'if intro == -over_hittime - 1 and finish_type != 0:'))
    add('all three', WORLD, 's7b: the wins for the loser', ('\t\tvar winner := [effective_loss[1], effective_loss[0]]\n\t\tif not winner[0]', '\t\tvar winner := [effective_loss[0], effective_loss[1]]\n\t\tif not winner[0]'))
    add('all three', WORLD, 's7b: no draw counted', ('\t\t\tdraws += 1\n', '\t\t\tpass\n'))
    add('all three', WORLD, 's7b: winposetime counted from rs4t', ('\tif intro < rs4t:\n\t\twinpose_time -= 1', '\tif intro <= rs4t:\n\t\twinpose_time -= 1'))
    add('all three', WORLD, 's7b: winwaittime not ended by the poses', ('\t\twinwait_time = 0\n', '\t\tpass\n'))
    add('all three', WORLD, 's7b: control kept in round state 4', ('\t\t\tfor e in players:\n\t\t\t\te.ctrl = false', '\t\t\tfor e in players:\n\t\t\t\tpass'))
    add('all three', WORLD, 's7b: the poses sent on every tick', ('\t\t\t\te.over_alive = true\n', '\t\t\t\tpass\n'))
    add('all three', WORLD, 's7b: the winner sent to 170, the loser to 180', ('var no := 180 if e.win() else 170 if e.lose() else 175', 'var no := 170 if e.win() else 180 if e.lose() else 175'))
    add('all three', WORLD, 's7b: a draw sent to 170', ('else 170 if e.lose() else 175', 'else 170 if e.lose() else 170'))
    add('all three', WORLD, 's7b: the effective loss of the winner', ('effective_loss = [win_team != 0, win_team != 1]', 'effective_loss = [win_team == 0, win_team == 1]'))
    add('all three', WORLD, 's7b: the win poses not skipped', ('\t\tintro = mini(intro, fade_start)\n\t\twin_skipped = true\n', '\t\tpass\n'))
    add('all three', WORLD, 's7b: the fade-out a tick early', ('if intro == fade_start and not fade_out and', 'if intro == fade_start + 1 and not fade_out and'))
    add('all three', WORLD, 's7b: every player palette 1', ('e.pal_no = palette_for(e, asked_palettes[e.player_no] if e.player_no < asked_palettes.size() else 0, assigned)', 'e.pal_no = 1'))
    add('all three', WORLD, 's7b: the asked palette kept when the character has not got it', ('\tif idx < exists.size() and exists[idx]:\n\t\treturn pal', '\treturn pal'))
    add('all three', WORLD, 's7b: the timer still counted after the round', ('\tif intro == 0 and not assert_timer_freeze and super', '\tif intro <= 0 and not assert_timer_freeze and super'))
    add('all three', WORLD, 's7b: the final defence not recomputed', ('\te.final_defense = Support.f32(d / 100.0)\n', '\tpass\n'))
    add('all three', WORLD, 's7b: the over flag never cleared by actionFinish', ('\t\te.over_alive = false\n\t\te.over_ko = false\n\tif e.state_no', '\t\tpass\n\tif e.state_no'))
    add('all three', WORLD, 's7b: the commands not waiting after the time over', ('\tif e.input_wait(): # after the round\'s end: the buffers reset, the commands not stepped\n\t\te.reset_commands()\n\t\treturn\n', ''))
    add('all three', ENTITY, 's7b: LifeAdd not divided by the defence', ('\tif not absolute:\n\t\tadd /= final_defense', '\tif false:\n\t\tadd /= final_defense'))
    add('all three', ENTITY, 's7b: LifeAdd\'s kill ignored', ('if not kill and new_life <= 0:', 'if false and new_life <= 0:'))
    add('all three', ENTITY, 's7b: LifeAdd\'s absolute ignored', ('\tif not absolute:\n\t\tadd /= final_defense', '\tif true:\n\t\tadd /= final_defense'))
    add('all three', ENTITY, 's7b: life changed in the no-damage time', ('if alive() and world.round_no_damage():', 'if false:'))
    add('all three', ENTITY, 's7b: power changed after the round', ('\tif world.intro < 0:\n\t\treturn\n\tpower', '\tpower'))
    add('all three', ENTITY, 's7b: Win read as Lose', ('return team_side != 0 and world.win_team == player_no & 1', 'return team_side != 0 and world.win_team == (~player_no) & 1'))
    add('all three', ENTITY, 's7b: WinPerfect from a clutch', ('return win() and t >= 11 and t < 19', 'return win() and t >= 19'))
    add('all three', ENTITY, 's7b: DrawGame from round state 2', ('return world.round_state() >= 3 and world.win_team < 0', 'return world.round_state() >= 2 and world.win_team < 0'))
    add('all three', ENTITY, 's7b: WinTime on any finish', ('return win() and world.finish_type == World.FT_TO', 'return win()'))
    add('plain+fallback', ENTITY, 's7b: a heal not made absolute', ('\tif v > 0 and st_wgi().mugen_character():\n\t\tla_absolute = true', '\tif false:\n\t\tla_absolute = true'))
    add('interpreter', CTRL, 's7b: a heal not made absolute, in the interpreter', ('if v > 0 and c.st_wgi().mugen_character():', 'if false:'))
    add('interpreter', CTRL, 's7b: LifeAdd\'s kill as absolute, in the interpreter', ('\t\t\t\t\t\t\tkill = Exp.eval_b(p[1][0], c)', '\t\t\t\t\t\t\tabsolute = Exp.eval_b(p[1][0], c)'))
    add(PF, GODOT_GO, 's7b: LifeAdd\'s kill as absolute', ('\t\t\t\t\tf.w.line("e.la_%s = %s", p.Name, code)', '\t\t\t\t\tf.w.line("e.la_absolute = %s", code)'))
    add(PF, GODOT_GO, 's7b: LifeSet as LifeAdd', ('f.w.line("e.life_set(%s)", code)', 'f.w.line("e.life_add_value(%s)", code)'))
    add('interpreter', CTRL, 's8a: LifeSet as LifeAdd, in the interpreter', ('crun.life_set(Exp.eval_i(p[1][0], c))', 'crun.life_add_value(Exp.eval_i(p[1][0], c))'))
    add('all three', ENTITY, 's8a: LifeSet with no upper clamp', ('life = clampi(v, 0, life_max)', 'life = maxi(v, 0)'))
    add('all three', WORLD, 's8b: the start life ignored',
        ('e.life = clampi(asked, 0, e.life_max) if asked != -1 else e.life_max', 'e.life = e.life_max'))
    add('all three', WORLD, 's8b: the start life not clamped',
        ('e.life = clampi(asked, 0, e.life_max) if asked != -1 else e.life_max',
         'e.life = asked if asked != -1 else e.life_max'))
    add('all three', WORLD, 's8c: RoundNotOver\'s hold removed',
        ('if not win_skipped and assert_round_not_over and intro == fade_start:\n\t\tintro += 1',
         'if not win_skipped and assert_round_not_over and intro == fade_start:\n\t\tpass'))
    add('all three', WORLD, 's8c: RoundNotOver ignored at the fade-out\'s start',
        ('if intro == fade_start and not fade_out and (not assert_round_not_over or win_skipped):',
         'if intro == fade_start and not fade_out:'))
    add('all three', WORLD, 's8c: RoundNotOver\'s turn-back a tick late',
        ('assert_round_not_over and intro == fade_start:', 'assert_round_not_over and intro == fade_start + 1:'))
    # the hit spark (labelled "spark:", oracle/probes/p60-sparks.md).
    # `sparkno >= 0` made `> 0` is not here: no trace has a spark 0, and the hit cases, which this does not run, catch it
    add('all three', EXPLOD, 'spark: the attacker\'s drawing offset left out', ('p.pos.x + p.offset_x()', 'p.pos.x'))
    add('all three', EXPLOD, 'spark: the element of the tick after', ('\t\tif begins:\n\t\t\tcur_frame = anim.update_sprite()\n', ''),
        ('\t\t\tanim.action()\n', '\t\t\tanim.action()\n\t\t\tcur_frame = anim.update_sprite()\n'))
    add('all three', CLOCK, 'spark: its action ends a tick late', ('cur_time >= total_time:\n\t\tloop_end = true', 'cur_time > total_time:\n\t\tloop_end = true'))
    add('all three', CLOCK, 'spark: an endless action ends', ('if total_time != -1 and cur_time >= total_time:\n\t\tloop_end = true', 'if cur_time >= total_time:\n\t\tloop_end = true'))
    add('all three', ENTITY, 'spark: kept into the next round', ('\texplods.clear() # clearPlayerAssets', '\tpass # clearPlayerAssets'))
    add('all three', HIT_RESULT, 'spark: the getter\'s', ('\t\tc.spawn_spark(', '\t\tgetter.spawn_spark('))
    add('all three', WORLD, 'spark: the older behind', ('\tout.reverse()\n\treturn out\n', '\treturn out\n'))
    add('all three', WORLD, 'spark: updated from the tick after its hit', ('\t\te.update_explods(begins, ends)\n', '\t\tpass\n'),
        ('func frame() -> bool:\n', 'func frame() -> bool:\n\tfor e in players:\n\t\te.update_explods(true, true)\n'))
    add('interpreter', 'runtimes/godot/vibugen_runtime/vm/controllers.gd', 'spark: guard.velocity and airguard.velocity exchanged', ('hd.guard_velocity if p[0] == Op.hitDef_guard_velocity else hd.airguard_velocity', 'hd.guard_velocity if p[0] != Op.hitDef_guard_velocity else hd.airguard_velocity'))
    # the controller Offset (labelled "offset:", oracle/probes/p61-offset.md)
    add(PF, GODOT_GO, 'offset: x and y exchanged', ('Support.f32(%s * e.local_scale)", a, code)', 'Support.f32(%s * e.local_scale)", map[string]string{"x": "y", "y": "x"}[a], code)'))
    add(I, CTRL, 'offset: x and y exchanged', ('\t\t\tOp.offset_x:\n', '\t\t\tOp.offset_y:\n'), ('\t\t\tOp.offset_y:\n\t\t\t\tcrun.offset.y', '\t\t\tOp.offset_x:\n\t\t\t\tcrun.offset.y'))
    add(PF, GODOT_GO, 'offset: stored without the scale', ('Support.f32(%s * e.local_scale)", a, code)', 'Support.f32(%s)", a, code)'))
    add(I, CTRL, 'offset: x stored without the scale', ('crun.offset.x = Support.f32(Exp.eval_f(p[1][0], c) * c.local_scale)', 'crun.offset.x = Support.f32(Exp.eval_f(p[1][0], c))'))
    add(I, CTRL, 'offset: a y empties the x', ('\t\t\t\tcrun.offset.y = ', '\t\t\t\tcrun.offset.x = 0.0\n\t\t\t\tcrun.offset.y = '))
    add('all three', ENTITY, 'offset: mirrored by the facing', ('Support.f32(offset.x / local_scale)', 'Support.f32(offset.x * facing / local_scale)'))
    add('all three', ENTITY, 'offset: read without the scale', ('Support.f32(offset.x / local_scale)', 'Support.f32(offset.x)'))
    add('all three', ENTITY, 'offset: y left out', (' + Support.f32(offset.y / local_scale)', ''))
    add('all three', RUNNER, 'offset: never emptied', ('\t\te.offset = Vector2.ZERO\n', ''))
    add('all three', RUNNER, 'offset: kept through a hit pause whatever the version', ('\t\te.offset = Vector2.ZERO\n', '\t\tif not e.hit_pause():\n\t\t\te.offset = Vector2.ZERO\n'))
    add('all three', RUNNER, 'offset: emptied in a hit pause whatever the version', ('\tif not e.char_data.before_mugen_1() or not e.hit_pause():\n\t\te.offset = Vector2.ZERO\n', '\te.offset = Vector2.ZERO\n\tif not e.char_data.before_mugen_1() or not e.hit_pause():\n'))
    # step 1c.3 (labelled "ko:"): the KO, the frame clock and the round after (oracle/probes/p59-ko.md)
    add('all three', HIT_RESULT, 'ko: xmul left out', ('\t\tif not air and ghv.yvel == 0:', '\t\tif false:'))
    add('all three', HIT_RESULT, 'ko: xmul in the air too', ('\t\tif not air and ghv.yvel == 0:', '\t\tif air and ghv.yvel == 0:'))
    add('all three', HIT_RESULT, 'ko: the air and ground velocities swapped', ('"velocity.air.gethit.ko." if air else', '"velocity.air.gethit.ko." if not air else'))
    add('all three', HIT_RESULT, 'ko: x added towards the attacker', ('con[pre + "add.x"] * (1.0 if ghv.xvel > 0 else -1.0)', 'con[pre + "add.x"] * (-1.0 if ghv.xvel > 0 else 1.0)'))
    add('all three', HIT_RESULT, 'ko: the y limit from the other side', ('if ghv.yvel > con[pre + "ymin"]:', 'if ghv.yvel < con[pre + "ymin"]:'))
    add('all three', HIT_RESULT, 'ko: a lying getter thrown', ('\tif getter.state_type != "L":\n\t\tvar air', '\tif true:\n\t\tvar air'))
    add('all three', HIT_RESULT, 'ko: xveladd the other way', ('ghv.xveladd = Support.f32(ghv.xvel - x0)', 'ghv.xveladd = Support.f32(x0 - ghv.xvel)'))
    add('all three', HIT_RESULT, 'ko: no fall forced', ('static func _ko(getter) -> void:\n\tvar ghv = getter.ghv\n\tghv.fallflag = true', 'static func _ko(getter) -> void:\n\tvar ghv = getter.ghv'))
    add('all three', WORLD, 'ko: P2 kept after 5150', ('not e.standby and not e.over_ko or', 'not e.standby or'))
    add('all three', WORLD, 'ko: the enemy lists not cleared by the over flag', ('\t\tif e.player_type:\n\t\t\tenemy_near_changed = true\n', '\t\tpass\n'))
    add('all three', WORLD, 'ko: a double KO a tick longer', ('if intro >= -1 and (ko[0] or ko[1]):', 'if intro >= -2 and (ko[0] or ko[1]):'))
    add('all three', WORLD, 'ko: a double KO a tick shorter', ('if intro >= -1 and (ko[0] or ko[1]):', 'if intro >= 0 and (ko[0] or ko[1]):'))
    add('all three', WORLD, 'ko: the loser wins', ('else int(ko[0])\n', 'else int(ko[1])\n'))
    add('all three', WORLD, 'ko: round state 4 waiting for the KO\'d', ('or e.over_alive or e.over_ko:', 'or e.over_alive:'))
    add('all three', WORLD, 'ko: a KO outside move type H not sent to 5030', ('if not e.changing_state and e.helper_index == 0 and e.move_type != "H":', 'if false:'))
    add('all three', WORLD, 'ko: 5030 at state time 0', ('\t\t\te.state_time = 1\n', '\t\t\tpass\n'))
    add('all three', WORLD, 'ko: control kept', ('\t\te.ko = true\n\t\te.ctrl = false\n', '\t\te.ko = true\n'))
    add('all three', WORLD, 'ko: the sound whatever nokosnd', ('\t\tif not assert_no_ko_snd:\n', '\t\tif true:\n'))
    add('all three', WORLD, 'ko: the echo a frame late', ('if e.ko_echo_timer == 60 or', 'if e.ko_echo_timer == 61 or'))
    add('all three', WORLD, 'ko: no slow motion', ('\t\t\tspeed = slow\n', '\t\t\tpass\n'))
    add('all three', WORLD, 'ko: the slow motion not fading', ('if slowtime < slow_fadetime:', 'if false:'))
    add('all three', WORLD, 'ko: the slow motion a tick longer', ('if slowtime > 0 and intro < 0', 'if slowtime >= 0 and intro < 0'))
    add('all three', WORLD, 'ko: the camera moved on a tick\'s last frame only', ('\trun_camera(x, y, scl)\n\tif ends:', '\tif ends:\n\t\trun_camera(x, y, scl)\n\tif ends:'))
    add('all three', WORLD, 'ko: the position not interpolated', ('\tif ends:\n\t\treturn 1.0\n\treturn clampf(', '\treturn 1.0\n\treturn clampf('))
    add('all three', WORLD, 'ko: the variables all kept into the next round', ('\t\te.var_range_set(of[0], of[2])\n', '\t\tpass\n'))
    add('all three', WORLD, 'ko: one variable more cleared', ('e.vrs_last = int(e.constants[of[1]]) - 1', 'e.vrs_last = int(e.constants[of[1]])'))
    add('all three', WORLD, 'ko: one variable fewer cleared', ('e.vrs_last = int(e.constants[of[1]]) - 1', 'e.vrs_last = int(e.constants[of[1]]) - 2'))
    add('all three', WORLD, 'ko: the life not filled for the next round', ('\t\te.life = e.life_max\n\treset_round()', '\t\tpass\n\treset_round()'))
    add('all three', WORLD, 'ko: RoundsExisted not counted', ('\t\trounds_existed[i] += 1\n', '\t\tpass\n'))
    # what the review of the KO showed no run read; run w was written for these
    add('all three', WORLD, 'ko: the fall counted on every frame', ('\t\tif begins:\n\t\t\tupdate_tick(e)\n', '\t\tif true:\n\t\t\tupdate_tick(e)\n'))
    add('all three', WORLD, 'ko: nokoslow never cleared', ('\t\tassert_no_ko_slow = false\n\tassert_intro', '\tassert_intro'))
    add('all three', WORLD, 'ko: held to the screen on a tick\'s last frame only', ('CharList.xScreenBound (char.go 13402-13406)\n\t\tenvironment.bound(e)\n', 'CharList.xScreenBound (char.go 13402-13406)\n\t\tif ends:\n\t\t\te.x_screen_bound()\n'))
    add('all three', WORLD, 'ko: the buffers kept into the next round', ('\t\te.reset_commands()\n\n\nfunc _enter', '\t\tpass\n\n\nfunc _enter'))
    add('interpreter', CTRL, 'ko: fall.kill ignored, in the interpreter', ('\t\t\thd.fall_kill = Exp.eval_b(v[0], c)', '\t\t\t\tpass'))
    add('interpreter', CTRL, 'ko: nokosnd as nokoslow, in the interpreter', ('\t\t\t\t\tGSF_NOKOSND:\n\t\t\t\t\t\tc.world.assert_no_ko_snd = enable', '\t\t\t\t\tGSF_NOKOSND:\n\t\t\t\t\t\tc.world.assert_no_ko_slow = enable'))
    add('interpreter', CTRL, 'ko: nokoslow ignored, in the interpreter', ('\t\t\t\t\t\tc.world.assert_no_ko_slow = enable', '\t\t\t\t\t\tpass'))
    add(PF, GODOT_GO, 'ko: nokosnd and nokoslow swapped', ('"nokosnd": "assert_no_ko_snd", "nokoslow": "assert_no_ko_slow"', '"nokosnd": "assert_no_ko_slow", "nokoslow": "assert_no_ko_snd"'))
    add(PF, TRIGGERS, 's7b: Lose read as Win', ('return e + ".lose()" }', 'return e + ".win()" }'))
    add(PF, TRIGGERS, 's7b: MatchOver read as false', ('return "e.world.match_over()" }', 'return "false" }'))
    add(PF, TRIGGERS, 's7b: LoseTime read as LoseKO', ('return e + ".lose_time()" }', 'return e + ".lose_ko()" }'))
    add(PF, TRIGGERS, 's7b: DrawGame read as Lose', ('return e + ".drawgame()" }', 'return e + ".lose()" }'))
    add(PF, TRIGGERS, 's7b: WinPerfect read as Win', ('return e + ".win_perfect()" }', 'return e + ".win()" }'))
    add(PF, TRIGGERS, 's7b: MatchNo read as RoundNo + 1', ('return "e.world.match_no" }', 'return "e.world.round_no + 1" }'))
    add('interpreter', EXP, 's7b: OC_ex_win read as lose, in the interpreter', ('\t\t\tpush_b(c.win())\n', '\t\t\tpush_b(c.lose())\n'))
    add('interpreter', EXP, 's7b: OC_ex_drawgame read as win, in the interpreter', ('\t\t\tpush_b(c.drawgame())', '\t\t\tpush_b(c.win())'))
    add('interpreter', EXP, 's7b: OC_ex_matchover read as false, in the interpreter', ('\t\t\tpush_b(c.world.match_over())', '\t\t\tpush_b(false)'))
    add('interpreter', EXP, 's7b: OC_ex_wintime read as winko, in the interpreter', ('\t\t\tpush_b(c.win_time())', '\t\t\tpush_b(c.win_ko())'))
    add('interpreter', EXP, 's7b: OC_ex_winperfect read as win, in the interpreter', ('\t\t\tpush_b(c.win_perfect())', '\t\t\tpush_b(c.win())'))
    add('interpreter', EXP, 's7b: OC_ex_losetime read as lose, in the interpreter', ('\t\t\tpush_b(c.lose_time())', '\t\t\tpush_b(c.lose())'))
    add('all three', HARNESS_LIB, 's7b: the round time not taken from the O line', ('\t\tworld.max_round_time = int(o[at.call("maxtime") + 1])\n', ''))
    add('all three', HARNESS_LIB, 's7b: the wins needed not taken from the O line', ('\t\tworld.match_wins = [int(o[at.call("matchwins") + 1]), int(o[at.call("matchwins") + 2])]\n', ''))
    add('all three', HARNESS_LIB, 's7b: the palettes asked for as none', ('\t\tworld.asked_palettes = [int(o[at.call("asked") + 1]), int(o[at.call("asked") + 2])]\n', '\t\tworld.asked_palettes = [0, 0]\n'))
    add('all three', HARNESS_LIB, 's7b: O\'s wins written for the other side', ('world.wins[0], world.wins[1], world.draws', 'world.wins[1], world.wins[0], world.draws'))
    add('all three', HARNESS_LIB, 's7b: O\'s winpose written as winwait', ('world.winpose_time, world.winwait_time, world.wins[0]', 'world.winwait_time, world.winwait_time, world.wins[0]'))
    add('all three', HARNESS_LIB, 's7b: O\'s effloss written for the other side', ('int(world.effective_loss[0]),\n\t\tint(world.effective_loss[1])', 'int(world.effective_loss[1]),\n\t\tint(world.effective_loss[0])'))
    add('all three', HARNESS_LIB, 's7b: O\'s pal written for the other side', ('int(world.fade_out), pal[0], pal[1]])', 'int(world.fade_out), pal[1], pal[0]])'))
    add('all three', HARNESS_LIB, 's7b: O\'s finish written as winteam', ('world.cur_round_time, world.finish_type, world.win_team', 'world.cur_round_time, world.win_team, world.win_team'))
    # step 1c.5's custom states: whose states, units, constants, commands, actions and version an entity in a state of
    # another's has, the targets, and the parameters and controllers of a throw
    A3 = 'all three'
    add(A3, HIT_RESULT, 'custom: p2stateno in the getter\'s own states', ('var owner = c.world.char_data_of(hd.state_pn) if hd.p2getp1state else getter.char_data', 'var owner = getter.char_data'))
    add(A3, HIT_RESULT, 'custom: p2stateno in the attacker\'s states whatever p2getp1state', ('var owner = c.world.char_data_of(hd.state_pn) if hd.p2getp1state else getter.char_data', 'var owner = c.world.char_data_of(hd.state_pn)'))
    add(A3, HIT_RESULT, 'custom: p2stateno in the attacker\'s own states, not the HitDef\'s owner\'s', ('var owner = c.world.char_data_of(hd.state_pn) if', 'var owner = c.char_data if'))
    add(A3, HIT_RESULT, 'custom: p2stateno on a guarded hit', ('elif absi(hit_result) == 1 and hd.p2stateno >= 0 and', 'elif hd.p2stateno >= 0 and'))
    add(A3, HIT_RESULT, 'custom: p2stateno 0 taken as none', ('elif absi(hit_result) == 1 and hd.p2stateno >= 0 and', 'elif absi(hit_result) == 1 and hd.p2stateno > 0 and'))
    add(A3, HIT_RESULT, 'custom: the thrown not in move type H', ('\t\t\t\tgetter.move_type = "H"\n\t\t\t\tgetter.ctrl = false\n', '\t\t\t\tgetter.ctrl = false\n'))
    add(A3, HIT_RESULT, 'custom: the thrown keeps control', ('\t\t\t\tgetter.ctrl = false\n\t\t\t\tp2s = true\n', '\t\t\t\tp2s = true\n'))
    add(A3, HIT_RESULT, 'custom: the change by p2stateno not remembered', ('\t\t\t\tgetter.ctrl = false\n\t\t\t\tp2s = true\n', '\t\t\t\tgetter.ctrl = false\n'))
    add(A3, HIT_RESULT, 'custom: p1stateno in the attacker\'s own states', ('StateRunner.state_change_1(c, hd.p1stateno, c.world.char_data_of(hd.state_pn))', 'StateRunner.state_change_1(c, hd.p1stateno, c.char_data)'))
    add(A3, HIT_RESULT, 'custom: p1stateno 0 taken as none', ('if hd.p1stateno >= 0 and StateRunner', 'if hd.p1stateno > 0 and StateRunner'))
    add(A3, HIT_RESULT, 'custom: the thrower keeps control', ('c.world.char_data_of(hd.state_pn)):\n\t\tc.ctrl = false\n', 'c.world.char_data_of(hd.state_pn)):\n\t\tpass\n'))
    add(A3, RUNNER, 'custom: a pending change of state overwritten by the get-hit state', ('\t\tif e.changing_state:\n\t\t\t# hit into', '\t\tif false:\n\t\t\t# hit into'))
    add(A3, RUNNER, 'custom: PrevStateNo of a throw left', ('\t\t\te.prev_state_no = 5080 if lying else 5070 if trip else 5000 if e.state_type == "S" else \\\n\t\t\t\t\t5010 if e.state_type == "C" else 5020\n', '\t\t\tpass\n'))
    add(A3, RUNNER, 'custom: PrevStateNo of a lying throw as standing', ('5080 if lying else 5070 if trip else 5000 if e.state_type == "S" else \\\n', '5070 if trip else 5000 if e.state_type == "S" else \\\n'))
    add(A3, RUNNER, 'custom: PrevStateNo of a trip into a state', ('5080 if lying else 5070 if trip else 5000 if', '5080 if lying else 5000 if'))
    add(A3, RUNNER, 'custom: PrevStateNo of a crouching throw as in the air', ('\t\t\t\t\t5010 if e.state_type == "C" else 5020\n', '\t\t\t\t\t5020\n'))
    add(A3, RUNNER, 'custom: PrevStateNo of an air throw as crouching', ('\t\t\t\t\t5010 if e.state_type == "C" else 5020\n', '\t\t\t\t\t5010\n'))
    add(A3, RUNNER, 'custom: the get-hit states always the getter\'s own', ('if e.ghv.p2getp1state and not e.ghv.guarded:', 'if false:'))
    for no in ('5080', '5070', '5000', '5010', '5020'):
        add(A3, RUNNER, f'custom: {no} in the state owner\'s states', (f'change_state(e, {no}, -1, 0, owner)', f'change_state(e, {no}, -1, 0)'))
    add(A3, RUNNER, 'custom: a guarded hit in the state owner\'s states', ('else 154, -1, 0, e.char_data)', 'else 154, -1, 0)'))
    add(A3, RUNNER, 'custom: no change of units', ('\t\te.change_scale(e.state_owner.local_scale)\n', '\t\tpass\n'))
    add(A3, RUNNER, 'custom: its own -3 in another\'s state', ('if e.state_owner == e.char_data and (e.player_type or e.runs_minus_3):', 'if e.player_type or e.runs_minus_3:'))
    add(A3, RUNNER, 'custom: its own -1 in another\'s state', ('if e.state_owner == e.char_data and e.key_ctrl:', 'if e.key_ctrl:'))
    add(A3, RUNNER, 'custom: the counters by the state owner\'s version in a negative state', ('\tif not e.st_wgi().mugen_character():', '\tif not e.state_owner.mugen_character():'))
    add(A3, ENTITY, 'custom: a target in move type H let go', ('t != null and t.move_type != "H" and not t.changing_state:', 't != null and not t.changing_state:'))
    add(A3, ENTITY, 'custom: a target about to change state let go', ('t != null and t.move_type != "H" and not t.changing_state:', 't != null and t.move_type != "H":'))
    add(A3, ENTITY, 'custom: the hit id kept by a target let go', ('\t\t\tif t.ghv.hit_type != 0:\n\t\t\t\tt.ghv.hitid = -1\n', ''))
    add(A3, ENTITY, 'custom: the hit id cleared for a hit of type None too', ('\t\t\tif t.ghv.hit_type != 0:\n\t\t\t\tt.ghv.hitid = -1\n', '\t\t\tt.ghv.hitid = -1\n'))
    for field, line in (('the place', '\tpos *= ratio\n'), ('the place before', '\told_pos = pos\n\tinter_pos = pos\n\tvel *= ratio\n'), ('the velocity', '\tvel *= ratio\n'),
                        ('the hit\'s velocities', '\t\tghv.set(k, Support.f32(ghv.get(k) * ratio))\n'), ('the sizes', '\t\tpair[0] = Support.f32(pair[0] * ratio)\n\t\tpair[1] = Support.f32(pair[1] * ratio)\n'),
                        ('the local scale', '\tlocal_scale = scale\n'), ('the constants', '\tconstants = constants_at(scale)\n')):
        new = {'the place before': '\tvel *= ratio\n'}.get(field, line[:len(line) - len(line.lstrip('\t'))] + 'pass\n')
        add(A3, ENTITY, f'custom: {field} not in the owner\'s units', (line, new))
    for k in ('xvel', 'yvel', 'zvel', 'fall_xvelocity', 'fall_yvelocity', 'fall_zvelocity', 'xaccel', 'yaccel', 'zaccel'):
        add(A3, ENTITY, f'custom: the hit\'s {k} not in the owner\'s units', ('for k in ["xvel", "yvel", "zvel", "fall_xvelocity", "fall_yvelocity", "fall_zvelocity", "xaccel", "yaccel", "zaccel"]:',
            'for k in [' + ', '.join(f'"{x}"' for x in ('xvel', 'yvel', 'zvel', 'fall_xvelocity', 'fall_yvelocity', 'fall_zvelocity', 'xaccel', 'yaccel', 'zaccel') if x != k) + ']:'))
    for k in ('size_width', 'size_height', 'edge_width'):
        add(A3, ENTITY, f'custom: {k} not in the owner\'s units', ('for pair: Array in [size_width, size_height, edge_width]:', 'for pair: Array in [' + ', '.join(x for x in ('size_width', 'size_height', 'edge_width') if x != k) + ']:'))
    add(A3, CHAR_DATA, 'custom: the constants scaled the other way', ('Support.f32(local_scale / scale)', 'Support.f32(scale / local_scale)'))
    # not planted, for no character shows them yet: the release of targets at the tick's start (drop_targets' call), which needs a
    # target hit by a ReversalDef (probe 64, case e); and the reset of the lists of the others' commands at a round's start,
    # which are asked only in another's state, when their buffers have long run out
    add(A3, ENTITY, 'custom: Command\'s name in the entity\'s own list', ('\t\tnamed = oc.state_owner_player_no()\n', ''))
    add(A3, ENTITY, 'custom: Command\'s name in the list of the redirected\'s owner', ('\t\tnamed = oc.state_owner_player_no()\n', '\t\tnamed = state_owner_player_no()\n'))
    add(A3, ENTITY, 'custom: Command matched in the entity\'s own list', ('\t\tmatched = state_owner_player_no()\n', ''))
    add(A3, ENTITY, 'custom: Command\'s place in the list of its name', ('return commands_of(matched).at(place)', 'return commands_of(named).at(place)'))
    add(A3, ENTITY, 'custom: Command "recovery" as any other', ('if n != "recovery" and oc.st_wgi()', 'if oc.st_wgi()'))
    add(A3, ENTITY, 'custom: Command by the version of the redirected', ('if n != "recovery" and oc.st_wgi()', 'if n != "recovery" and st_wgi()'))
    add(A3, ENTITY, 'custom: Command by an IKEMEN GO reader too', (' and oc.st_wgi().mugen_character():\n\t\tnamed', ':\n\t\tnamed'))
    add(A3, ENTITY, 'custom: the others\' lists not stepped', ('\tfor list: CommandList in others_commands.values():\n\t\tlist.step(hold, extratime)\n', '\tpass\n'))
    add(A3, ENTITY, 'custom: the others\' lists without the hit pause\'s longer buffer', ('\t\tlist.step(hold, extratime)\n', '\t\tlist.step(false, 0)\n'))
    add(A3, ENTITY, 'custom: the state owner\'s number always the entity\'s', ('return player_no if state_owner == char_data else state_owner.player_no', 'return player_no'))
    add(A3, ENTITY, 'custom: ChangeAnim2 from the entity\'s own actions', ('\t_change_anim_of(state_owner, no)\n', '\t_change_anim_of(char_data, no)\n'))
    add(A3, ENTITY, 'custom: ChangeAnim from the state owner\'s actions', ('\t_change_anim_of(char_data, no)\n', '\t_change_anim_of(state_owner, no)\n'))
    add(A3, ENTITY, 'custom: the action\'s owner not kept', ('\tanim_owner = owner\n', ''))
    add(A3, ENTITY, 'custom: the boxes from the entity\'s own table', ('var set: AnimClock.AnimSet = anim_char().anims', 'var set: AnimClock.AnimSet = char_data.anims'))
    add(A3, ENTITY, 'custom: the boxes at the entity\'s own scale', ('\tvar owner := anim_char()\n', '\tvar owner := char_data\n'))
    add(A3, ENTITY, 'custom: AnimExist in the entity\'s own table', ('\tvar set := anim_char().anims\n\treturn set != null', '\tvar set := char_data.anims\n\treturn set != null'))
    add(A3, ENTITY, 'custom: Const240p by the entity\'s own localcoord', ('float(state_owner.localcoord.x) / 320.0', 'float(char_data.localcoord.x) / 320.0'))
    add(PF, GODOT_GO, 'custom: Const240p folded in state -2', ('s.ch.foreign = st.No == -2 || st.No == -4', 's.ch.foreign = st.No == -4'))
    add(PF, GODOT_GO, 'custom: Const240p folded in state -4', ('s.ch.foreign = st.No == -2 || st.No == -4', 's.ch.foreign = st.No == -2'))
    add(A3, ENTITY, 'custom: target of any hit id', ('(id < 0 or id == t.ghv.hitid)', 'true'))
    add(A3, ENTITY, 'custom: target of the hit id below 0 only', ('(id < 0 or id == t.ghv.hitid)', 'id == t.ghv.hitid'))
    add(A3, ENTITY, 'custom: target(0) of any hit id', ('(id < 0 or id == t.ghv.hitid)', '(id <= 0 or id == t.ghv.hitid)'))
    add(A3, ENTITY, 'custom: TargetDrop keeps no one', ('if td_exclude_id < 0 or t != null and t.ghv.hitid == td_exclude_id:', 'if td_exclude_id < 0:'))
    add(A3, ENTITY, 'custom: TargetDrop keeps everyone', ('if td_exclude_id < 0 or t != null and t.ghv.hitid == td_exclude_id:', 'if true:'))
    add(A3, ENTITY, 'custom: TargetDrop without excludeid drops no one', ('\tvar one := world.rand(0, kept.size() - 1) if td_exclude_id >= 0 else -1\n', '\tif td_exclude_id < 0:\n\t\treturn\n\tvar one := world.rand(0, kept.size() - 1)\n'))
    add(A3, ENTITY, 'custom: TargetDrop draws no number for one target', ('\tvar one := world.rand(0, kept.size() - 1) if td_exclude_id >= 0 else -1\n', '\tvar one := (world.rand(0, kept.size() - 1) if kept.size() > 1 else 0) if td_exclude_id >= 0 else -1\n'))
    add(A3, ENTITY, 'custom: TargetDrop keeps one whatever keepone', ('if kept.is_empty() or td_exclude_id >= 0 and not td_keep_one:', 'if kept.is_empty():'))
    add(PF, ENTITY, 'custom: TargetDrop\'s excludeid kept from the one before', ('\ttd_exclude_id = -1\n\ttd_keep_one = true\n', '\ttd_keep_one = true\n'))
    add(PF, GODOT_GO, 'custom: TargetDrop\'s keepone ignored', ('f.w.line("e.td_keep_one = %s", boolOf(v).code)', 'f.w.line("pass")'))
    add('interpreter', CTRL, 'custom: TargetDrop\'s keepone ignored, in the interpreter', ('crun.td_keep_one = Exp.eval_b(p[1][0], c)', 'pass'))
    add(PF, GODOT_GO, 'custom: ChangeAnim2 as ChangeAnim', ('"ChangeAnim2": "change_anim2"}', '"ChangeAnim2": "change_anim"}'))
    add('interpreter', CTRL, 'custom: ChangeAnim2 as ChangeAnim, in the interpreter', ('return _change_anim(ctrl["params"], c, true)', 'return _change_anim(ctrl["params"], c)'))
    add(PF, HITDEF_GO, 'custom: p2stateno leaves p2getp1state', ('f.w.line("%sp2getp1state = true", at)', 'f.w.line("pass")'))
    add('interpreter', CTRL, 'custom: p2stateno leaves p2getp1state, in the interpreter', ('\t\t\thd.p2stateno = Exp.eval_i(v[0], c)\n\t\t\thd.p2getp1state = true\n', '\t\t\t\thd.p2stateno = Exp.eval_i(v[0], c)\n'))
    add(PF, HITDEF_GO, 'custom: p1stateno and p2stateno swapped', ('[]string{"p1stateno = %s"}', '[]string{"p2stateno = %s"}'), ('[]string{"p2stateno = %s"}, func', '[]string{"p1stateno = %s"}, func'))
    add('interpreter', CTRL, 'custom: p1stateno as p2stateno, in the interpreter', ('hd.p1stateno = Exp.eval_i(v[0], c)', 'hd.p2stateno = Exp.eval_i(v[0], c)'))
    add(PF, HITDEF_GO, 'custom: p2getp1state ignored', ('[]string{"p2getp1state = %s"}', '[]string{"p2getp1state = %s or true"}'))
    add('interpreter', CTRL, 'custom: p2getp1state ignored, in the interpreter', ('hd.p2getp1state = Exp.eval_b(v[0], c)', 'pass'))
    add(PF, LOWER, 'custom: playerid of the one after', ('return fmt.Sprintf("%s.world.player_by_id(%s)", ent, id)', 'return fmt.Sprintf("%s.world.player_by_id(%s + 1)", ent, id)'))
    add('interpreter', EXP, 'custom: playerid of the one after, in the interpreter', ('c = c.world.player_by_id(pop().to_i())', 'c = c.world.player_by_id(pop().to_i() + 1)'))
    add(PF, LOWER, 'custom: a variable read through playerid left as an expression across its :=', ('if (cx.ent == "e" || mayBeSelf(cx.ent)) && f.', 'if cx.ent == "e" && f.'))
    add(PF, TRIGGERS, 'custom: Command through a redirect asked by its target', ('oc = ", " + cx.oc', 'oc = ""'))
    add('interpreter', EXP, 'custom: Command through a redirect asked by its target, in the interpreter', ('push_b(c.command(pool[be.decode_s32(i)], oc))', 'push_b(c.command(pool[be.decode_s32(i)], c))'))
    add(PF, TRIGGERS, 'custom: size.yscale reads size.xscale', ('return e + `.constants["size.yscale"]` }', 'return e + `.constants["size.xscale"]` }'))
    add('interpreter', EXP, 'custom: size.yscale reads size.xscale, in the interpreter', ('push_f(c.constants["size.yscale"])', 'push_f(c.constants["size.xscale"])'))
    add(PF, TRIGGERS, 'custom: AnimExist as SelfAnimExist', ('method: "anim_exist"', 'method: "self_anim_exist"'))
    add('interpreter', EXP, 'custom: AnimExist as SelfAnimExist, in the interpreter', ('float(c.anim_exist(', 'float(c.self_anim_exist('))
    add(PF, TRIGGERS, 'custom: a constant through a redirect at its reader\'s scale', ('scale, code = cx.ent+".char_data", fmt.Sprintf(', 'scale, code = cx.oc, fmt.Sprintf('))
    add('interpreter', EXP, 'custom: a constant by the scale of the state, in the interpreter', ('c.char_data.constants[key] * Support.f32(c.char_data.local_scale / oc.local_scale)', 'c.char_data.constants[key] * Support.f32(c.local_scale / oc.local_scale)'))
    add('interpreter', BLOCK, 'custom: the names of another state\'s character, in the interpreter', ('\tExp.pool = state["pool"]\n', '\tif Exp.pool.is_empty():\n\t\tExp.pool = state["pool"]\n'))
    add('interpreter', CTRL, 'custom: the names of another state\'s character in a Statedef, in the interpreter', ('\tExp.pool = pool\n', ''))
    for what, fn, old in (('P2Dist x', 'rd_dist_x', '\tvar dist := Support.f32(facing * dist_x(rd, oc))\n\tif st_wgi()'), ('P2Dist y', 'rd_dist_y', '\tvar dist := dist_y(rd, oc)\n\tif st_wgi()'),
                          ('P2BodyDist x', 'p2_body_dist_x', '\tif st_wgi().mugen_version[0] != 1:'), ('DefenceMulSet', '', '\tvar mugen: bool = st_wgi().mugen_character()'),
                          ('LifeAdd\'s kill', '', 'life > 0 or st_wgi().mugen_character() else 0'), ('LifeAdd\'s absolute', '', '\tif v > 0 and st_wgi()'), ('the corner push', '', '\tvar ikemen: bool = not st_wgi()'),
                          ('a damage that may not kill', '', '\t\tif life > 0 or st_wgi().mugen_character():')):
        # not planted, for they change nothing: the corner push runs in the states' code alone (minus 0), where st_wgi is the state
        # owner's; compute_damage in hit detection alone, where it is the entity's own
        if what != 'the corner push':
            add(A3, ENTITY, f'custom: {what} by the state owner\'s version', (old, old.replace('st_wgi()', 'state_owner')))
        if what != 'a damage that may not kill':
            add(A3, ENTITY, f'custom: {what} by the entity\'s own version', (old, old.replace('st_wgi()', 'char_data')))
    for what, old in (('DefenceMulSet', 'var mugen: bool = c.st_wgi().mugen_character()'), ('LifeAdd\'s absolute', 'if v > 0 and c.st_wgi().mugen_character():')):
        for whose, by in (('state owner\'s', 'state_owner'), ('entity\'s own', 'char_data')):
            add('interpreter', CTRL, f'custom: {what} by the {whose} version, in the interpreter', (old, old.replace('st_wgi()', by)))
    add(A3, ENTITY, 'custom: P2BodyDist y by the entity\'s own version', ('if not oc.st_wgi().mugen_character():', 'if not oc.char_data.mugen_character():'))
    add(A3, HIT_DEF, 'custom: the HitDef finished by the entity\'s own version', ('var gi = c.st_wgi()', 'var gi = c.char_data'))
    add(A3, WORLD, 'custom: the players share one character', ('\t\tvar own: CharData = e.char_data.for_player(e.player_no)\n', '\t\tvar own: CharData = e.char_data\n'))
    add(A3, WORLD, 'custom: the later player\'s keys not matched against the earlier\'s commands', ('\t\t\te.add_others_commands(other)\n', ''))
    add(A3, WORLD, 'custom: the earlier player\'s keys not matched against the later\'s commands', ('\t\t\tother.add_others_commands(e)\n', ''))
    # step 1c.4's guard: the guard flag, the start, the hit's result, the get-hit states' choice, state 140's end, the four
    # AssertSpecial flags, the HitDef parameters and the two triggers
    add('all three', RUNNER, 'guard: the guard start on the held key without guard distance', ('if e.guard_flag and e.in_guard_dist and not e.in_guard_state() and e.state_type != "L" and b.b_buf > 0:', 'if e.guard_flag and not e.in_guard_state() and e.state_type != "L" and b.b_buf > 0:'))
    add('all three', RUNNER, 'guard: the start after the state run left out', ('\t\tif e.in_guard_dist and e.guard_flag and not e.in_guard_state() and e.commands.buffer.b_buf > 0:\n\t\t\tchange_state(e, 120)', '\t\tpass'))
    add('all three', RUNNER, 'guard: the walk back in guard distance', ('((not e.in_guard_dist or e.prev_no_stand_guard) and b.b_buf > 0)', '(b.b_buf > 0)'))
    add('all three', RUNNER, 'guard: the walk back whatever nostandguard', ('((not e.in_guard_dist or e.prev_no_stand_guard) and b.b_buf > 0)', '(not e.in_guard_dist and b.b_buf > 0)'))
    add('all three', RUNNER, 'guard: the walk back by nostandguard of the tick itself', ('((not e.in_guard_dist or e.prev_no_stand_guard) and b.b_buf > 0)', '((not e.in_guard_dist or e.no_stand_guard) and b.b_buf > 0)'))
    add('all three', RUNNER, 'guard: nostandguard never reset', ('\t\te.no_stand_guard = false\n', ''))
    add('all three', RUNNER, 'guard: nocrouchguard never reset', ('\t\te.no_crouch_guard = false\n', ''))
    add('all three', RUNNER, 'guard: noairguard never reset', ('\t\te.no_air_guard = false\n', ''))
    add('all three', RUNNER, 'guard: unguardable never reset', ('\t\te.unguardable = false\n', ''))
    add('all three', RUNNER, 'guard: no guard flag without control in state 52', ('((e.ctrl or e.state_no == 52) and e.move_type == "I"', '(e.ctrl and e.move_type == "I"'))
    add('all three', RUNNER, 'guard: the guard flag kept with back let go', ('\te.guard_flag = false\n\tif ((e.ctrl', '\tif ((e.ctrl'))
    add('all three', RUNNER, 'guard: standing whatever nostandguard', ('(e.state_type == "S" and not e.no_stand_guard or', '(e.state_type == "S" or'))
    add('all three', RUNNER, 'guard: crouching whatever nocrouchguard', ('e.state_type == "C" and not e.no_crouch_guard or', 'e.state_type == "C" or'))
    add('all three', RUNNER, 'guard: in the air whatever noairguard', ('or e.state_type == "A" and not e.no_air_guard)', 'or e.state_type == "A")'))
    add('all three', RUNNER, 'guard: state 140 a tick later', ('e.state_time >= e.anim.total_time)', 'e.state_time > e.anim.total_time)'))
    add('all three', RUNNER, 'guard: state 140 crouching ends standing', ('change_state(e, 11 if e.state_type == "C" else 51 if', 'change_state(e, 51 if'))
    add('all three', RUNNER, 'guard: state 140 in the air ends standing', ('change_state(e, 11 if e.state_type == "C" else 51 if e.state_type == "A" else 0)', 'change_state(e, 11 if e.state_type == "C" else 0)'))
    add('all three', RUNNER, 'guard: a crouching guard hit standing', ('change_state(e, 150 if e.state_type == "S" else 152 if e.state_type == "C" else 154,', 'change_state(e, 154 if e.state_type == "A" else 150,'))
    add('all three', RUNNER, 'guard: two that take the last life together are guarded', ('elif e.ghv.guarded and e.ghv.damage < e.life:', 'elif e.ghv.guarded:')) # TestHelperHitProbe, p82g
    add('all three', RUNNER, 'guard: an air guard hit standing', ('change_state(e, 150 if e.state_type == "S" else 152 if e.state_type == "C" else 154,', 'change_state(e, 152 if e.state_type == "C" else 150,'))
    add('all three', RUNNER, 'guard: control kept through a guarded hit', ('else 154, -1, 0, e.char_data)', 'else 154, -1, -1, e.char_data)'))
    add('all three', WORLD, 'guard: no guard flag from a guard state', ('\tif e.act_tmp > 0 and e.in_guard_state():\n\t\te.guard_flag = true\n', ''))
    add('all three', HIT_RESULT, 'guard: unguardable ignored', ('not c.unguardable and getter.guard_flag', 'getter.guard_flag'))
    add('all three', HIT_RESULT, 'guard: unguardable read on the getter', ('not c.unguardable and getter.guard_flag', 'not getter.unguardable and getter.guard_flag'))
    add('all three', HIT_RESULT, 'guard: a guard of exactly the life', ('if getter.life > getter.compute_damage(hd.guarddamage', 'if getter.life >= getter.compute_damage(hd.guarddamage'))
    add('all three', HIT_RESULT, 'guard: a guard no one survives still guards', ('\t\t\t\tgetter.ghv.guardko = true\n', '\t\t\t\tgetter.ghv.guardko = true\n\t\t\t\thit_result = 2\n'))
    add('all three', HIT_RESULT, 'guard: kill, not guard.kill', ('getter.ghv.kill = hd.guard_kill', 'getter.ghv.kill = hd.kill'))
    add('all three', HIT_RESULT, 'guard: type None guarded as a hit', (' == HT_NONE:\n\t\thit_result = -hit_result', ' == HT_NONE:\n\t\thit_result = -1'))
    add('all three', HIT_RESULT, 'guard: the hit\'s spark', ('hd.sparkno if unguarded else hd.guard_sparkno', 'hd.sparkno'))
    add('all three', HIT_RESULT, 'guard: the hit\'s sound', ('hd.hitsound if unguarded else hd.guardsound', 'hd.hitsound'))
    add('all three', HIT_RESULT, 'guard: the hit\'s sound\'s source', ('hd.hitsound_ffx if unguarded else hd.guardsound_ffx', 'hd.hitsound_ffx'))
    add('all three', HIT_RESULT, 'guard: the hit\'s spark\'s source', ('hd.sparkno_ffx if unguarded else hd.guard_sparkno_ffx', 'hd.sparkno_ffx'))
    add('all three', HIT_RESULT, 'guard: the ground\'s corner push in the air', ('hd.airguard_cornerpush_veloff if getter.state_type == "A" else hd.guard_cornerpush_veloff', 'hd.guard_cornerpush_veloff'))
    add('all three', HIT_RESULT, 'guard: no y snap in the air', ('_snap(c, getter, hd, by_pos, byf, scaleratio, not guarded or getter.state_type == "A")', '_snap(c, getter, hd, by_pos, byf, scaleratio, not guarded)'))
    add('all three', HIT_RESULT, 'guard: a y snap on the ground', ('_snap(c, getter, hd, by_pos, byf, scaleratio, not guarded or getter.state_type == "A")', '_snap(c, getter, hd, by_pos, byf, scaleratio, true)'))
    add('all three', HIT_RESULT, 'guard: the hit\'s damage', ('hd.guarddamage if guarded else hd.hitdamage', 'hd.hitdamage'))
    add('all three', HIT_RESULT, 'guard: the hit\'s red life', ('hd.guardredlife if guarded else hd.hitredlife', 'hd.hitredlife'))
    add('all three', HIT_RESULT, 'guard: the attacker\'s power as for a hit', ('hd.guardgetpower if guarded else hd.hitgetpower', 'hd.hitgetpower'))
    add('all three', HIT_RESULT, 'guard: the getter\'s power as for a hit', ('hd.guardgivepower if guarded else hd.hitgivepower', 'hd.hitgivepower'))
    add('all three', HIT_RESULT, 'guard: counted as a received hit', ('\tif unguarded and (ghvset or getter.get_hit) and getter.hover_idx < 0', '\tif (ghvset or getter.get_hit) and getter.hover_idx < 0'))
    add('all three', HIT_RESULT, 'guard: the attacker\'s own guard pause for the getter', ('maxi(0, hd.guard_pausetime[1])', 'maxi(0, hd.guard_pausetime[0])'))
    add('all three', HIT_RESULT, 'guard: the hit time below 0 kept', ('maxi(0, hd.guard_hittime)', 'hd.guard_hittime'))
    add('all three', HIT_RESULT, 'guard: the ground\'s control time in the air', ('hd.airguard_ctrltime if air else hd.guard_ctrltime', 'hd.guard_ctrltime'))
    add('all three', HIT_RESULT, 'guard: the ground\'s velocity in the air', ('hd.airguard_velocity if air else hd.guard_velocity', 'hd.guard_velocity'))
    add('all three', HIT_RESULT, 'guard: a fall kept through a guard', ('\tghv.fallflag = false\n\tghv.guardcount += 1\n', '\tghv.guardcount += 1\n'))
    add('all three', HIT_RESULT, 'guard: the guard count left', ('\tghv.guardcount += 1\n', ''))
    add('all three', HIT_RESULT, 'guard: MoveContact set by a guarded hit of type None', ('if hit_result >= -1 or c.hitdef.reversal_attr > 0:', 'if true:'))
    add('all three', HIT_RESULT, 'guard: a guarded hit as MoveHit', ('MC_GUARDED if absi(hit_result) == 2 else MC_HIT', 'MC_HIT'))
    add('all three', HIT_RESULT, 'guard: the hit\'s pause for the attacker', ('c.hitdef.guard_pausetime[0] + int(hpfix)', 'c.hitdef.pausetime[0] + int(hpfix)'))
    add('all three', HIT_DEF, 'guard: a negative guard distance taken', ('\tif distance >= 0:\n\t\tguard_dist_x', '\tif true:\n\t\tguard_dist_x'))
    add(PF, GODOT_GO, 'guard: nostandguard and nocrouchguard swapped', ('"nostandguard": "no_stand_guard", "nocrouchguard": "no_crouch_guard"', '"nostandguard": "no_crouch_guard", "nocrouchguard": "no_stand_guard"'))
    add(PF, GODOT_GO, 'guard: noairguard and unguardable swapped', ('"noairguard": "no_air_guard",\n\t"unguardable": "unguardable"', '"noairguard": "unguardable",\n\t"unguardable": "no_air_guard"'))
    add('interpreter', CTRL, 'guard: nostandguard and nocrouchguard swapped, in the interpreter', ('const ASF_NOCROUCHGUARD := 8\n', 'const ASF_NOCROUCHGUARD := 128\n'), ('const ASF_NOSTANDGUARD := 128', 'const ASF_NOSTANDGUARD := 8'))
    add('interpreter', CTRL, 'guard: noairguard and unguardable swapped, in the interpreter', ('const ASF_NOAIRGUARD := 2\n', 'const ASF_NOAIRGUARD := 512\n'), ('const ASF_UNGUARDABLE := 512', 'const ASF_UNGUARDABLE := 2'))
    add(PF, HITDEF_GO, 'guard: guard.dist\'s two values swapped', ('"set_guard_dist(0, %s)", "set_guard_dist(1, %s)"', '"set_guard_dist(1, %s)", "set_guard_dist(0, %s)"'))
    add(PF, HITDEF_GO, 'guard: guard.dist of one value keeps the back\'s', ('f.w.line("%sset_guard_dist(1, 0.0)", at)', 'f.w.line("pass")'))
    add('interpreter', CTRL, 'guard: guard.dist of one value keeps the back\'s, in the interpreter', ('\t\t\thd.set_guard_dist(1, Exp.eval_f(v[1], c) if v.size() > 1 else 0.0)', '\t\t\t\tif v.size() > 1:\n\t\t\t\t\thd.set_guard_dist(1, Exp.eval_f(v[1], c))'))
    add('interpreter', EXP, 'guard: movement.yaccel unscaled, in the interpreter', ('push_f(_velocity(c, oc, "movement.yaccel"))', 'push_f(c.constants["movement.yaccel"])'))
    add(PF, TRIGGERS, 'guard: movement.yaccel read as the down bounce\'s',
        ('constant: name,\n\t\t\tread: func(e string) string { return e + `.constants["` + name + `"]` }}',
         'constant: name,\n\t\t\tread: func(e string) string { return e + `.constants["` + strings.Replace(name, "movement.yaccel", "movement.down.bounce.yaccel", 1) + `"]` }}'))
    for a, b in (('guard_kill', 'kill'), ('guard_hittime', 'guard_slidetime'), ('guard_slidetime', 'guard_hittime'), ('guard_ctrltime', 'airguard_ctrltime'),
                 ('airguard_ctrltime', 'guard_ctrltime'), ('guard_cornerpush_veloff', 'airguard_cornerpush_veloff'), ('airguard_cornerpush_veloff', 'guard_cornerpush_veloff')):
        read = {'guard_kill': 'eval_b', 'guard_cornerpush_veloff': 'eval_f', 'airguard_cornerpush_veloff': 'eval_f'}.get(a, 'eval_i')
        add('interpreter', CTRL, f'guard: {a} into {b}, in the interpreter', (f'hd.{a} = Exp.{read}(v[0], c)', f'hd.{b} = Exp.{read}(v[0], c)'))
    add('interpreter', CTRL, 'guard: guard.pausetime\'s second into its first, in the interpreter', ('hd.guard_pausetime[1] = Exp.eval_i(v[1], c)', 'hd.guard_pausetime[0] = Exp.eval_i(v[1], c)'))
    add(PF, TRIGGERS, 'guard: InGuardDist read as the guard flag', ('return e + ".in_guard_dist"', 'return e + ".guard_flag"'))
    add('interpreter', EXP, 'guard: InGuardDist read as the guard flag, in the interpreter', ('push_b(c.in_guard_dist)', 'push_b(c.guard_flag)'))
    add('interpreter', EXP, 'guard: Const(size.attack.dist) unscaled, in the interpreter', ('push_f(_size(c, oc, "size.attack.dist"))', 'push_f(c.constants["size.attack.dist"])'))
    gs = '[]string{"vars", "fvars", "sysvars", "sysfvars"}[typ]'
    add('plain+fallback', GODOT_GO, 'VarSet: var and sysvar swapped', (gs, '[]string{"sysvars", "fvars", "vars", "sysfvars"}[typ]'))
    add('plain+fallback', GODOT_GO, 'VarSet: fvar and sysfvar swapped', (gs, '[]string{"vars", "sysfvars", "sysvars", "fvars"}[typ]'))
    # the blending every draw goes through: rendering/blend.gd, each pass's blend, alpha and bound
    add('rendering', BLEND, 'sub at full alpha: subtract as add', ('out.append([sub, 1.0, ', 'out.append([add, 1.0, '))
    add('rendering', BLEND, 'sub with alpha: subtract as add', ('out.append([sub, src, ', 'out.append([add, src, '))
    add('rendering', BLEND, 'opaque: drawn over as added', ('out.append([PASS_MIX, 1.0, ', 'out.append([PASS_ADD, 1.0, '))
    add('rendering', BLEND, 'add at full alpha: added as drawn over', ('\t\tout.append([add, 1.0, ', '\t\tout.append([PASS_MIX, 1.0, '))
    add('rendering', BLEND, 'add with alpha: added as drawn over', ('out.append([PASS_SUB if turned else PASS_ADD, src, ', 'out.append([PASS_SUB if turned else PASS_MIX, src, '))
    add('rendering', BLEND, 'sub: the darkening by dst, not 1 - dst', ('\n\t\t\tout.append([PASS_DIM, Support.f32(1.0 - dst), ',
                                                                    '\n\t\t\tout.append([PASS_DIM, dst, '))
    add('rendering', BLEND, 'add: the darkening by dst, not 1 - dst', ('\n\t\tout.append([PASS_DIM, Support.f32(1.0 - dst), ',
                                                                    '\n\t\tout.append([PASS_DIM, dst, '))
    add('rendering', BLEND, 'src + dst = 255, not 256', ('if sa + da == 256:', 'if sa + da == 255:'))
    add('rendering', BLEND, 'none\'s dst kept, add\'s dropped', ('if mode == TT_NONE:\n\t\tdst = 0.0', 'if mode == TT_ADD:\n\t\tdst = 0.0'))
    add('rendering', BLEND, 'a default draw takes none, not its frame\'s mode', ('\t\tmode = cur\n', '\t\tmode = TT_NONE\n'))
    add('rendering', BLEND, 'src clamped to 256', ('clampi(sa, 0, 255)', 'clampi(sa, 0, 256)'))
    # what an effect that inverts does to a draw's passes
    for label, a, b in (('adding stays adding', 'var add := PASS_SUB if invblend >= 1 else PASS_ADD', 'var add := PASS_ADD'), ('subtracting stays subtracting', 'var sub := PASS_ADD if invblend >= 1 else PASS_SUB', 'var sub := PASS_SUB'),
                        ('turned from 2 up alone', 'var add := PASS_SUB if invblend >= 1', 'var add := PASS_SUB if invblend >= 2'), ('an alpha\'s add turned with any dst', 'invblend >= 1 and dst == 1.0', 'invblend >= 1'),
                        ('an alpha\'s add turned round for 1 too', 'if turned and invblend >= 2:', 'if turned:'), ('the brighter one for 1', '(invblend <= -1 or invblend >= 2)', '(invblend <= -1 or invblend >= 1)'),
                        ('no brighter one below 0', '(invblend <= -1 or invblend >= 2)', '(invblend >= 2)'), ('the brighter one at full alpha', ' and src < 1.0:', ':'), ('its sum without the alphas', 'Support.f32(sum - both)', 'sum'),
                        ('its least 256', ', 512.0) / 128.0', ', 256.0) / 128.0'), ('squared, not cubed', 'pow(more, 3.0)', 'pow(more, 2.0)'), ('its mul not dimmed', 'Support.f32(effect["mult"][i] * src)', 'effect["mult"][i]'),
                        ('by src alone', 'Support.f32(both * Support', 'Support.f32(src * Support'), ('the add not turned round', 'out["add"][i] = -out["add"][i]', 'pass'), ('inverted twice', 'if out["invblend"] == 3:', 'if out["invblend"] == 4:')):
        add('all three', BLEND, 'effect: in the blend, ' + label, (a, b))
    # the order a frame is drawn in: rendering/draw_order.gd
    for label, a, b in (('an explod in front of the character of its priority', 'items[next].priority < item.priority', 'items[next].priority <= item.priority'),
                        ('the front layer among the characters', 'x.layer > 0 or not x.under and', 'not x.under and'), ('under among them', 'x.layer > 0 or not x.under and items', 'x.layer > 0 or items'),
                        ('the later turn in front', 'items[at - 1].priority >= item.priority', 'items[at - 1].priority > item.priority'), ('a hidden one drawn', 'if not e.invisible:', 'if true:'),
                        ('a hidden one\'s afterimages not drawn', 'if e.after_image != null:', 'if e.after_image != null and not e.invisible:'), ('afterimages of the character\'s priority', 'item.priority = item.image.priority', 'item.priority = e.spr_priority'),
                        ('a character of no priority', 'item.priority = e.spr_priority', 'item.priority = 0'), ('an explod darkened by its own pause', 'return whose != null and whose.ignore_darken_time > 0', 'return explod == null and whose.ignore_darken_time > 0'),
                        ('an afterimage as dark as its character', 'return image.undarkened', 'return entity.ignore_darken_time > 0')):
        add('all three', 'runtimes/godot/vibugen_runtime/rendering/draw_order.gd', 'effect: in the order, ' + label, (a, b))
    # the palette effects the shader takes: rendering/palfx.gd's bounds, divisors, operators and branches
    add('rendering', PALFX, 'PalFX add over 256, not 255', ('Support.f32(float(p.e_add[i])) / 255.0', 'Support.f32(float(p.e_add[i])) / 256.0'))
    add('rendering', PALFX, 'PalFX negative mult over 256, not 512', (') / 512.0)', ') / 256.0)'))
    add('rendering', PALFX, 'PalFX mult over 255, not 256', ('Support.f32(float(p.e_mul[i])) / 256.0', 'Support.f32(float(p.e_mul[i])) / 255.0'))
    add('rendering', PALFX, 'PalFX gray as the colour, not one less it', ('"gray": Support.f32(1.0 - p.e_color)', '"gray": p.e_color'))
    add('rendering', PALFX, 'PalFX negative math without its allow flag', ('mode == TT_SUB and p.e_allow_neg', 'mode == TT_SUB'))
    add('rendering', PALFX, 'PalFX AllPalFX on a subtraction: or, not and', ('if mode == TT_SUB and all.enable:', 'if mode == TT_SUB or all.enable:'))
    add('rendering', PALFX, 'PalFX stacked add on a subtraction without its absolute value', ('e_add[i] - absi(a)', 'e_add[i] - a'))
    add('rendering', PALFX, 'PalFX stacked mult over 255, not 256', ('* pfx.e_mul[i]) / 256', '* pfx.e_mul[i]) / 255'))
    add('rendering', PALFX, 'PalFX invertall stacked as equal, not different', ('e_invertall = e_invertall != pfx.e_invertall', 'e_invertall = e_invertall == pfx.e_invertall'))
    add('rendering', PALFX, 'PalFX the alpha test: both, not either', ('(alpha[0] != 0 or alpha[1] != 0)', '(alpha[0] != 0 and alpha[1] != 0)'))
    add('rendering', PALFX, 'PalFX clear: mul 255, not 256', ('mul = Vector3i(256, 256, 256)', 'mul = Vector3i(255, 255, 255)'))

    # each pass's shader: SHADER_OF, which only the golden image reads
    mix, addsh, sub = ('preload("res://vibugen_runtime/rendering/palette_palfx_%s.gdshader")' % m for m in ('mix', 'add', 'sub'))
    add('rendering', BLEND, 'the add pass drawn with the mix shader', (f'PASS_ADD: {addsh}', f'PASS_ADD: {mix}'))
    add('rendering', BLEND, 'the subtract pass drawn with the add shader', (f'PASS_SUB: {sub}', f'PASS_SUB: {addsh}'))
    add('rendering', BLEND, 'the darkening pass drawn with the add shader', (f'PASS_DIM: {mix}', f'PASS_DIM: {addsh}'))
    add('rendering', BLEND, 'the opaque pass drawn with the add shader', (f'PASS_MIX: {mix}', f'PASS_MIX: {addsh}'))

    # the command data all three forms read: each key written as its neighbour's code (U as D, B as F, a as N, ...)
    add('all three', COMMANDS, 'command keys: each written as its neighbour', ('\t\tkeyNum[k] = i\n', '\t\tkeyNum[k] = i ^ 1\n'))
    # the common states' version branches (probe 58's runs h and h09)
    add('plain+fallback', TRIGGERS, 'MugenVersion major read as minor, in the written forms', ('\t\ti := 0\n\t\tif n.Arg == "minor" {', '\t\ti := 1\n\t\tif n.Arg == "minor" {'))
    add('interpreter', EXP, 'MugenVersion major read as minor',
        ('push_i(c.char_data.mugen_version[0])', 'push_i(c.char_data.mugen_version[1])'))
    add('plain+fallback', TRIGGERS, 'Command negated', ('fmt.Sprintf("%s.command(%s%s)", cx.ent, textLit(n.Text[0]), oc)',
                                                       'fmt.Sprintf("not %s.command(%s%s)", cx.ent, textLit(n.Text[0]), oc)'))

    # the fallback form: fallback.go
    for a, b in CMP + ARITH + BITS + LOGIC + UNARY:
        add('fallback', FALLBACK, f'{IR_NAME[a]} calls {b}', (f'"{IR_NAME[a]}": "{a}"', f'"{IR_NAME[a]}": "{b}"'))
    add('fallback', FALLBACK, 'Pow calls mul', ('f.w.line("Value.pow_(%s, %s, %t)", a, b, f.ch.oldPow)',
                                                 'f.w.line("Value.mul(%s, %s) # %t", a, b, f.ch.oldPow)'))
    for form, key in RANGES.items():
        for to in flips(form):
            add('fallback', FALLBACK, f'range {form} as {to}', (f'"{key}": "OC_RANGE_{form}"', f'"{key}": "OC_RANGE_{to}"'))
    add('fallback', FALLBACK, 'ifelse branches swapped', ('"%s if %s.to_b() else %s", a, c, b', '"%s if %s.to_b() else %s", b, c, a'))
    add('fallback', FALLBACK, 'and_then read as or_else', ('[n.Kind == "OrElse"]', '[n.Kind != "OrElse"]'))
    add('fallback', FALLBACK, 'the right side on the path where the left decides',
        ('f.w.line("if %s%s.to_b():", goOn, v)', 'f.w.line("if not %s%s.to_b():", goOn, v)'))
    add('fallback', FALLBACK, 'cond branches swapped', ('out, f.fb(n.Kids[1], cx))', 'out, f.fb(n.Kids[@], cx))'),
        ('out, f.fb(n.Kids[2], cx))', 'out, f.fb(n.Kids[1], cx))'), ('out, f.fb(n.Kids[@], cx))', 'out, f.fb(n.Kids[2], cx))'))
    # HitOverride (step 1d.3): the controller in its forms, the slot asked, what it makes of the hit, its timers and its state.
    # not planted, for nothing can show them yet: the test for a getter already hit and changed this tick (10903), which needs a
    # third attacker, a helper; and what a cleared slot holds besides its time
    ho = {'attr': 'attr', 'slot': 'slot', 'stateno': 'state', 'time': 'time', 'forceair': 'force_air'}
    for param, field in ho.items():
        ev = 'eval_b' if param == 'forceair' else 'eval_i'
        add('interpreter', CTRL, f'override: {param} not read', (f'\t\t\t\tcrun.ho_{field} = Exp.{ev}(p[1][0], c)\n', '\t\t\t\tpass\n'))
        if param != 'attr':
            add(PF, GODOT_GO, f'override: {param} written to another', (f'"{param}": "ho_{field}"', f'"{param}": "ho_attr"'))
    add(PF, GODOT_GO, 'override: attr not written', ('\t\t\t\tf.w.line("e.ho_attr = %d", v)\n', '\t\t\t\tf.w.line("pass # %d", v)\n'))
    for field, was, to in (('slot', '0', '1'), ('attr', '0', '-1'), ('state', '-1', '0'), ('time', '1', '2'), ('force_air', 'false', 'true')):
        add(A3, ENTITY, f'override: {field} begins as {to}', (f'\tho_{field} = {was}\n', f'\tho_{field} = {to}\n'))
    add(A3, ENTITY, 'override: the last slot as the first', ('ho_slot if ho_slot >= 0 and ho_slot <= 7 else 0', 'ho_slot if ho_slot >= 0 and ho_slot < 7 else 0'))
    add(A3, ENTITY, 'override: a slot past the eight as the last', ('ho_slot if ho_slot >= 0 and ho_slot <= 7 else 0', 'clampi(ho_slot, 0, 7)'))
    add(A3, ENTITY, 'override: a slot below 0 counted from the end', ('ho_slot if ho_slot >= 0 and ho_slot <= 7 else 0', 'ho_slot if ho_slot <= 7 else 0'))
    add(A3, ENTITY, 'override: time -1 as 1', ('1 if ho_time < -1 or ho_time == 0 else ho_time', '1 if ho_time <= 0 else ho_time'))
    add(A3, ENTITY, 'override: a time below -1 kept', ('1 if ho_time < -1 or ho_time == 0 else ho_time', '1 if ho_time == 0 else ho_time'))
    add(A3, ENTITY, 'override: a time of 0 kept', ('1 if ho_time < -1 or ho_time == 0 else ho_time', '1 if ho_time < -1 else ho_time'))
    add(A3, ENTITY, 'override: the slots kept into a new round', ('\thover = _cleared_hover()\n', ''))
    taken = 'if ho[2] != 0 and ho[0] & type != 0 and ho[0] & from != 0:'
    add(A3, HIT_RESULT, 'override: a slot without time asked', (taken, 'if ho[0] & type != 0 and ho[0] & from != 0:'))
    add(A3, HIT_RESULT, 'override: a slot without end not asked', (taken, 'if ho[2] > 0 and ho[0] & type != 0 and ho[0] & from != 0:'))
    add(A3, HIT_RESULT, 'override: any type of attack', (taken, 'if ho[2] != 0 and ho[0] & from != 0:'))
    add(A3, HIT_RESULT, 'override: from any state', (taken, 'if ho[2] != 0 and ho[0] & type != 0:'))
    add(A3, HIT_RESULT, 'override: the HitDef\'s S, C or A, not the attacker\'s', (taken, 'if ho[2] != 0 and ho[0] & type != 0 and ho[0] & c.hitdef.attr & HitDef.ST_MASK != 0:'))
    for a, b in (('S', 'C'), ('C', 'S'), ('A', 'S')):
        add(A3, HIT_RESULT, f'override: an attacker in {a} as one in {b}', (f'"{a}": HitDef.ST_{a}', f'"{a}": HitDef.ST_{b}'))
    add(A3, HIT_RESULT, 'override: a lying attacker as a standing one', ('"L": 8}[c.state_type]', '"L": HitDef.ST_S}[c.state_type]'))
    add(A3, HIT_RESULT, 'override: the last slot that takes it', ('\t\t\treturn i\n\treturn -1\n', '\t\t\ttook = i\n\treturn took\n'),
        ('\tfor i in getter.hover.size():\n', '\tvar took := -1\n\tfor i in getter.hover.size():\n'))
    add(A3, HIT_RESULT, 'override: a HitDef with p1stateno taken', ('(hd.p1stateno >= 0 or hd.p2stateno >= 0):', 'hd.p2stateno >= 0:'))
    add(A3, HIT_RESULT, 'override: a HitDef with p2stateno taken', ('(hd.p1stateno >= 0 or hd.p2stateno >= 0):', 'hd.p1stateno >= 0:'))
    add(A3, HIT_RESULT, 'override: a miss only for a p1stateno above 0', ('(hd.p1stateno >= 0 or hd.p2stateno >= 0):', '(hd.p1stateno > 0 or hd.p2stateno >= 0):'))
    add(A3, HIT_RESULT, 'override: a miss only for a p2stateno above 0', ('(hd.p1stateno >= 0 or hd.p2stateno >= 0):', '(hd.p1stateno >= 0 or hd.p2stateno > 0):'))
    add(A3, HIT_RESULT, 'override: the hit not marked as taken', ('\t\t\tc.mhv_overridden = true\n', ''))
    add(A3, HIT_RESULT, 'override: always the first slot\'s', ('\t\t\tgetter.hover_idx = slot\n', '\t\t\tgetter.hover_idx = 0\n'))
    add(A3, HIT_RESULT, 'override: the result as it was', ('hit_result = _overridden(getter, hd, hit_result)', '_overridden(getter, hd, hit_result)'))
    add(A3, HIT_RESULT, 'override: a slot\'s hit before one with p2stateno still its', ('\t\t\t\tgetter.hover_idx = -1\n', ''))
    add(A3, HIT_RESULT, 'override: a target all the same', ('\tif not overridden:\n', '\tif true:\n'))
    add(A3, HIT_RESULT, 'override: the facings and velocities of a hit all the same', ('\tif overridden: # 11632-11635\n', '\tif false: # 11632-11635\n'))
    add(A3, HIT_RESULT, 'override: without forceair as with it', ('\tif getter.hover[getter.hover_idx][3]:\n', '\tif true:\n'))
    add(A3, HIT_RESULT, 'override: forceair keeps a hit the air\'s type None would not be', ('if hit_result > 0 and hd.air_type == HT_NONE or \\\n', 'if false or \\\n'))
    add(A3, HIT_RESULT, 'override: forceair keeps a type None the air\'s is not', ('hit_result < 0 and hd.ground_type == HT_NONE and hd.air_type != HT_NONE:', 'false:'))
    add(A3, HIT_RESULT, 'override: forceair whatever the ground\'s type', ('hit_result < 0 and hd.ground_type == HT_NONE and hd.air_type != HT_NONE:', 'hit_result < 0 and hd.air_type != HT_NONE:'))
    add(A3, HIT_RESULT, 'override: forceair puts one that guarded in the air too', ('\t\tif absi(hit_result) == 1:\n\t\t\tgetter.state_type = "A"\n', '\t\tgetter.state_type = "A"\n'))
    add(A3, HIT_RESULT, 'override: forceair leaves it on the ground', ('\t\tif absi(hit_result) == 1:\n\t\t\tgetter.state_type = "A"\n', ''))
    add(A3, HIT_RESULT, 'override: a guarded hit stays guarded', ('\treturn 1 if hit_result > 0 else hit_result\n', '\treturn hit_result\n'))
    add(A3, HIT_RESULT, 'override: a type None becomes a hit', ('\treturn 1 if hit_result > 0 else hit_result\n', '\treturn 1\n'))
    add(A3, HIT_RESULT, 'override: a snap binds it all the same', ('if hd.snaptime != 0 and getter.hover_idx < 0:', 'if hd.snaptime != 0:'))
    add(A3, HIT_RESULT, 'override: the damage kept to the life left', ('\t\t\tbnd = false\n', '\t\t\tbnd = true\n'))
    add(A3, HIT_RESULT, 'override: the damage kept to the life left by the slot that took it alone', ('\tfor ho in getter.hover:\n\t\tif ho[2] != 0:\n', '\tfor ho in getter.hover:\n\t\tif getter.hover_idx >= 0:\n'))
    add(A3, HIT_RESULT, 'override: the red life kept to the life left', ('true, false, atk1, c, bnd)', 'true, false, atk1, c, true)'))
    add(A3, HIT_RESULT, 'override: its hits counted all the same', ('getter.get_hit) and getter.hover_idx < 0 and', 'getter.get_hit) and'))
    add(A3, RUNNER, 'override: the timers stand', ('\t\t\t\tho[2] -= 1\n', '\t\t\t\tpass\n'))
    add(A3, RUNNER, 'override: a time without end counted', ('\t\t\tif ho[2] > 0:\n', '\t\t\tif ho[2] != 0:\n'))
    add(A3, RUNNER, 'override: no state', ('\tif e.hover_idx >= 0 and e.hover[e.hover_idx][1] >= 0:\n', '\tif false:\n'))
    add(A3, RUNNER, 'override: state 0 as none', ('e.hover[e.hover_idx][1] >= 0:\n', 'e.hover[e.hover_idx][1] > 0:\n'))
    add(A3, RUNNER, 'override: the state in the states it is in', ('state_change_1(e, e.hover[e.hover_idx][1], e.char_data)', 'state_change_1(e, e.hover[e.hover_idx][1], e.state_owner)'))
    add(A3, WORLD, 'override: the slot that took a hit kept for the next tick', ('\te.hover_idx = -1 # 12412\n', ''))
    # one of _reversed's own lines away: most stand in a hit's code too, so the whole function is what is replaced
    after = Path(os.path.join(REPO, HIT_RESULT)).read_text(encoding='utf-8')
    after = after[after.index('static func _reversed('):]

    def reversed_without(line):
        assert after.count(f'\t{line}\n') == 1, line
        return (after, after.replace(f'\t{line}\n', '\tpass\n'))

    # ReversalDef (step 1d.3): which attack it meets, what it does to the two, its target list, its two triggers and its spark
    rev = [
        ('any type of attack', ENTITY, 'both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK != 0', 'both & HitDef.ST_MASK != 0'),
        ('from any state', ENTITY, 'both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK != 0', 'both & ~HitDef.ST_MASK != 0'),
        ('a spent HitDef reversed', ENTITY, 'return hitdef.attr > 0 and atk_tmp != 0 and both', 'return hitdef.attr != 0 and atk_tmp != 0 and both'),
        ('a HitDef not active reversed', ENTITY, 'return hitdef.attr > 0 and atk_tmp != 0 and both', 'return hitdef.attr > 0 and both'),
        ('against one no attack is asked of', ENTITY, 'if ghd.attr <= 0 and ghd.reversal_attr <= 0:', 'if ghd.attr <= 0:'),
        ('one alone has no valid attack', ENTITY, '(hitdef.attr <= 0 or state_type == "L") and hitdef.reversal_attr <= 0:', '(hitdef.attr <= 0 or state_type == "L"):'),
        ('hit by a HitDef all the same', ENTITY, '\t\t\treturn true\n\t\treturn not countercheck.call()\n\tif ghd.reversal_attr > 0', '\t\t\treturn true\n\t\treturn true\n\tif ghd.reversal_attr > 0'),
        ('never hit by a HitDef', ENTITY, '\t\t\treturn true\n\t\treturn not countercheck.call()\n\tif ghd.reversal_attr > 0', '\t\t\treturn true\n\t\treturn false\n\tif ghd.reversal_attr > 0'),
        ('two of them as one against a HitDef', ENTITY, '\t\tif ghd.reversal_attr > 0: # 10741-10748\n', '\t\tif false: # 10741-10748\n'),
        ('the second of two may still act', ENTITY, '\t\t\t\tatk_tmp = -1\n\t\t\t\treturn getter.atk_tmp < 0\n\t\t\treturn true\n', '\t\t\t\treturn getter.atk_tmp < 0\n\t\t\treturn true\n'),
        ('two of them, the first loses', ENTITY, '\t\t\t\tatk_tmp = -1\n\t\t\t\treturn getter.atk_tmp < 0\n\t\t\treturn true\n', '\t\t\t\tatk_tmp = -1\n\t\t\t\treturn true\n\t\t\treturn true\n'),
        ('two of them, the one that does not connect stands', ENTITY, '\t\t\t\treturn getter.atk_tmp < 0\n\t\t\treturn true\n', '\t\t\t\treturn getter.atk_tmp < 0\n\t\t\treturn false\n'),
        ('its priority asked', ENTITY, '\tif ghd.reversal_attr > 0: # 10752-10754\n', '\tif false: # 10752-10754\n'),
        ('its targets dropped as a HitDef\'s', ENTITY, '\tif hitdef.reversal_attr != 0 and hitdef.reversal_attr != HitDef.IERR:\n', '\tif false:\n'),
        ('a spent one keeps its targets', ENTITY, '\tif hitdef.reversal_attr != 0 and hitdef.reversal_attr != HitDef.IERR:\n', '\tif hitdef.reversal_attr != 0:\n'),
        ('its palette effect begins as a HitDef\'s', ENTITY, '\t\tif hd.reversal_attr == 0:\n', '\t\tif true:\n'),
        ('HitDefAttr in any move type', ENTITY, 'return move_type == "A" and both', 'return both'),
        ('HitDefAttr of any state type', ENTITY, 'both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK & ~HitDef.IERR != 0', 'both & ~HitDef.ST_MASK & ~HitDef.IERR != 0'),
        ('HitDefAttr of any attack', ENTITY, 'both & HitDef.ST_MASK != 0 and both & ~HitDef.ST_MASK & ~HitDef.IERR != 0', 'both & HitDef.ST_MASK != 0'),
        ('MoveReversed of any contact', ENTITY, 'if move_contact_type == MC_REVERSED else 0', 'if move_contact_type != 0 else 0'),
        ('MoveContact counts it', ENTITY, 'if move_contact_type != MC_REVERSED else 0', 'if true else 0'),
        ('the acceleration of a get-hit state not added', RUNNER, '\t\te.gethit_x_accel()\n', '\t\tpass\n'),
        ('the acceleration of a get-hit state on its first tick', ENTITY, 'if state_time > 0 and state_no in [5030', 'if state_time >= 0 and state_no in [5030'),
        ('the acceleration of a get-hit state, not in 5050', ENTITY, 'state_no in [5030, 5035, 5040, 5050, 5071, 5200] and pause', 'state_no in [5030, 5035, 5040, 5071, 5200] and pause'),
        ('one that is spent not marked so', HIT_DEF, '\treversal_attr = Support.i32(reversal_attr | IERR)\n', ''),
        ('a HitDef that is spent not marked so', HIT_DEF, '\tattr = Support.i32(attr | IERR)', '\tattr = attr'),
        ('a spent HitDef keeps its state type', HIT_DEF, '\ttake_state_type(state_type)\n\tattr', '\tattr'),
        ('one of no end that was reversed before is not spent', RUNNER, 'if e.hitdef.hitonce != 0 or e.move_reversed() != 0:', 'if e.hitdef.hitonce != 0:'),
        ('spent at once whatever its hitonce', RUNNER, '\t\tif e.hitdef.hitonce != 0 or e.move_reversed() != 0:\n', '\t\tif true:\n'),
        ('the buffered targets of its HitDef replace the others', RUNNER, 'e.hitdef_targets.append_array(e.hitdef_targets_buffer)', 'e.hitdef_targets.assign(e.hitdef_targets_buffer)'),
        ('a guard counted as a hit', RUNNER, '\t\t\te.guard_count += e.hitdef.numhits\n', '\t\t\te.hit_count += e.hitdef.numhits\n'),
        ('by id among the HitDefs', WORLD, '\t\tif c.hitdef.reversal_attr > 0:\n\t\t\treturn 2\n', '\t\tif c.hitdef.reversal_attr > 0:\n\t\t\treturn 1\n'),
        ('after the HitDefs', WORLD, '\t\tif c.hitdef.reversal_attr > 0:\n\t\t\treturn 2\n', '\t\tif c.hitdef.reversal_attr > 0:\n\t\t\treturn 0\n'),
        ('against one that has hit it', WORLD, '(c.hitdef.reversal_attr <= 0 or not getter.has_target_of_hitdef(c.id)) and ', 'true and '),
        ('active in move type A or H alone', WORLD, 'int(e.move_type != "I" or e.hitdef.reversal_attr > 0)', 'int(e.move_type != "I")'),
        ('one reversed leaves the target lists', WORLD, '\tif c.hit_tmp < 0:\n\t\treturn\n\tfor hb in', '\tfor hb in'),
        ('its target list left as a HitDef\'s is', WORLD, 'if e.hitdef.reversal_attr == 0 or e.hitdef.reversal_attr == HitDef.IERR:', 'if true:'),
        ('a holder places every one bound to it', RUNNER, '\tfor tid in e.targets:\n\t\tvar t = e.world.player_by_id(tid)\n\t\tif t != null and t.bind_to_id == e.id:', '\tfor t in e.world.players:\n\t\tif t != null and t.bind_to_id == e.id:'),
        ('a hit like any other', HIT_RESULT, 'if hd.reversal_attr > 0 or (hd.air_type', 'if (hd.air_type'),
        ('its numhits not received', HIT_RESULT, '\t\t\t(c.hitdef.air_type if getter.state_type == "A" else c.hitdef.ground_type) != HT_NONE:\n\t\tgetter.received_hits', '\t\t\thit_result > 0:\n\t\tgetter.received_hits'),
        ('its numhits received of type None too', HIT_RESULT, '\t\t\t(c.hitdef.air_type if getter.state_type == "A" else c.hitdef.ground_type) != HT_NONE:\n\t\tgetter.received_hits', '\t\t\ttrue:\n\t\tgetter.received_hits'),
        ('the spark from the reverser', HIT_RESULT, 'var p1 = getter if reversal else c\n\tvar p2 = c if reversal else getter', 'var p1 = c\n\tvar p2 = getter'),
        ('the spark placed at the reverser', HIT_RESULT, 'Support.I32_MIN, p1)', 'Support.I32_MIN)'),
        ('the spark without the reversed one\'s y', HIT_RESULT, '\tif reversal:\n\t\toff[1]', '\tif false:\n\t\toff[1]'),
        ('its guarded contact not counted', HIT_RESULT, 'if hit_result >= -1 or c.hitdef.reversal_attr > 0:', 'if hit_result >= -1:'),
        ('its guarded contact as a hit', HIT_RESULT, 'MC_GUARDED if absi(hit_result) == 2 else MC_HIT', 'MC_GUARDED if hit_result == 2 else MC_HIT'),
        ('nothing done to the one reversed', HIT_RESULT, '\t\t\t_reversed(c, getter, hpfix)\n', '\t\t\tpass\n'),
        ('a fallen one reversed stands up', HIT_RESULT, '\telif not ghv.fallflag:\n\t\tghv.fallflag = hd.air_fall', '\telse:\n\t\tghv.fallflag = hd.air_fall'),
        ('the fall of the ground in the air', HIT_RESULT, 'ghv.fallflag = hd.air_fall != 0 if getter.state_type == "A" else hd.ground_fall', 'ghv.fallflag = hd.ground_fall'),
        ('the fall of the air on the ground', HIT_RESULT, 'ghv.fallflag = hd.air_fall != 0 if getter.state_type == "A" else hd.ground_fall', 'ghv.fallflag = hd.air_fall != 0'),
        ('forcenofall not read', HIT_RESULT, '\tif hd.forcenofall:\n\t\tghv.fallflag = false\n\telif not ghv', '\tif not ghv'),
        ('the fall in its own units', HIT_RESULT, '_fall_values(ghv, hd, Support.f32(c.local_scale / getter.local_scale))', '_fall_values(ghv, hd, 1.0)'),
        ('down.recovertime always the character\'s', HIT_RESULT, 'ghv.down_recovertime = hd.down_recovertime if hd.down_recovertime >= 0 else', 'ghv.down_recovertime = hd.down_recovertime if false else'),
        ('a down.recovertime of 0 as none', HIT_RESULT, 'if hd.down_recovertime >= 0 else \\\n\t\t\tint(', 'if hd.down_recovertime > 0 else \\\n\t\t\tint('),
        ('one hit already marked as reversed', HIT_RESULT, '\tif getter.hit_tmp == 0:\n\t\tgetter.hit_tmp = -1\n', '\tgetter.hit_tmp = -1\n'),
        ('the pause of one that was hit too', HIT_RESULT, '\tif not getter.get_hit:\n\t\tgetter.hit_pause_time = maxi(1, Support', '\tif true:\n\t\tgetter.hit_pause_time = maxi(1, Support'),
        ('the pause may be 0', HIT_RESULT, 'getter.hit_pause_time = maxi(1, Support.i32(hd.pausetime[1] + int(hpfix)))', 'getter.hit_pause_time = maxi(0, Support.i32(hd.pausetime[1] + int(hpfix)))'),
        ('the pause a tick short', HIT_RESULT, 'hd.pausetime[1] + int(hpfix)', 'hd.pausetime[1]'),
        ('the pause is the reverser\'s own', HIT_RESULT, 'Support.i32(hd.pausetime[1] + int(hpfix))', 'Support.i32(hd.pausetime[0] + int(hpfix))'),
        ('the unhittabletime of -1 given', HIT_RESULT, '\tif hd.unhittabletime[1] >= 0:\n\t\tgetter.unhittable_time = hd.unhittabletime[1]\n\tghv.selective', '\tif true:\n\t\tgetter.unhittable_time = hd.unhittabletime[1]\n\tghv.selective'),
        ('Clsn2 of the attacker', HIT_DEF, 'p2clsncheck = 1 if reversal_attr != 0 else 2', 'p2clsncheck = 2'),
        ('no time unhittable by default', HIT_DEF, '\t\tif reversal_attr != 0:\n\t\t\tunhittabletime[1] = extra\n', ''),
    ]
    for label, path, old, to in rev:
        add(A3, path, 'reversal: ' + label, (old, to))
    for line in ('c.mhv_power += hd.hitgetpower', 'getter.hitdef.hitflag = 0', 'getter.move_contact_type = MC_REVERSED', 'getter.move_contact_time = -1',
                 'getter.hitdef_contact = true', 'getter.mhv_frame = true', 'getter.mhv_playerid = c.id', 'getter.mhv_playerno = c.player_no',
                 'getter.hitdef.hitonce = -1', 'ghv.selective_reset(getter)', 'ghv.attr = hd.attr', 'ghv.hitid = hd.id', 'ghv.playerno = c.player_no',
                 'ghv.playerid = c.id', 'ghv.teamside = hd.teamside', 'getter.fall_time = 0', 'ghv.fall_animtype = hd.fall_animtype',
                 'ghv.down_recover = hd.down_recover', 'getter.hitdef_targets_buffer.append(c.id)'):
        add(A3, HIT_RESULT, f'reversal: without {line}', reversed_without(line))
    add('interpreter', CTRL, 'reversal: reversal.attr not stored', ('\t\t\thd.reversal_attr = Exp.eval_i(v[0], c)\n', '\t\t\t\tpass\n'))
    add('interpreter', EXP, 'reversal: MoveReversed as MoveHit', ('push_i(c.move_reversed())', 'push_i(c.move_hit())'))
    add('interpreter', EXP, 'reversal: HitDefAttr\'s flags not skipped', ('push_b(c.hit_def_attr(be.decode_s32(i)))\n\t\t\t\ti += 4\n', 'push_b(c.hit_def_attr(be.decode_s32(i)))\n'))
    add(PF, TRIGGERS, 'reversal: MoveReversed as MoveHit', ('return e + ".move_reversed()"', 'return e + ".move_hit()"'))
    add(PF, GODOT_GO, 'reversal: reversal.attr packed as nothing', ('"reversal_attr": "reversalDef_reversal_attr"}', '"reversal_attr": "hitDef_guardflag"}'))
    # the ground a character stands on (Entity.ground_y), read as 0 in each place that takes a height from it
    for label, path, old, to in [
        ('PosSet y from 0', ENTITY, '_set_y(v + ground_y)', '_set_y(v)'),
        ('the air jump from 0', RUNNER, 'e.pos.y - e.ground_y <= -float(', 'e.pos.y <= -float('),
        ('the landing at 0', RUNNER, 'e.vel.y > 0 and e.pos.y >= e.ground_y', 'e.vel.y > 0 and e.pos.y >= 0'),
        ('a hit on one who lies at 0', RUNNER, 'e.state_type == "L" and e.pos.y == e.ground_y\n', 'e.state_type == "L" and e.pos.y == 0\n'),
        ('the offset of a hit on one who lies at 0', RUNNER, 'e.pos.y == e.ground_y and e.ghv.yvel != 0', 'e.pos.y == 0 and e.ghv.yvel != 0'),
        ('the velocity of a hit on one who lies at 0', HIT_RESULT, 'if getter.pos.y == getter.ground_y:', 'if getter.pos.y == 0:'),
        ('the slide\'s dust at 0', ENTITY, 'pos.y == ground_y and \\\n', 'pos.y == 0 and \\\n'),
        ('left in the old units', ENTITY, '\tground_y = Support.f32(ground_y * ratio)\n', '')]:
        add(A3, path, 'ground: ' + label, (old, to))
    add(PF, TRIGGERS, 'ground: Pos y from 0', ('return e + ".pos.y - " + e + ".ground_y" }', 'return e + ".pos.y" }'))
    add(PF, LOWER, 'ground: a difference stored in 64 bits', ('\tif n.wide {\n', '\tif false {\n'))
    add('interpreter', EXP, 'ground: Pos y from 0', ('Support.f32(c.pos.y - c.ground_y)', 'Support.f32(c.pos.y)'))
    # the projectiles, caught by the harness's own cases of them (run.sh <work> shots)
    PROJECTILE = 'runtimes/godot/vibugen_runtime/core/projectile.gd'
    for label, old, to in [
        ('a projectile has none', '\tground_y = f.call(c.ground_y * ratio)\n', ''),
        ('a projectile made from the screen at 0', 'pos.y = f.call(offset.y + ground_y)', 'pos.y = offset.y'),
        ('its bound upwards from 0', 'pos.y < f.call(float(height_bound.x) + ground_y)', 'pos.y < float(height_bound.x)'),
        ('its bound downwards from 0', 'pos.y > f.call(float(height_bound.y) + ground_y)', 'pos.y > float(height_bound.y)')]:
        add(A3, PROJECTILE, 'ground: ' + label, (old, to))
    DRAW_ORDER = 'runtimes/godot/vibugen_runtime/rendering/draw_order.gd'
    for label, path, old, new in (
            # made
            ("in state -2 its state owner's units", PROJECTILE, 'c.char_data.local_scale if c.minus == -2 or c.minus == -4 else c.local_scale', 'c.local_scale'),
            ("in state -4 its state owner's units", PROJECTILE, 'if c.minus == -2 or c.minus == -4 else', 'if c.minus == -2 else'),
            ('its attack follows its owner', PROJECTILE, 'attack_mul = c.attack_mul.duplicate()', 'attack_mul = c.attack_mul'),
            ('the edge bound in units of its own', PROJECTILE, 'Support.i32_of(Support.f32(40.0 / local_scale))', '40'),
            ('the stage bound 0', PROJECTILE, 'stage_bound = edge_bound\n', 'stage_bound = 0\n'),
            ('the upper bound in units of its own', PROJECTILE, 'Support.i32_of(Support.f32(-240.0 / local_scale))', '-240'),
            ('the lower bound 0', PROJECTILE, 'Support.i32_of(Support.f32(1.0 / local_scale)))', '0)'),
            ("drawn in its state owner's units", PROJECTILE, '_picture_scale = c.char_data.local_scale', '_picture_scale = c.local_scale'),
            ('from P1 without the way it faces', PROJECTILE, 'Support.f32(at.x * p.facing)', 'at.x'),
            ("from P2 in its owner's units", PROJECTILE, 'pos = from_axis(p, offset, local_scale)', 'pos = from_axis(p, offset, Support.f32(p.local_scale * Support.f32(local_scale / owner.local_scale)))'),
            ('with no P2 it faces as its owner', PROJECTILE, '\t\t\t\tfacing = 1.0\n', '\t\t\t\tpass\n'),
            ('Front and Back exchanged', PROJECTILE, 'postype == ("Front" if c.facing > 0 else "Back")', 'postype == ("Back" if c.facing > 0 else "Front")'),
            ('from Left and Right the way its owner faces', PROJECTILE, 'c.facing > 0 or postype == "Left" or postype == "Right"', 'c.facing > 0'),
            ("a screen's edge in its owner's units", PROJECTILE, 'f.call(f.call(edge * ratio) +', 'f.call(edge +'),
            ('from None at P1', PROJECTILE, 'pos = offset + Vector3(0, ground_y, 0)', '_place_at(c)'),
            ('a velocity below 0 does not turn it round', PROJECTILE, '\t\tfacing = -facing\n', ''),
            ('a velocity below 0 stays below 0', PROJECTILE, '\t\tvelocity.x = -velocity.x\n', ''),
            ('one more than the limit', ENTITY, 'world.projectiles_of(player_no) >= PROJECTILE_MAX', 'world.projectiles_of(player_no) > PROJECTILE_MAX'),
            ('a negative id kept', ENTITY, '\tp.id = maxi(0, p.id)\n', ''),
            ('its HitDef finished after its id is bounded', ENTITY, '\tp.hitdef.finalize(self, p)\n\tp.id = maxi(0, p.id)\n', '\tp.id = maxi(0, p.id)\n\tp.hitdef.finalize(self, p)\n'),
            ('an action below -2 as one that is missing', ENTITY, '\tif p.anim_no < -2:\n\t\tp.anim_no = 0\n', ''),
            ('a common action among its own', ENTITY, 'char_data.anims if p.anim_ffx == "" or p.anim_ffx == "s" else world.common_anims', 'char_data.anims'),
            ('a missing action is none', ENTITY, 'if index < 0 and anim != null:', 'if false:'),
            ('proj.doscale not read', ENTITY, 'if size_of("size.proj.doscale") != 0:', 'if false:'),
            ("its boxes in its owner's size, whose action it shows or not", ENTITY, 'p.clsn_scale = Vector2(anim_char().constants["size.xscale"], anim_char().constants["size.yscale"])', 'p.clsn_scale = size'),
            ('a chain for a MUGEN character', ENTITY, '\t\tp.hitdef.chainid = -1\n\t\tp.hitdef.nochainid.fill(-1)\n', '\t\tpass\n'),
            ("its HitDef's guard distance the character's", HIT_DEF, 'guard_dist_x = [size["size.proj.attack.dist"], size["size.proj.attack.dist.width.back"]]', 'guard_dist_x = c.hitdef.guard_dist_x.duplicate()'),
            ("a state's owner is the state's of its maker in a negative state too", HIT_DEF, 'if proj == null or c.minus == 0 else c.player_no', 'if true else c.player_no'),
            ("air.juggle set as its maker's cost", HIT_DEF, 'elif ikemen and proj == null:', 'elif ikemen:'),
            # moved, and over
            ('held at a tick begun', PROJECTILE, '\tif ends: # pauseStatus', '\tif begins: # pauseStatus'),
            ('a Pause does not hold it', PROJECTILE, 'held = w.super_time > 0 or w.pause_time > 0', 'held = w.super_time > 0'),
            ('over in a hit pause too', PROJECTILE, 'if begins and not held and hit_pause == 0:', 'if begins and not held:'),
            ('over while held', PROJECTILE, 'if begins and not held and hit_pause == 0:', 'if begins and hit_pause == 0:'),
            ('not held on the tick after a hit', PROJECTILE, 'if held or hit_pause > 0 or frozen:', 'if held or hit_pause > 0:'),
            ('moves in a hit pause', PROJECTILE, 'if held or hit_pause > 0 or frozen:', 'if held or frozen:'),
            ('moves whichever way it faces', PROJECTILE, 'pos += Vector3(velocity.x * facing,', 'pos += Vector3(velocity.x,'),
            ('drawn where it is, between two ticks too', PROJECTILE, 'inter_pos = pos - (pos - old_pos) * Support.f32(1.0 - w.tick_interpolation(ends))', 'inter_pos = pos'),
            ('its old place kept', PROJECTILE, '\tif ends:\n\t\told_pos = pos\n', ''),
            ('its time over at -1', PROJECTILE, 'remove_time <= -2 and', 'remove_time <= -1 and'),
            ("its action's end not read", PROJECTILE, 'if remove_time == 0 or remove_time <= -2 and (anim == null or anim.loop_end):', 'if remove_time == 0:'),
            ("the screen's left edge not read", PROJECTILE, 'return pos.x < f.call(f.call(f.call(w.xmin - w.screen_left()) / local_scale) - float(edge_bound)) or \\', 'return \\'),
            ("the screen's right edge not read", PROJECTILE, '\t\t\tpos.x > f.call(f.call(f.call(w.xmax + w.screen_right()) / local_scale) + float(edge_bound)) or \\\n', ''),
            ("the stage's left end whichever way it goes", PROJECTILE, 'ahead < 0 and pos.x <', 'pos.x <'),
            ("the stage's right end whichever way it goes", PROJECTILE, 'ahead > 0 and pos.x >', 'pos.x >'),
            ('below the lower bound whichever way it goes', PROJECTILE, 'velocity.y > 0 and pos.y >', 'pos.y >'),
            ('above the upper bound whichever way it goes', PROJECTILE, 'velocity.y < 0 and pos.y <', 'pos.y <'),
            # met by another
            ('cancelled, and its owner not told', PROJECTILE, '\t\towner.set_proj_contact(self, PC_CANCEL)\n', '\t\tpass\n'),
            ('at one priority it costs a point', PROJECTILE, 'if priority > opp.priority:', 'if priority >= opp.priority:'),
            ('held after a meeting though over', PROJECTILE, 'maxi(0, hitdef.pausetime[0]) if hits > 0 else 0', 'maxi(0, hitdef.pausetime[0])'),
            ('held a tick less by a WinMUGEN character', PROJECTILE, 'maxi(0, hitdef.pausetime[0]) if hits > 0 else 0', 'maxi(0, hitdef.pausetime[0] - int(owner.char_data.mugen_version[0] == 0)) if hits > 0 else 0'),
            ('meets with what it hits with', PROJECTILE, 'and not clsn(2).is_empty()', 'and not clsn(1).is_empty()'),
            ('meets though over', PROJECTILE, 'return hits >= 0 and status == ACTIVE and', 'return hits >= 0 and'),
            ('two of one side that hit the other meet', PROJECTILE, 'hitdef.affectteam > 0 and opp.hitdef.affectteam > 0 and friendly or', 'false or'),
            ('two of two sides that hit their own meet', PROJECTILE, 'hitdef.affectteam < 0 and opp.hitdef.affectteam < 0 and not friendly', 'false'),
            ('the later one is not made to pay', WORLD, '\t\t\t\tq.cancel_hits(p)\n', ''),
            ('the later one pays as if met by one that has not', WORLD, '\t\t\t\tp.cancel_hits(q)\n\t\t\t\tq.cancel_hits(p)\n', '\t\t\t\tq.cancel_hits(p)\n\t\t\t\tp.cancel_hits(q)\n'),
            ('one over in this meeting meets no more', WORLD, '\t\t\tif p.hits < 0:\n\t\t\t\tbreak\n', '\t\t\tif not p.active():\n\t\t\t\tbreak\n'),
            # its tick
            ('a hit less for nobody met', PROJECTILE, '\tif contact:\n', '\tif true:\n'),
            ('its wait begins at 0', PROJECTILE, 'miss_left = maxi(0, miss_time)', 'miss_left = 0'),
            ('a wait below 0', PROJECTILE, 'miss_left = maxi(0, miss_time)', 'miss_left = miss_time'),
            ('its last hit takes it away though projremove is 0', PROJECTILE, 'if hits <= 0 and remove:', 'if hits <= 0:'),
            ('air.juggle asked at each hit', PROJECTILE, '\t\thitdef.air_juggle = 0\n', ''),
            ('its times count in a pause', PROJECTILE, '\tif held:\n\t\treturn\n\tif hit_pause > 0:', '\tif hit_pause > 0:'),
            ('its times count in a hit pause', PROJECTILE, '\t\tfrozen = true\n\t\treturn\n', '\t\tfrozen = true\n'),
            ('its hit pause does not hold the tick after', PROJECTILE, '\t\tfrozen = true\n', ''),
            ('its time does not count', PROJECTILE, '\t\tremove_time -= 1\n', '\t\tpass\n'),
            ('its wait does not count', PROJECTILE, '\t\tmiss_left -= 1\n', '\t\tpass\n'),
            # its action
            ('its action runs in a hit pause', PROJECTILE, 'owner.disabled or hit_pause > 0 or held', 'owner.disabled or held'),
            ('its action runs in a pause', PROJECTILE, 'owner.disabled or hit_pause > 0 or held', 'owner.disabled or hit_pause > 0'),
            ('its action runs a tick begun', PROJECTILE, '\tif ends:\n\t\tanim.action()\n', '\tif begins:\n\t\tanim.action()\n'),
            ('drawn as wide as it is, whichever way it faces', PROJECTILE, '_picture_scale * facing * scale.x', '_picture_scale * scale.x'),
            ('no new sprite on a frame that ends a tick', PROJECTILE, 'if begins or ends:', 'if begins:'),
            ('a spark drawn though its owner is out', WORLD, '\tfor e in players:\n\t\tif e.disabled:\n\t\t\tcontinue\n\t\tfor x in e.explods:', '\tfor e in players:\n\t\tfor x in e.explods:'),
            ('a common action as its own', PROJECTILE, 'return 1.0 if anim_ffx == "" or anim_ffx == "s" else _common_scale', 'return 1.0'),
            ('drawn behind the characters of its priority', DRAW_ORDER, 'while at > 0 and items[at - 1].priority >= item.priority:', 'while at > 0 and items[at - 1].priority >= item.priority + int(item.projectile != null):'),
            # whom it hits
            ('hits its owner', WORLD, 'if p.hits <= 0 or c.disabled or p.player_no == getter.player_no and getter.helper_index == 0 and getter.team_side == hd.teamside:', 'if p.hits <= 0 or c.disabled:'),
            ('hits though it has none left', WORLD, 'if p.hits <= 0 or c.disabled', 'if c.disabled'),
            ("hits though its owner is out", WORLD, 'if p.hits <= 0 or c.disabled or', 'if p.hits <= 0 or'),
            ('affectteam not read', WORLD, 'if hd.affectteam != 0 and (getter.team_side != hd.teamside) != (hd.affectteam > 0):', 'if false:'),
            ("guard distance measured from its owner", WORLD, '- f.call(p.pos.x * p.local_scale)) * p.facing', '- f.call(c.pos.x * c.local_scale)) * p.facing'),
            ('guard distance behind it as in front', WORLD, 'dist_x > f.call(-hd.guard_dist_x[1] * p.local_scale)', 'dist_x > f.call(-hd.guard_dist_x[0] * p.local_scale)'),
            ('no guard distance above it', WORLD, 'dist_y > f.call(-hd.guard_dist_y[0] * p.local_scale) and', 'dist_y > 0 and'),
            ('no guard distance below it', WORLD, 'dist_y < f.call(hd.guard_dist_y[1] * p.local_scale)', 'dist_y < 0'),
            ('guard distance whatever its depth', WORLD, '(dist_z == 0 or dist_z > f.call(-hd.guard_dist_z[0] * p.local_scale) and dist_z < f.call(hd.guard_dist_z[1] * p.local_scale))', 'true'),
            ('guard distance at the same depth alone', WORLD, '(dist_z == 0 or dist_z > f.call(-hd.guard_dist_z[0] * p.local_scale) and dist_z < f.call(hd.guard_dist_z[1] * p.local_scale))', 'dist_z == 0'),
            ('guard distance behind it in depth as before it', WORLD, 'dist_z > f.call(-hd.guard_dist_z[0]', 'dist_z > f.call(-hd.guard_dist_z[1]'),
            ('guard distance before it in depth as behind it', WORLD, 'dist_z < f.call(hd.guard_dist_z[1]', 'dist_z < f.call(hd.guard_dist_z[0]'),
            ('guard distance with no attribute', WORLD, 'if hd.attr > 0 and dist_x <', 'if dist_x <'),
            ("the juggle points asked of a MUGEN character's too, though hit before or not", WORLD, 'not c.char_data.mugen_character() and getter.hit_tmp < 2 or', 'getter.hit_tmp < 2 or'),
            ('the juggle points not asked', WORLD, 'if not can_juggle or getter.changing_state', 'if getter.changing_state'),
            ('hits one hit earlier in the pass', WORLD, 'getter.changing_state and (getter.get_hit or getter.act_tmp > 0) or', 'false or'),
            ('two of one player\'s hit on one tick', WORLD, 'ap_hit and hd.attr & HitDef.AT_AP != 0 or', 'false or'),
            ('hits in its hit pause', WORLD, 'p.hit_pause > 0 and not p.contact or', 'false or'),
            ('hits one alone, held by it', WORLD, 'p.hit_pause > 0 and not p.contact or', 'p.hit_pause > 0 or'),
            ('hits while it waits', WORLD, 'p.miss_left > 0 or hd.hitonce < 0', 'hd.hitonce < 0'),
            ("its owner's state type as its attribute's", WORLD, 'getter.hittable_by_char(c, hd, "", true)', 'getter.hittable_by_char(c, hd, c.state_type, true)'),
            ('hits with what it is met with', WORLD, 'projectile_clsn_check(p, 1, getter, hd.p2clsncheck)', 'projectile_clsn_check(p, 2, getter, hd.p2clsncheck)'),
            ("hits with its owner's HitDef", WORLD, 'HitResult.check(c, getter, p)', 'HitResult.check(c, getter)'),
            ('one of a player\'s keeps out the next player\'s', WORLD, '\t\t\tby = p.player_no\n\t\t\tap_hit = false\n', '\t\t\tby = p.player_no\n'),
            # what a hit leaves
            ("its owner's attack when it hits", HIT_RESULT, '\t\tattack_mul = proj.attack_mul\n', ''),
            ('measured from its owner', HIT_RESULT, '\t\tpos_diff = proj.pos - c.pos * Support.f32(c.local_scale / proj.local_scale)\n', ''),
            ("a HitOverride by its owner's state type", HIT_RESULT, '\t\tfrom = hd.attr & HitDef.ST_MASK\n', '\t\tpass\n'),
            ('missed with p2stateno by a HitOverride', HIT_RESULT, 'if proj == null and (hd.p1stateno', 'if (hd.p1stateno'),
            ("p1sprpriority given to its owner", HIT_RESULT, 'if proj == null and hd.p1sprpriority != HitDef.IERR:', 'if hd.p1sprpriority != HitDef.IERR:'),
            ('its hit faces as its owner', HIT_RESULT, 'c.facing if proj == null else proj.facing', 'c.facing'),
            ("its spark where a character's is", HIT_RESULT, '_spark_offset(c, getter, hd) if proj == null else _projectile_spark_offset(c, hd, proj, pos_diff)', '_spark_offset(c, getter, hd)'),
            ('its spark the way its owner faces', HIT_RESULT, 'hd.sparkxy[0] * proj.facing * c.facing * c.local_scale', 'hd.sparkxy[0] * c.local_scale'),
            ("its hit drops its owner's targets", HIT_RESULT, 'if proj == null and hd.hitonce > 0:', 'if hd.hitonce > 0:'),
            ("its owner's juggle cost", HIT_RESULT, '(hd.air_juggle if of_projectile else c.juggle)', 'c.juggle'),
            ("its owner's juggle cost spent", HIT_RESULT, '\t\tif not of_projectile:\n', '\t\tif true:\n'),
            ('its owner pushed off in a corner', HIT_RESULT, 'if hit_result > 0 and not of_projectile and getter.helper_index == 0:', 'if hit_result > 0 and getter.helper_index == 0:'),
            ('its owner pushed off a guard', HIT_RESULT, 'elif hit_result == 2 and proj == null and getter.helper_index == 0:', 'elif hit_result == 2 and getter.helper_index == 0:'),
            ('its owner turned by p1facing', HIT_RESULT, 'if not of_projectile and (hd.p1getp2facing', 'if (hd.p1getp2facing'),
            ('no numhits of a hit of it counted while its owner\'s own is of type None', HIT_RESULT, '(c.hitdef.air_type if getter.state_type == "A" else c.hitdef.ground_type)', '(hd.air_type if getter.state_type == "A" else hd.ground_type)'),
            ("a guard holds it for the hit's pause", HIT_RESULT, 'p.hitdef.guard_pausetime[0] if guarded else p.hitdef.pausetime[0]', 'p.hitdef.pausetime[0]'),
            ('a WinMUGEN character\'s held as long as any', HIT_RESULT, 'pause - int(c.char_data.mugen_version[0] == 0)', 'pause'),
            ('a guard told as a hit', HIT_RESULT, 'p.PC_GUARDED if guarded else p.PC_HIT', 'p.PC_HIT'),
            ('a hit of type None told as a guard', HIT_RESULT, 'var guarded := absi(hit_result) != 1', 'var guarded := hit_result != 1'),
            ("its owner's HitDef keeps the state type it had, though it lies down", RUNNER, '\telif e.hitdef.ltypehit:', '\telif false:'),
            # what its owner's triggers say
            ('ProjHitTime of any contact', ENTITY, 'return _proj_time(id_asked, proj_contact_type == Projectile.PC_HIT)', 'return _proj_time(id_asked, true)'),
            ('ProjGuardedTime of any contact', ENTITY, 'return _proj_time(id_asked, proj_contact_type == Projectile.PC_GUARDED)', 'return _proj_time(id_asked, true)'),
            ('ProjContactTime of a cancelled one too', ENTITY, 'return _proj_time(id_asked, proj_contact_type != Projectile.PC_CANCEL)', 'return _proj_time(id_asked, true)'),
            ('ProjCancelTime of any contact', ENTITY, 'return _proj_time(id_asked, proj_contact_type == Projectile.PC_CANCEL)', 'return _proj_time(id_asked, true)'),
            ('their id 0 as an id', ENTITY, 'id_asked > 0 and id_asked != proj_contact_id', 'id_asked != proj_contact_id'),
            ('NumProj counts those that are over', ENTITY, 'if p.owner == self and p.active() and', 'if p.owner == self and'),
            ('NumProjID of a negative id counts all', ENTITY, 'return _count_projectiles(maxi(id_asked, 0))', 'return _count_projectiles(id_asked)')):
        add('all three', path, 'shot: ' + label, (old, new))
    # the order they are kept and run in, caught by the same cases or by whole fights (probes 19, 22, 78 and 79)
    for label, path, *pairs in (
            ("a new one before its player's others", WORLD, ('projectiles[at - 1].player_no > p.player_no', 'projectiles[at - 1].player_no >= p.player_no')),
            ("a new one after everybody's", WORLD, ('projectiles[at - 1].player_no > p.player_no', 'false')),
            ('trades with those before it too', WORLD, ('for j in range(i + 1, projectiles.size()):', 'for j in projectiles.size():')),
            ('those that are over stay', WORLD, ('return not p.over)', 'return true)')),
            ('never trade', WORLD, ('\ttrade_projectiles()\n\tvar sorted', '\tvar sorted')),
            ('trade after the hits', WORLD, ('\ttrade_projectiles()\n\tvar sorted', '\tvar sorted'),
             ('\t\thit_detection_projectile(g)\n\t\tif check_halt():\n\t\t\treturn\n', '\t\thit_detection_projectile(g)\n\t\tif check_halt():\n\t\t\treturn\n\ttrade_projectiles()\n')),
            ("hit before the players' blows", WORLD, ('\tfor g in sorted:\n\t\thit_detection_player(g)\n', '\tfor g in run_order:\n\t\thit_detection_projectile(g)\n\tfor g in sorted:\n\t\thit_detection_player(g)\n')),
            ('never tick', WORLD, ('\t\tp.tick()\n', '\t\tpass\n')),
            ('stay in the next round', ENTITY, ('\tworld.remove_projectiles(self)\n', ''))):
        add('all three', path, 'shot: ' + label, *pairs)
    # its parameters and its triggers, in the two backends' tables and in the interpreter's
    PROJECTILE_GO = 'compiler/backend-godot/projectile.go'
    for name, field, other in (('projid', 'id', 'hits'), ('projremovetime', 'remove_time', 'miss_time'), ('projhits', 'hits', 'priority'),
                               ('projmisstime', 'miss_time', 'remove_time'), ('projpriority', 'priority', 'hits'),
                               ('projsprpriority', 'sprpriority', 'priority'), ('projedgebound', 'edge_bound', 'stage_bound'),
                               ('projstagebound', 'stage_bound', 'edge_bound')):
        add(PF, PROJECTILE_GO, f'shot: {name} as {other}', (f'"{name}": {{"{field}"}}', f'"{name}": {{"{other}"}}'))
        add('interpreter', CTRL, f'shot: {name} as {other}', (f'Op.projectile_{name}:\n\t\t\t\tshot.{field} =', f'Op.projectile_{name}:\n\t\t\t\tshot.{other} ='))
    for label, old, new in (
            ('projheightbound the other way round', '{"height_bound.x", "height_bound.y"}', '{"height_bound.y", "height_bound.x"}'),
            ('velocity the other way round', '{"velocity.x", "velocity.y", "velocity.z"}', '{"velocity.y", "velocity.x", "velocity.z"}'),
            ('offset the other way round', '{"offset.x", "offset.y", "offset.z"}', '{"offset.y", "offset.x", "offset.z"}'),
            ('projscale the other way round', '{"scale.x", "scale.y"}', '{"scale.y", "scale.x"}'),
            ("projshadow's red for its blue", '{"shadow.x", "shadow.y", "shadow.z"}', '{"shadow.z", "shadow.y", "shadow.x"}'),
            ('projremove not', '[]string{"remove"}', '[]string{"contact"}'),
            ('postype P1 always', 'at+"postype = %q", oneFlag(p, 0)', 'at+"postype = %q", "P1"'),
            ('projanim without its number', 'textLit(prefixOf(p)), code)', 'textLit(prefixOf(p)), "0")'),
            ("its HitDef's parameters given to its owner's", 'f.hitDefParam(p, at+"hitdef.",', 'f.hitDefParam(p, "e.hitdef.",'),
            ('never finished', 'f.w.line("e.proj_end()")', 'f.w.line("pass")'),
            ('one more than its limit', 'f.w.line("if e.proj_begin():")', 'f.w.line("e.proj_begin()")\n\tf.w.line("if true:")')):
        add(PF, PROJECTILE_GO, 'shot: ' + label, (old, new))
    for label, old, new in (
            ('projheightbound the other way round', 'shot.height_bound[i] =', 'shot.height_bound[1 - i] ='),
            ('velocity the other way round', 'shot.velocity[i] =', 'shot.velocity[1 - i] ='),
            ('offset the other way round', 'shot.offset[i] =', 'shot.offset[1 - i] ='),
            ('projscale the other way round', 'shot.scale[i] =', 'shot.scale[1 - i] ='),
            ("projshadow's red for its blue", 'shot.shadow[i] =', 'shot.shadow[2 - i] ='),
            ('projremove not', 'shot.remove = Exp.eval_b(v[0], c)', 'pass'),
            ('postype P1 always', 'shot.postype = POSTYPES[Exp.eval_i(v[0], c)]', 'shot.postype = "P1"'),
            ('projanim without its number', 'shot.set_anim(v[0].get_string_from_utf8(), Exp.eval_i(v[1], c))', 'shot.set_anim(v[0].get_string_from_utf8(), 0)'),
            ("its HitDef's parameters given to its owner's", '_hit_def_param(shot.hitdef, p, c, crun, "Projectile")', '_hit_def_param(crun.hitdef, p, c, crun, "Projectile")'),
            ('never finished', '\tcrun.proj_end()\n', '\tpass\n')):
        add('interpreter', CTRL, 'shot: ' + label, (old, new))
    # a place taken from another's: whom the surroundings hear of, and when
    for form, path, label, *pairs in (
            ('plain', GODOT_GO, 'nobody named', ('case a == "y" && f.otherX && f.otherY != "":', 'case false:')),
            ('plain', GODOT_GO, 'whatever x reads', ('case a == "y" && f.otherX && f.otherY != "":', 'case a == "y" && f.otherY != "":')),
            ('plain', LOWER, 'the last one read', ('if y == "" && isPos(n.Body, "y") {', 'if isPos(n.Body, "y") {')),
            ('plain', LOWER, 'kept past the way it was read on', ('defer func() { f.otherX, f.otherY = x, y }()', 'defer func() {}()')),
            ('fallback', GODOT_GO, 'nobody named', ('case a == "y" && f.fbPlaced:', 'case false:')),
            ('fallback', GODOT_GO, 'whatever x reads', ('null if other_x == null else other_y)', 'other_y)')),
            ('fallback', GODOT_GO, "the last controller's", ('f.w.line("other_y = null")', 'f.w.line("pass")')),
            ('fallback', FALLBACK, 'the last one read', ('"other_y = %s if other_y == null else other_y"', '"other_y = %s"')),
            (PF, LOWER, 'by the other axis', ('body.Arg == axis', 'body.Arg != axis')),
            ('interpreter', CTRL, 'nobody named', ('crun.pos_set_y_by(v, null if Exp.other_x == null else Exp.other_y)', 'crun.pos_set_y(v)')),
            ('interpreter', CTRL, 'whatever x reads', ('null if Exp.other_x == null else Exp.other_y', 'Exp.other_y')),
            ('interpreter', CTRL, "the last controller's x", ('\tExp.other_x = null\n', '')),
            ('interpreter', CTRL, "the last controller's y", ('\tExp.other_y = null\n', '')),
            ('interpreter', EXP, 'the last one read', ('if c != oc and other_y == null:', 'if c != oc:')),
            ('interpreter', EXP, 'he himself, in y', ('if c != oc and other_y == null:', 'if other_y == null:')),
            ('interpreter', EXP, 'he himself, in x', ('\t\t\t\tif c != oc:\n\t\t\t\t\tother_x = c', '\t\t\t\tif true:\n\t\t\t\t\tother_x = c')),
            ('all three', ENTITY, 'by himself', ('if other != null and other != self:', 'if other != null:')),
            ('all three', ENTITY, 'the height from his own ground', ('\t\t_set_y(v + world.environment.placed_by(self, other))\n', '\t\tpos_set_y(v)\n\t\tworld.environment.placed_by(self, other)\n')),
            ('all three', ENTITY, 'whose place it is not asked', ('\t\t_set_y(v + world.environment.placed_by(self, other))\n', '\t\tpos_set_y(v)\n')),
            ('all three', FIGHT_ENV, "a fight's height from 0", ('\treturn entity.ground_y\n', '\treturn 0.0\n')),
            ('all three', ENTITY, 'a height of his own not said', ('\tworld.environment.places_itself(self)\n', ''))):
        add(form, path, 'placed: ' + label, *pairs)
    for name, method, other in (('Cancel', 'proj_cancel_time', 'proj_hit_time'), ('Contact', 'proj_contact_time_of', 'proj_hit_time'),
                                ('Guarded', 'proj_guarded_time', 'proj_hit_time'), ('Hit', 'proj_hit_time', 'proj_contact_time_of')):
        add(PF, TRIGGERS, f'shot: Proj{name}Time as {other}', (f'method: "{method}"', f'method: "{other}"'))
        add('interpreter', EXP, f'shot: Proj{name}Time as {other}', (f'time = c.{method}(of)', f'time = c.{other}(of)'))

    # the helpers, held against probes 80 and 16 (TestHelperProbe, TestHelperProbeFirst)
    for label, old, new in (
            ('never made', 'if e.helper_begin():', 'if false:'),
            ('stateno as the id', 'at + "state_no = %s"', 'made + "helper_id = %s"'),
            ('id as the stateno', 'made + "helper_id = %s"', 'at + "state_no = %s"'),
            ('facing left out', 'at + "facing = %s"', '"pass # %s"'),
            ('ownpal left out', 'made + "own_palette = %s"', '"pass # %s"'),
            ('pausemovetime for a super pause', 'made + "pause_move_time = %s"', 'made + "super_move_time = %s"'),
            ('supermovetime for a pause', 'made + "super_move_time = %s"', 'made + "pause_move_time = %s"'),
            ('pos the other way round', 'at + "pos.x = %s", at + "pos.y = %s"', 'at + "pos.y = %s", at + "pos.x = %s"'),
            ("keyctrl's first alone", '[]string{key, key, key}', '[]string{key}'),
            ('postype P1 always', 'at+"postype = %q", oneFlag(p, 0)', 'at+"postype = %q", "P1"'),
            ("the head's place the other way round", '`.x", %s)`, at + `size("` + name + `.y", %s)`', '`.y", %s)`, at + `size("` + name + `.x", %s)`'),
            ('size.proj.doscale left out', 'at + `size("size.proj.doscale", %s)`', '"pass # %s"'),
            ('the other sizes left out', 'at + `size("` + sizeName(p.Name) + `", %s)`', '"pass # %s"'),
            ('never finished', 'f.w.line("e.helper_end()")', 'f.w.line("pass")'),
            ("a bind's time left out", '"e.tg_time = %s"', '"pass # %s"'),
            ("a bind's facing left out", '"e.set_bind_facing(%s)"', '"pass # %s"'),
            ("a bind's pos the other way round", '"e.tg_pos.x = %s", "e.tg_pos.y = %s"', '"e.tg_pos.y = %s", "e.tg_pos.x = %s"'),
            ('to the root as to the parent', '"BindToRoot": "bind_to_root"', '"BindToRoot": "bind_to_parent"'),
            ('to the parent as to the root', '"BindToParent": "bind_to_parent"', '"BindToParent": "bind_to_root"')):
        add(PF, HELPER_GO, 'helper: ' + label, (old, new))
    for label, path, *pairs in (
            ('DestroySelf goes on in its state', GODOT_GO, ('f.w.line("if e.destroy_self():")', 'f.w.line("if e.destroy_self() and false:")')),
            ('ParentVarSet its own', GODOT_GO, ('f.search(of, "e.parent()")', 'f.search(of, "e")')),
            ("ParentVarSet the root's", GODOT_GO, ('f.search(of, "e.parent()")', 'f.search(of, "e.root()")')),
            ("AttackMulSet left out", GODOT_GO, ('f.w.line("e.attack_mul.fill(%s)", code)', 'f.w.line("pass # %s", code)')),
            ('PalFX without its own', 'compiler/backend-godot/effects.go', ('f.w.line("if e.own_palette:")', 'f.w.line("if true:")')),
            ('LifeMax as Life', TRIGGERS, ('e + ".life_max"', 'e + ".life"'))):
        add(PF, path, 'helper: ' + label, *pairs)
    add('plain', LOWER, 'helper: parent as root', ('f.search(n.Name, cx.ent+"."+n.Name+"()")', 'f.search(n.Name, cx.ent+".root()")'))
    add('plain', LOWER, 'helper: root as parent', ('f.search(n.Name, cx.ent+"."+n.Name+"()")', 'f.search(n.Name, cx.ent+"."+map[string]string{"p2": "p2", "parent": "parent", "root": "parent"}[n.Name]+"()")'))
    add('plain', LOWER, "helper: one that may be itself read as another's", (' || strings.HasPrefix(local, "helper")', ''))
    add('fallback', FALLBACK, 'helper: parent as root', ('f.w.line("%s = %s.%s()", local, cx.ent, local)', 'f.w.line("%s = %s.root()", local, cx.ent)'))
    add('fallback', FALLBACK, 'helper: root as parent', ('f.w.line("%s = %s.%s()", local, cx.ent, local)', 'f.w.line("%s = %s.%s()", local, cx.ent, map[string]string{"p2": "p2", "parent": "parent", "root": "parent"}[local])'))
    for label, path, *pairs in (
            ('parent as root', EXP, ('c = c.parent() if opc == Op.OC_parent else c.root()', 'c = c.root()')),
            ('root as parent', EXP, ('c = c.parent() if opc == Op.OC_parent else c.root()', 'c = c.parent()')),
            ('LifeMax as Life', EXP, ('push_i(oc.life_max)', 'push_i(oc.life)')),
            ("a size of its character's", EXP, ('c.size_of(key)', 'c.char_data.constants[key]')),
            *((f'const(size.{x}) as {y}', EXP, (f'_size(c, oc, "size.{x}")', f'_size(c, oc, "size.{y}")')) for x, y in (
                ('ground.back', 'ground.front'), ('ground.front', 'ground.back'), ('air.back', 'air.front'), ('air.front', 'air.back'),
                ('height', 'ground.front'), ('head.pos.x', 'mid.pos.x'), ('head.pos.y', 'mid.pos.y'), ('mid.pos.x', 'head.pos.x'),
                ('mid.pos.y', 'head.pos.y'), ('shadowoffset', 'height'))),
            ('never made', CTRL, ('not crun.helper_begin()', 'true')),
            ('postype P1 always', CTRL, ('Op.helper_postype:\n\t\t\t\tmade.postype = POSTYPES[Exp.eval_i(v[0], c)]', 'Op.helper_postype:\n\t\t\t\tmade.postype = "P1"')),
            ('ownpal left out', CTRL, ('made.entity.own_palette = Exp.eval_b(v[0], c)', 'pass')),
            ('stateno as the id', CTRL, ('made.state_no = Exp', 'made.entity.helper_id = Exp')),
            ('id as the stateno', CTRL, ('made.entity.helper_id = Exp', 'made.state_no = Exp')),
            ('facing left out', CTRL, ('made.facing = Exp.eval_i(v[0], c)', 'pass')),
            ('pausemovetime for a super pause', CTRL, ('made.entity.pause_move_time = Exp', 'made.entity.super_move_time = Exp')),
            ('supermovetime for a pause', CTRL, ('made.entity.super_move_time = Exp', 'made.entity.pause_move_time = Exp')),
            ('pos the other way round', CTRL, ('made.pos[i] =', 'made.pos[[1, 0, 2][i]] =')),
            ("keyctrl's first alone", CTRL, ('\t\t\t\tfor x in v:\n\t\t\t\t\tmade.key_control', '\t\t\t\tfor x in [v[0]]:\n\t\t\t\t\tmade.key_control')),
            ("the head's place the other way round", CTRL, ('"xy"[i]], Exp', '"yx"[i]], Exp')),
            ("the middle's place as the head's", CTRL, ('"head" if p[0] == Op.helper_size_head_pos else "mid"', '"head"')),
            ('size.proj.doscale left out', CTRL, ('made.size("size.proj.doscale", Exp.eval_i(v[0], c))', 'pass')),
            ('the other sizes left out', CTRL, ('made.size(HELPER_SIZES[p[0]], Exp.eval_f(v[0], c))', 'pass')),
            ('never finished', CTRL, ('\tcrun.helper_end()\n', '\tpass\n')),
            ('DestroySelf goes on in its state', CTRL, ('\t\t\treturn c.destroy_self()\n', '\t\t\tc.destroy_self()\n')),
            ("a bind's time left out", CTRL, ('\t\t\tOp.bindToParent_time:\n\t\t\t\tcrun.tg_time = Exp.eval_i(p[1][0], c)', '\t\t\tOp.bindToParent_time:\n\t\t\t\tpass')),
            ("a bind's facing left out", CTRL, ('crun.set_bind_facing(Exp.eval_i(p[1][0], c))', 'pass')),
            ("a bind's pos the other way round", CTRL, ('\t\t\tOp.bindToParent_pos:\n\t\t\t\tfor i in p[1].size():\n\t\t\t\t\tcrun.tg_pos[i]', '\t\t\tOp.bindToParent_pos:\n\t\t\t\tfor i in p[1].size():\n\t\t\t\t\tcrun.tg_pos[[1, 0, 2][i]]')),
            ('to the parent as to the root', CTRL, ('\t\tcrun.bind_to_parent()\n', '\t\tcrun.bind_to_root()\n')),
            ('to the root as to the parent', CTRL, ('\t\tcrun.bind_to_root()\n', '\t\tcrun.bind_to_parent()\n')),
            ('ParentVarSet its own', CTRL, ('\t\tcrun = crun.parent()\n', '\t\tpass\n')),
            ("ParentVarSet the root's", CTRL, ('\t\tcrun = crun.parent()\n', '\t\tcrun = crun.root()\n')),
            ('ParentVarAdd as ParentVarSet', CTRL, ('sc_type % 2 == 1', 'sc_type == 1')),
            ('AttackMulSet left out', CTRL, ('c.attack_mul.fill(Exp.eval_f(p[1][0], c))', 'pass')),
            ('PalFX without its own', CTRL, ('crun == null or not crun.own_palette:', 'crun == null:')),
            ):
        add('interpreter', path, 'helper: ' + label, *pairs)
    for label, path, *pairs in (
            # how it is made
            ('one more than may be', ENTITY, ('if world.helpers[player_no].size() >= world.helper_max:', 'if world.helpers[player_no].size() > world.helper_max:')),
            ('its root the parent of all', ENTITY, ('\th.parent_id = id\n', '\th.parent_id = root_or_self().id\n')),
            ("the root's sizes", ENTITY, ('h.own_sizes = own_sizes.duplicate()', 'h.own_sizes = {}')),
            ('explods of its own', ENTITY, ('\th.explods = root_or_self().explods\n', '')),
            ("in its maker's units always", ENTITY, ('\tif minus == -2 or minus == -4:\n', '\tif false:\n')),
            ("in its character's units always", ENTITY, ('\tif minus == -2 or minus == -4:\n', '\tif true:\n')),
            ('no control', ENTITY, ('StateRunner.change_state(h, helper.state_no, 0, 1, char_data)', 'StateRunner.change_state(h, helper.state_no, 0, 0, char_data)')),
            ('its first turn unprepared', ENTITY, ('\th.helper_id = maxi(0, h.helper_id)\n\tStateRunner.action_prepare(h)\n', '\th.helper_id = maxi(0, h.helper_id)\n')),
            ("an effect of its own always", ENTITY, ('\tif not h.own_palette:\n\t\th.palfx = palfx\n', '\tif not h.own_palette:\n')),
            ("never bright with its maker", ENTITY, ('\t\th.ignore_darken_time = ignore_darken_time\n', '')),
            ("before everybody's turn", WORLD, ('\trun_order.append(h)\n', '\trun_order.insert(0, h)\n')),
            ('postype P2 as P1', HELPER, ('var by = c if postype == "P1" else c.p2()', 'var by = c')),
            ('front as back', HELPER, ('("Front" if c.facing > 0 else "Back")', '("Back" if c.facing > 0 else "Front")')),
            ('right as left', HELPER, ('postype == "Right" or postype == (', 'postype == "Left" or postype == (')),
            ("left and right by its maker's side", HELPER, (' or postype == "Left" or postype == "Right"', '')),
            ('facing 1 always', HELPER, ('-1.0 if facing < 0 else 1.0', '1.0')),
            ("not turned as who it is put by", HELPER, ('\t\t\t\tturned *= by.facing\n', '')),
            ("not turned as its maker at the front", HELPER, ('\t\t\t\tturned *= c.facing\n', '')),
            ('its place not the drawn one', HELPER, ('entity.set_pos_x(at.x, true)', 'entity.set_pos_x(at.x, false)')),
            # who runs what
            ('-3 always', RUNNER, ('(e.player_type or e.runs_minus_3)', 'true')),
            ('-3 never', RUNNER, ('(e.player_type or e.runs_minus_3)', 'e.player_type')),
            ('-2 always', RUNNER, ('if e.player_type or e.runs_minus_2:', 'if true:')),
            ('-2 never', RUNNER, ('if e.player_type or e.runs_minus_2:', 'if e.player_type:')),
            ('keyctrl 2 as 3', HELPER, ('entity.runs_minus_2 = true', 'entity.runs_minus_3 = true')),
            ('keyctrl 3 as 2', HELPER, ('entity.runs_minus_3 = true', 'entity.runs_minus_2 = true')),
            ('keyctrl 1 left out', HELPER, ('entity.key_ctrl = true', 'pass')),
            ('its commands not stepped', WORLD, ('\t\t\t_update_commands(h, e.input_held)\n', '\t\t\tpass\n')),
            ("the root's commands stepped twice", WORLD, ('if e.commands == null or not e.own_commands:', 'if e.commands == null:')),
            ("its first tick's held by a pause", RUNNER, ('\tif e.fresh: # a helper on the tick it is made\n\t\te.pause_bool = false\n\telif', '\tif')),
            ('its commands never taken', RUNNER, ('\tif e.fresh:\n\t\te.take_commands()\n', '')),
            ("a player's commands of the other's name not known", ENTITY, ('\t\tif p != r:\n\t\t\tadd_others_commands(p)\n', '\t\tpass\n')),
            # how it ends
            ('a player ends itself', ENTITY, ('\tif helper_index == 0:\n\t\treturn false\n\tdestroyed = true\n', '\tdestroyed = true\n')),
            ('never gone', WORLD, ('\t\t\tif run_order[i].destroyed:\n', '\t\t\tif false:\n')),
            ('gone but still counted', WORLD, ('\thelpers[h.player_no].erase(h)\n', '')),
            ('gone but still in the order', WORLD, ('\trun_order.erase(h)\n', '')),
            ('its targets not let go', WORLD, ('\texit_target(h)\n\t_let_go(h)\n', '\texit_target(h)\n')),
            ('nobody loses it as a target', WORLD, ('\texit_target(h)\n\t_let_go(h)\n', '\t_let_go(h)\n')),
            ('there in the next round', WORLD, ('\t\t_destroy_helpers(e)\n', '\t\tpass\n')),
            ('one that ends still counted', ENTITY, ('\t\tif not h.destroyed and (id_asked <= 0 or h.helper_id == id_asked):\n\t\t\tn += 1\n', '\t\tif id_asked <= 0 or h.helper_id == id_asked:\n\t\t\tn += 1\n')),
            ('counted whatever its id', ENTITY, ('\t\tif not h.destroyed and (id_asked <= 0 or h.helper_id == id_asked):\n\t\t\tn += 1\n', '\t\tif not h.destroyed:\n\t\t\tn += 1\n')),
            ('one that ends still found', ENTITY, ('\t\tif not h.destroyed and (id_asked <= 0 or h.helper_id == id_asked):\n\t\t\tif count == idx:\n\t\t\t\treturn h\n', '\t\tif id_asked <= 0 or h.helper_id == id_asked:\n\t\t\tif count == idx:\n\t\t\t\treturn h\n')),
            ("no parent once it ends", ENTITY, ('return world.entity_by_id(parent_id) if helper_index', 'return world.player_by_id(parent_id) if helper_index')),
            ('found by its id once it ends', WORLD, ('if e == null or e.disabled or e.destroyed else e', 'if e == null or e.disabled else e')),
            # what holds it
            ('held a tick late', WORLD, ('\tif e.bind_to_id >= 0 and not e.pause_bool and not e.is_target_bound():\n\t\te.update_binding()\n', '')),
            ('held in a pause too', WORLD, ('if e.bind_to_id >= 0 and not e.pause_bool and not e.is_target_bound():', 'if e.bind_to_id >= 0 and not e.is_target_bound():')),
            ('held a tick too long', ENTITY, ('if bind_to_id < 0 or bind_time == 0:', 'if bind_to_id < 0:')),
            ("its holder's facing not taken", ENTITY, ('\tif bind_facing != 0:\n\t\tset_facing(bt.facing * bind_facing)\n', '')),
            ('turned without its speed', ENTITY, ('\t\tset_facing(bt.facing * bind_facing)\n', '\t\tfacing = bt.facing * bind_facing\n')),
            ('left behind by a push', WORLD, ('\trebind_if_pushed()\n', '')),
            ('put back though it was pushed too', WORLD, ('holder.pushed and not e.pushed:', 'holder.pushed:')),
            ('put back though nobody was pushed', WORLD, ('holder.pushed and not e.pushed:', 'not e.pushed:')),
            # what is its player's
            ('power of its own', ENTITY, ('\treturn power_owner().power\n', '\treturn power\n')),
            ("explods counted whoever's", ENTITY, ('if x.id >= 0 and x.owner_id == id and (', 'if x.id >= 0 and (')),
            ("explods removed whoever's", ENTITY, ('if explods[i].id >= 0 and explods[i].owner_id == id and (', 'if explods[i].id >= 0 and (')),
            ('explods end with it', EXPLOD, ('\t\theld = _is_held(c, world)\n', '\t\tif c == null:\n\t\t\treturn false\n\t\theld = _is_held(c, world)\n')),
            ('an effect stepped by all who share it', WORLD, ('\t\tif e.own_palette: # one that several share is stepped once\n', '\t\tif true:\n')),
            ("a size of its character's", ENTITY, ('return own_sizes[what] if own_sizes.has(what) else float', 'return float')),
            ('a size not in its units', ENTITY, ('Support.f32(own_sizes[what] * ratio) if scale != char_data.local_scale and what in CharData.SCALED else own_sizes[what]', 'own_sizes[what]')),
            ('its first box in the units it is made in', ENTITY, ('\tsize_width = [b[2], -b[0]]\n\tsize_height = [-b[1], b[3]]\n\tedge_width = [0.0, 0.0]\n', '\treset_size()\n')),
            ('IsHelper whatever the id', ENTITY, ('\t\treturn helper_id == id_asked\n', '\t\treturn true\n')),
            # what it hits and what hits it, held against probe 82 (TestHelperHitProbe) and Bola's Demi (TestBolaWorld83a to 83e)
            ('one that is hit gets power', HIT_RESULT, ('\tif getter.helper_index == 0:\n\t\tghv.power +=', '\tif true:\n\t\tghv.power +=')),
            ('who hits one is pushed back', HIT_RESULT, ('if hit_result > 0 and not of_projectile and getter.helper_index == 0:', 'if hit_result > 0 and not of_projectile:')),
            ('who hits one that guards is pushed back', HIT_RESULT, ('elif hit_result == 2 and proj == null and getter.helper_index == 0:', 'elif hit_result == 2 and proj == null:')),
            ("its target is its player's", HIT_RESULT, ('\t\tc.add_target(getter.id)\n', '\t\tc.root_or_self().add_target(getter.id)\n')),
            ("its juggle points are its player's", HIT_RESULT, ('ghv.add_id(c.id,', 'ghv.add_id(c.root_or_self().id,')),
            ('a second blow refused after its own player too', HIT_RESULT, ('if getter.changing_state and getter.state_owner_player_no() != hd.state_pn:', 'if getter.changing_state:')),
            ('its first fall in the units of its character', ENTITY, ('\th.ghv.reset_in(1.0)\n', '')),
            ('it stays on the list of whom it hit as it ends', WORLD, ('\t\t\tt.ghv.drop_player_id(e.id)\n', '')),
            ('its KO throws it as a player', HIT_RESULT, ('\tif getter.helper_index != 0: # kovelocity (3517, 3521)\n\t\treturn\n', '')),
            ('dead by its own LifeAdd it falls', WORLD, ('if not e.changing_state and e.helper_index == 0 and e.move_type != "H":', 'if not e.changing_state and e.move_type != "H":')),
            ('its death wins the round', ENTITY, ('if life != 0 or not player_type or team_side == 0 or not alive() or helper_index != 0:', 'if life != 0 or team_side == 0 or not alive():')),
            ):
        add('all three', path, 'helper: ' + label, *pairs)

    # a helper's projectile, one's own side, and the small readers of probe 84
    for label, path, *pairs in (
            ("a helper's projectile its own", PROJECTILE, ('owner = c.root_or_self()', 'owner = c')),
            ("a helper's projectile with its player's attack", PROJECTILE, ('attack_mul = c.attack_mul.duplicate()', 'attack_mul = c.root_or_self().attack_mul.duplicate()')),
            ("a helper's projectile in its player's palette effect", PROJECTILE, ('palfx = c.palfx', 'palfx = c.root_or_self().palfx')),
            ("a projectile drawn in its owner's palette effect", DRAW_ORDER, ('return entity.palfx if projectile == null else projectile.palfx', 'return entity.palfx')),
            ("a helper's projectile scaled as its character says", ENTITY, ('if size_of("size.proj.doscale") != 0:', 'if char_data.constants["size.proj.doscale"] != 0:')),
            ("a helper's projectile by its character's size", ENTITY, ('var size := Vector2(size_of("size.xscale"), size_of("size.yscale"))\n\tif size_of("size.proj', 'var size := Vector2(char_data.constants["size.xscale"], char_data.constants["size.yscale"])\n\tif size_of("size.proj')),
            ("a projectile's hit by whoever fired it", HIT_DEF, ('\t\tplayerid = proj.owner.id\n', '')),
            ("a player's place for his helper's projectile", ENTITY, ('\tp.place(self)\n', '\tp.place(root_or_self())\n')),
            ("a projectile spares a helper of its player's as it spares him", WORLD, ('p.player_no == getter.player_no and getter.helper_index == 0 and getter.team_side == hd.teamside', 'p.player_no == getter.player_no and getter.team_side == hd.teamside')),
            ("a projectile hits its own player", WORLD, ('p.hits <= 0 or c.disabled or p.player_no == getter.player_no and getter.helper_index == 0 and getter.team_side == hd.teamside', 'p.hits <= 0 or c.disabled')),
            ('a blow hits the other side alone', WORLD, ('if c.hitdef.affectteam != 0 and (getter.team_side != c.hitdef.teamside) != (c.hitdef.affectteam > 0):', 'if getter.team_side == c.hitdef.teamside:')),
            ("a blow for one's own side hits both", WORLD, ('if c.hitdef.affectteam != 0 and (getter.team_side != c.hitdef.teamside) != (c.hitdef.affectteam > 0):', 'if c.hitdef.affectteam > 0 and getter.team_side == c.hitdef.teamside:')),
            ('nojugglecheck not asked for a blow', WORLD, ('var can_juggle: bool = c.no_juggle_check or c.juggle <=', 'var can_juggle: bool = c.juggle <=')),
            ('nojugglecheck not asked for a projectile', WORLD, ('var can_juggle: bool = c.no_juggle_check or not c.char_data', 'var can_juggle: bool = not c.char_data')),
            ('nojugglecheck takes the points all the same', HIT_RESULT, ('\t\tif not c.no_juggle_check:\n', '\t\tif true:\n')),
            ('a blow with nojugglecheck keeps its cost', HIT_RESULT, ('\t\tif not of_projectile:\n\t\t\tc.juggle = 0\n', '\t\tif not of_projectile and not c.no_juggle_check:\n\t\t\tc.juggle = 0\n')),
            ('nojugglecheck stays', RUNNER, ('\t\te.no_juggle_check = false\n', '')),
            ('PlayerIDExist of one who has ended', ENTITY, ('return world.player_by_id(id_asked) != null', 'return world.entity_by_id(id_asked) != null')),
            ('the second side is the home one', WORLD, ('var home_side := 1 #', 'var home_side := 2 #')),
            ):
        add('all three', path, 'side: ' + label, *pairs)
    for label, path, *pairs in (
            ('HitVel x whichever way he looks', TRIGGERS, ('".ghv.xvel * " + e + ".facing" }', '".ghv.xvel" }')),
            ('HitVel y as x', TRIGGERS, ('"HitVel y":               {k: kFloat, read: func(e string) string { return e + ".ghv.yvel" }', '"HitVel y":               {k: kFloat, read: func(e string) string { return e + ".ghv.xvel" }')),
            ('recovertime as that of a fall', TRIGGERS, ('// MUGEN\'s name for the same (compiler.go 2601)\n\t\tread: func(e string) string { return e + ".ghv.down_recovertime" }}', '//\n\t\tread: func(e string) string { return e + ".ghv.fall_recovertime" }}')),
            ('IsHomeTeam of the other side', TRIGGERS, ('".team_side == " + e + ".world.home_side"', '".team_side != " + e + ".world.home_side"')),
            ('PlayerIDExist as NumHelper', TRIGGERS, ('k: kBool, lo: 0, hi: 1, method: "player_id_exist"', 'k: kInt, lo: 0, hi: maxI32, method: "num_helper"')),
            ('PlayerIDExist of nothing is 0', TRIGGERS, ('method: "player_id_exist", undef: true}', 'method: "player_id_exist"}')),
            ('nojugglecheck as unguardable', GODOT_GO, ('"nojugglecheck": "no_juggle_check"', '"nojugglecheck": "unguardable"')),
            ):
        add(PF, path, 'side: ' + label, *pairs)
    for label, path, *pairs in (
            ('HitVel x whichever way he looks', EXP, ('c.ghv.xvel * c.facing * ', 'c.ghv.xvel * ')),
            ('HitVel y as x', EXP, ('\t\t\tOp.OC_hitvel_y:\n\t\t\t\tpush_f(Support.f32(c.ghv.yvel', '\t\t\tOp.OC_hitvel_y:\n\t\t\t\tpush_f(Support.f32(c.ghv.xvel')),
            ('recovertime as that of a fall', EXP, ('push_i(c.ghv.down_recovertime)', 'push_i(c.ghv.fall_recovertime)')),
            ('IsHomeTeam of the other side', EXP, ('push_b(c.team_side == c.world.home_side)', 'push_b(c.team_side != c.world.home_side)')),
            ('PlayerIDExist turned round', EXP, ('push_b(c.player_id_exist(pop().to_i()))', 'push_b(not c.player_id_exist(pop().to_i()))')),
            ('PlayerIDExist of nothing is 0', EXP, ('if not top().is_undefined():\n\t\t\t\t\tpush_b(c.player_id_exist(', 'if true:\n\t\t\t\t\tpush_b(c.player_id_exist(')),
            ('nojugglecheck as unguardable', CTRL, ('\t\t\t\t\t\tcrun.no_juggle_check = enable\n', '\t\t\t\t\t\tcrun.unguardable = enable\n')),
            ('nojugglecheck by a number not its own', CTRL, ('const ASF_NOJUGGLECHECK := 16', 'const ASF_NOJUGGLECHECK := 32')),
            ("a blow's side not read", CTRL, ('\t\t\thd.affectteam = Exp.eval_i(v[0], c)\n', '\t\t\tpass\n')),
            ):
        add('interpreter', path, 'side: ' + label, *pairs)
    # the brackets of written code (probes 85 and 86): where they go, and the order of the operators
    for label, *pair in (
            ('none after an operator', 'code = beside(code, p, true)', 'code = texts[i]'),
            ('none before an operator', 'case p > pAtom, right[0] == ".", right[0] == "[":\n\t\t\t\tcode = beside(code, p, false)',
             'case p > pAtom, right[0] == ".", right[0] == "[":\n\t\t\t\tcode = texts[i]'),
            ('none round one of two inside one of two', 'if loosest(code) > pUnary {', 'if false {'),
            ('none on the right of an operator as tight', 'q == p && (right || ', 'q == p && ('),
            ('a sum as tight as a product', '\t\treturn pAdd\n', '\t\treturn pMul\n'),
            ('a product as loose as a sum', '\t\treturn pMul\n', '\t\treturn pAdd\n'),
            ('a comparison as tight as a sum', '\t\treturn pCmp\n', '\t\treturn pAdd\n'),
            ('& as tight as a product', '\t\treturn pBitAnd\n', '\t\treturn pMul\n'),
            ('^ as tight as a product', '\t\treturn pBitXor\n', '\t\treturn pMul\n'),
            ('| as tight as a product', '\t\treturn pBitOr\n', '\t\treturn pMul\n'),
            ('or as tight as and', '\t\treturn pOr\n', '\t\treturn pAnd\n'),
            ('and as tight as a comparison', '\t\treturn pAnd\n', '\t\treturn pAdd\n'),
            ('one of two as tight as a product', 'case "if", "else", "<<", ">>":\n\t\treturn pTernary', 'case "if", "else", "<<", ">>":\n\t\treturn pMul'),
            ):
        add('plain', BRACKETS, 'brackets: ' + label, tuple(pair))
    add(PF, HITDEF_GO, "side: a blow's side not written", ('f.w.line("%saffectteam = %d", at, p.Values[0].Expr.Int)', 'f.w.line("%saffectteam = %d", at, 1)'))

    # the players, the distances, the sounds' other controllers, GameMakeAnim and four small ones (probes 88 and 89; labelled "part A:")
    SOUND_EVENT, REDIRECT = 'runtimes/godot/vibugen_runtime/core/sound_event.gd', 'runtimes/godot/vibugen_runtime/core/redirect.gd'
    EFFECTS_GO = 'compiler/backend-godot/effects.go'
    for label, path, *pair in (
            ('the maximum of power one\'s own on a side that shares', ENTITY, '\tif not world.power_share:\n\t\treturn own\n\tvar first', '\tif true:\n\t\treturn own\n\tvar first'),
            ('the maximum the last one\'s alone', ENTITY, '\t\t\tif first != null:\n\t\t\t\tmost = ', '\t\t\tif false:\n\t\t\t\tmost = '),
            ('the maximum the greatest of all on the side', ENTITY, '\t\t\tmost = int(p.char_data.constants["data.power"])', '\t\t\tmost = maxi(most, int(p.char_data.constants["data.power"]))'),
            ('power kept to one\'s own maximum', ENTITY, 'power = clampi(p, 0, power_max())', 'power = clampi(p, 0, int(char_data.constants["data.power"]))'),
            ('Const720p by the width of 240p', ENTITY, 'Support.f32(float(state_owner.localcoord.x) / 1280.0)', 'Support.f32(float(state_owner.localcoord.x) / 320.0)'),
            ('Const720p by one\'s own width', ENTITY, 'Support.f32(float(state_owner.localcoord.x) / 1280.0)', 'Support.f32(float(char_data.localcoord.x) / 1280.0)'),
            ('the partner of a number below 0 none', ENTITY, '\tn = maxi(0, n)\n\tif n >= MOST_PARTNERS:', '\tif n < 0 or n >= MOST_PARTNERS:'),
            ('the partner oneself', ENTITY, '(n if n < own else n + 1)', 'n'),
            ('the partner from the other side', ENTITY, 'world.player_numbered((player_no & 1) + 2', 'world.player_numbered(1 - (player_no & 1) + 2'),
            ('NumEnemy and enemy count one\'s own side', REDIRECT, 'if e.team_side < 1 or e.team_side == c.team_side:', 'if e.team_side < 1 or e.team_side != c.team_side:'),
            ('TeamMode of the other side', ENTITY, 'world.team_mode[player_no & 1]', 'world.team_mode[1 - (player_no & 1)]'),
            ('AILevel of a helper its player\'s, always', ENTITY, '\tif helper_index != 0 and char_data.mugen_version[0] == 1:\n\t\treturn 0\n', ''),
            ('AILevel of a helper 0, always', ENTITY, '\tif helper_index != 0 and char_data.mugen_version[0] == 1:\n\t\treturn 0\n', '\tif helper_index != 0:\n\t\treturn 0\n'),
            ('AILevel rounded, not cut', ENTITY, 'Support.i32_of(world.ai_level.get(player_no, 0.0))', 'roundi(world.ai_level.get(player_no, 0.0))'),
            ('the ids by player number, not side by side', WORLD, '\t\t\tif e.player_no & 1 == side:\n', '\t\t\tif e.player_no / 2 == side:\n'),
            ('BindToTarget: half a tick of nothing', ENTITY, '\ttg_time = 1\n\ttg_pos = Vector3(0.0', '\ttg_time = 0\n\ttg_pos = Vector3(0.0'),
            ('BindToTarget: y 0 unless given', ENTITY, 'tg_pos = Vector3(0.0, NAN, NAN)', 'tg_pos = Vector3(0.0, 0.0, NAN)'),
            ('BindToTarget: the last target', ENTITY, '\tvar t = found[0]\n\tvar at := tg_pos\n', '\tvar t = found[-1]\n\tvar at := tg_pos\n'),
            ('BindToTarget: the head and the middle as each other', ENTITY, '"size.head.pos" if tg_part == "H"', '"size.head.pos" if tg_part == "M"'),
            ('BindToTarget: the part in the units of the one who binds', ENTITY, 'Support.f32(t.size_of(part + ".x") * units)', 't.size_of(part + ".x")'),
            ('BindToTarget: the part\'s height in the units of the one who binds', ENTITY, 'Support.f32(t.size_of(part + ".y") * units)', 't.size_of(part + ".y")'),
            ('BindToTarget: x whichever way the target faces', ENTITY, 'Support.f32(t.pos.x * to_mine) + Support.f32(at.x * t.facing)', 'Support.f32(t.pos.x * to_mine) + at.x'),
            ('BindToTarget: the target\'s place in its own units', ENTITY, '\tvar to_mine := Support.f32(t.local_scale / local_scale)\n', '\tvar to_mine := 1.0\n'),
            ('BindToTarget: nobody held', ENTITY, '\t_hold([t], Vector3(', '\t_hold([], Vector3('),
            ('BindToTarget: held on the other side', ENTITY, 'Vector3(Support.f32(facing * dist_x(t, self))', 'Vector3(Support.f32(-facing * dist_x(t, self))'),
            ('BindToTarget: held at its own height', ENTITY, 'Support.f32(Support.f32(t.pos.y * to_mine) - Support.f32(pos.y * to_its))', '0.0'),
            ('TargetVelSet: scaled from the first for each target', ENTITY, '\t\tv = Support.f32(v * Support.f32(local_scale / t.local_scale))\n\t\tt.vel[axis] = v', '\t\tt.vel[axis] = Support.f32(v * Support.f32(local_scale / t.local_scale))'),
            ('TargetVelSet: not scaled', ENTITY, '\t\tv = Support.f32(v * Support.f32(local_scale / t.local_scale))\n', ''),
            ('MoveHitReset: nothing reset', ENTITY, 'func move_hit_reset() -> void:\n\tmove_contact_time = 0\n', 'func move_hit_reset() -> void:\n'),
            ('AttackDist: one below 0 kept', ENTITY, 'hitdef.guard_dist_x[side] = maxf(0.0, distance)', 'hitdef.guard_dist_x[side] = distance'),
            ('AttackDist: behind for in front', ENTITY, 'hitdef.guard_dist_x[side] = maxf(0.0, distance)', 'hitdef.guard_dist_x[1 - side] = maxf(0.0, distance)'),
            ('GameMakeAnim: an id of its own', ENTITY, '\texplod.id = 0\n\texplod.layer = 1\n', '\texplod.layer = 1\n'),
            ('GameMakeAnim: behind the characters', ENTITY, '\texplod.id = 0\n\texplod.layer = 1\n', '\texplod.id = 0\n'),
            ('GameMakeAnim: in front of every other', ENTITY, '\texplod.sprpriority = Support.I32_MIN\n', ''),
            ('GameMakeAnim: in the character\'s palette', ENTITY, 'Support.I32_MIN\n\texplod.own_pal = true\n', 'Support.I32_MIN\n'),
            ('GameMakeAnim: the draw offset left out, x', ENTITY, '\texplod.relative.x -= char_data.constants["size.draw.offset.x"]\n', ''),
            ('GameMakeAnim: the draw offset left out, y', ENTITY, '\texplod.relative.y -= char_data.constants["size.draw.offset.y"]\n', ''),
            ('a sound\'s volumescale added to its volume', ENTITY, '\tsnd_volume = x\n\tsnd_volume_scaled = true', '\tsnd_volume += x\n\tsnd_volume_scaled = true'),
            ('a loop with volumescale at 100', ENTITY, '\tsnd_volume = x\n\tsnd_volume_scaled = true', '\tsnd_volume = x'),
            ('a loop as loud as its volume', ENTITY, 'if snd_loop and not snd_volume_scaled and st_wgi().mugen_character():', 'if false:'),
            ('any sound at 100', ENTITY, 'if snd_loop and not snd_volume_scaled and st_wgi().mugen_character():', 'if not snd_volume_scaled and st_wgi().mugen_character():'),
            ('a loop at 100 for an IKEMEN GO character too', ENTITY, 'if snd_loop and not snd_volume_scaled and st_wgi().mugen_character():', 'if snd_loop and not snd_volume_scaled:'),
            ('abspan as pan', ENTITY, '\tsnd_pan = x\n\tsnd_abs_pan = true', '\tsnd_pan = x'),
            ('the low priority not passed on', ENTITY, '\ts.low_priority = snd_low_priority\n', ''), ('the loop not passed on', ENTITY, '\ts.loop = snd_loop\n', ''),
            ('the pan not passed on', ENTITY, '\ts.pan = snd_pan\n\ts.abs_pan = snd_abs_pan\n\tworld.sound_events.append(s)\n\n\n# stopSnd', '\ts.abs_pan = snd_abs_pan\n\tworld.sound_events.append(s)\n\n\n# stopSnd'),
            ('low priority kept from the sound before', ENTITY, '\tsnd_low_priority = false\n', ''), ('the loop kept from the sound before', ENTITY, '\tsnd_loop = false\n', ''),
            ('volumescale kept from the sound before', ENTITY, '\tsnd_volume_scaled = false\n', ''), ('the pan kept from the sound before', ENTITY, '\tsnd_pan = 0.0\n', ''),
            ('abspan kept from the sound before', ENTITY, '\tsnd_abs_pan = false\n', ''),
            ("BindToTarget to the target asked before", ENTITY, '\ttg_id = -1\n\ttg_time = 1\n\ttg_pos = Vector3(0.0, NAN, NAN)', '\ttg_time = 1\n\ttg_pos = Vector3(0.0, NAN, NAN)'),
            ("BindToTarget for as long as asked before", ENTITY, '\ttg_id = -1\n\ttg_time = 1\n\ttg_pos = Vector3(0.0, NAN, NAN)', '\ttg_id = -1\n\ttg_pos = Vector3(0.0, NAN, NAN)'),
            ("MoveHitReset: a counter remembered", ENTITY, '\tmove_contact_time = 0\n\tcounter_hit = false\n\n\n# attackDist', '\tmove_contact_time = 0\n\n\n# attackDist'),
            ("SuperPause's sound from where its character stands", ENTITY, '\tsnd_begin()\n\tsnd_abs_pan = true\n', '\tsnd_begin()\n'),
            ('StopSnd of no channel', ENTITY, 'SoundEvent.new(SoundEvent.STOP, id)\n\ts.channel = channel\n', 'SoundEvent.new(SoundEvent.STOP, id)\n'),
            ('StopSnd a hit\'s', SOUND_EVENT, 'const STOP := 2', 'const STOP := 1'),
            ('SndPan of no channel', ENTITY, 'SoundEvent.new(SoundEvent.PAN, id)\n\ts.channel = snd_channel\n', 'SoundEvent.new(SoundEvent.PAN, id)\n'),
            ('SndPan to the middle', ENTITY, 'SoundEvent.new(SoundEvent.PAN, id)\n\ts.channel = snd_channel\n\ts.pan = snd_pan\n', 'SoundEvent.new(SoundEvent.PAN, id)\n\ts.channel = snd_channel\n'),
            ('SndPan\'s abspan as pan', ENTITY, '\ts.pan = snd_pan\n\ts.abs_pan = snd_abs_pan\n\tworld.sound_events.append(s)\n\n\n# What a hit', '\ts.pan = snd_pan\n\tworld.sound_events.append(s)\n\n\n# What a hit'),
            *((f'{name} in the units of 320', CHAR_DATA, f'"{name}", ', '') for name in ('velocity.run.fwd.y', 'velocity.runjump.back.x', 'movement.airjump.height')),
            ):
        add(A3, path, 'part A: ' + label, tuple(pair))
    add('plain+fallback', GODOT_GO, "part A: SuperPause's sound begun as PlaySnd's", ('"e.sp_sound_begin()"', '"e.snd_begin()"'))
    add('interpreter', CTRL, "part A: SuperPause's sound begun as PlaySnd's, in the interpreter", ('crun.sp_sound_begin()', 'crun.snd_begin()'))
    for label, path, *pair in (
            ('Const(data.power) the side\'s', TRIGGERS, '"Const data.power": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + `.constants["data.power"]` }}', '"Const data.power": {k: kInt, lo: minI32, hi: maxI32, read: func(e string) string { return e + `.power_max()` }}'),
            ('PowerMax one\'s own', TRIGGERS, 'return e + `.power_max()`', 'return e + `.constants["data.power"]`'),
            ('Const(data.liedown.time) the power', TRIGGERS, 'return e + `.constants["data.liedown.time"]`', 'return e + `.constants["data.power"]`'),
            ('NumEnemy the partners', TRIGGERS, 'return e + ".num_enemy()"', 'return e + ".num_partner()"'),
            ('AILevel nothing', TRIGGERS, 'return e + ".ai_level()"', 'return "0"'),
            ('P3Name the second partner', TRIGGERS, '".partner(0)"', '".partner(1)"'), ('P4Name the nearest', TRIGGERS, '".world.enemy_near(%s, 1, true)"', '".world.enemy_near(%s, 0, true)"'),
            ('P4Name in EnemyNear\'s order', TRIGGERS, '".world.enemy_near(%s, 1, true)"', '".world.enemy_near(%s, 1, false)"'),
            ('Name the author', TRIGGERS, '"Name": "name_low"', '"Name": "author_low"'),
            ('simul as turns', TRIGGERS, '"Simul": "TM_SIMUL"', '"Simul": "TM_TURNS"'), ('turns as single', TRIGGERS, '"Turns": "TM_TURNS"', '"Turns": "TM_SINGLE"'),
            *((f'{a} {x} as {b} {x}', TRIGGERS, f'"{a} {x}": {{"{a[:-4].lower()}"', f'"{a} {x}": {{"{b[:-4].lower()}"') for a, b in (('ParentDist', 'RootDist'), ('RootDist', 'ParentDist')) for x in 'xy'),
            *((f'{a} {x} along the other axis', TRIGGERS, f'"{a} {x}": {{"{a[:-4].lower()}", "rd_dist_{x}"', f'"{a} {x}": {{"{a[:-4].lower()}", "rd_dist_{y}"') for a in ('ParentDist', 'RootDist') for x, y in ('xy', 'yx')),
            ('Const720p folded by the width of 240p', TRIGGERS, '"Const720p": 1280', '"Const720p": 320'),
            ('the partner asked for the one after', LOWER, 'return fmt.Sprintf("%s.partner(%s)", ent, id)', 'return fmt.Sprintf("%s.partner(%s + 1)", ent, id)'),
            ('PlaySnd\'s volumescale as volume', GODOT_GO, '"e.snd_set_volume(%s)"', '"e.snd_add_volume(%s)"'),
            ('lowpriority into loop', GODOT_GO, '"e.snd_low_priority = %s"', '"e.snd_loop = %s"'), ('loop into lowpriority', GODOT_GO, '"e.snd_loop = %s"', '"e.snd_low_priority = %s"'),
            ('abspan written as pan', EFFECTS_GO, '"abspan": "e.snd_set_abs_pan(%s)"', '"abspan": "e.snd_pan = %s"'), ('pan written as abspan', EFFECTS_GO, '"pan": "e.snd_pan = %s"', '"pan": "e.snd_set_abs_pan(%s)"'),
            ('SndPan\'s channel not read', GODOT_GO, '[]string{"e.snd_channel = %s"}, done)\n\t\t\t\treturn', '[]string{"e.snd_number = %s"}, done)\n\t\t\t\treturn'),
            ('AttackDist\'s two as each other', GODOT_GO, '"e.attack_dist(0, %s)", "e.attack_dist(1, %s)"', '"e.attack_dist(1, %s)", "e.attack_dist(0, %s)"'),
            ('MoveHitReset not written', GODOT_GO, 'f.w.line("e.move_hit_reset()")', 'f.w.line("pass")'),
            ('TargetVelSet\'s id not read', GODOT_GO, 'if p.Name == "id" {\n\t\t\t\tf.list(p, fallback, "i", []string{"e.tg_id = %s"}, done)', 'if p.Name == "id" {\n\t\t\t\tf.list(p, fallback, "i", []string{"e.tg_time = %s"}, done)'),
            ('TargetVelSet\'s axes as each other', GODOT_GO, 'f.w.line("e.target_vel_set(%d)", i)', 'f.w.line("e.target_vel_set(%d)", 1-i)'),
            ('TargetVelSet sets an axis not given', GODOT_GO, '\t\t\t\tif param(c, axis) != nil {\n\t\t\t\t\tf.w.line("e.target', '\t\t\t\tif axis != "" {\n\t\t\t\t\tf.w.line("e.target'),
            ('BindToTarget\'s x and y as each other', GODOT_GO, '"e.tg_pos.x = %s", "e.tg_pos.y = %s"}, func', '"e.tg_pos.y = %s", "e.tg_pos.x = %s"}, func'),
            ('BindToTarget\'s part not written', GODOT_GO, 'f.w.line("e.tg_part = %q", part)', 'f.w.line("pass")'),
            ('BindToTarget starts as TargetBind', GODOT_GO, 'f.w.line("e.bt_begin()")', 'f.w.line("e.tg_begin()")'),
            ('GameMakeAnim: x and y as each other', EFFECTS_GO, '"e.explod.relative.x = %s", "e.explod.relative.y = %s"', '"e.explod.relative.y = %s", "e.explod.relative.x = %s"'),
            ('GameMakeAnim: random\'s axes', EFFECTS_GO, 'explod_random(0, %s)", "e.explod_random(1, %s)", "e.explod_random(2, %s)"}, done)\n\t\tcase "under"', 'explod_random(1, %s)", "e.explod_random(0, %s)", "e.explod_random(2, %s)"}, done)\n\t\tcase "under"'),
            ('GameMakeAnim: under the other way', EFFECTS_GO, '"e.explod.layer = 0 if %s else 1"', '"e.explod.layer = 1 if %s else 0"'),
            ('GameMakeAnim: the prefix not taken', EFFECTS_GO, 'textLit(prefixOf(p)), code)\n\t\t\t\tdone()\n\t\t\t})\n\t\t}\n', '`""`, code)\n\t\t\t\tdone()\n\t\t\t})\n\t\t}\n'),
            ):
        add(PF, path, 'part A: ' + label, tuple(pair))
    for label, path, *pair in (
            ('Const(data.power) the side\'s', EXP, 'push_i(c.constants["data.power"])', 'push_i(c.power_max())'), ('PowerMax one\'s own', EXP, 'push_i(c.power_max())', 'push_i(c.constants["data.power"])'),
            ('Const(data.liedown.time) the power', EXP, 'push_i(c.constants["data.liedown.time"])', 'push_i(c.constants["data.power"])'),
            ('NumEnemy the partners', EXP, 'push_i(c.num_enemy())', 'push_i(c.num_partner())'), ('AILevel nothing', EXP, 'push_i(c.ai_level())', 'push_i(0)'),
            ('P3Name the second partner', EXP, 'whose = c.partner(0)', 'whose = c.partner(1)'), ('P4Name the nearest', EXP, 'whose = c.world.enemy_near(c, 1, true)', 'whose = c.world.enemy_near(c, 0, true)'),
            ('P4Name in EnemyNear\'s order', EXP, 'whose = c.world.enemy_near(c, 1, true)', 'whose = c.world.enemy_near(c, 1, false)'), ('Name P2\'s', EXP, '\t\t\tvar whose = c\n', '\t\t\tvar whose = c.p2()\n'),
            ('TeamMode the other way', EXP, 'push_b(c.team_mode() == be[i])', 'push_b(c.team_mode() != be[i])'), ('TeamMode\'s byte read as code', EXP, 'push_b(c.team_mode() == be[i])\n\t\t\t\ti += 1', 'push_b(c.team_mode() == be[i])'),
            ('the distance to the parent the root\'s', EXP, 'var whom = c.parent() if opc', 'var whom = c.root() if opc'), ('the distance to the root the parent\'s', EXP, 'Op.OC_ex_parentdist_y else c.root()', 'Op.OC_ex_parentdist_y else c.parent()'),
            ('the distance to whom along y', EXP, 'push_f(c.rd_dist_x(whom, oc))', 'push_f(c.rd_dist_y(whom, oc))'), ('the distance to whom along x', EXP, 'push_f(c.rd_dist_y(whom, oc))', 'push_f(c.rd_dist_x(whom, oc))'),
            ('const720p as const240p', EXP, 'c.const720p(top().to_f())', 'c.const240p(top().to_f())'), ('the partner asked for the one after', EXP, 'c.partner(pop().to_i())', 'c.partner(pop().to_i() + 1)'),
            *((f'Const({a}) another', EXP, f'_velocity(c, oc, "{a}")', f'_velocity(c, oc, "{b}")') for a, b in (('velocity.run.fwd.y', 'velocity.run.fwd.x'), ('velocity.runjump.back.x', 'velocity.runjump.fwd.x'), ('movement.airjump.height', 'movement.yaccel'))),
            ('PlaySnd\'s volumescale as volume', CTRL, 'crun.snd_set_volume(', 'crun.snd_add_volume('), ('lowpriority into loop', CTRL, 'crun.snd_low_priority = ', 'crun.snd_loop = '),
            ('loop into lowpriority', CTRL, 'crun.snd_loop = ', 'crun.snd_low_priority = '), ('PlaySnd\'s abspan as pan', CTRL, 'crun.snd_set_abs_pan(Exp.eval_f(p[1][0], c))', 'crun.snd_pan = Exp.eval_f(p[1][0], c)'),
            ('PlaySnd\'s pan as abspan', CTRL, 'crun.snd_pan = Exp.eval_f(p[1][0], c)', 'crun.snd_set_abs_pan(Exp.eval_f(p[1][0], c))'), ('SndPan\'s channel not read', CTRL, '\t\t\t\t\t\tc.snd_channel = Exp', '\t\t\t\t\t\tc.snd_number = Exp'),
            ('SndPan\'s pan not read', CTRL, '\t\t\t\t\t\tc.snd_pan = Exp', '\t\t\t\t\t\tc.snd_freqmul = Exp'), ('SndPan\'s abspan as pan, in the interpreter', CTRL, '\t\t\t\t\t\tc.snd_set_abs_pan(Exp.eval_f(p[1][0], c))', '\t\t\t\t\t\tc.snd_pan = Exp.eval_f(p[1][0], c)'),
            ('StopSnd of the channel after', CTRL, 'c.stop_sound(Exp.eval_i(p[1][0], c))', 'c.stop_sound(Exp.eval_i(p[1][0], c) + 1)'), ('AttackDist\'s two as each other', CTRL, 'c.attack_dist(i, ', 'c.attack_dist(1 - i, '),
            ('MoveHitReset does nothing', CTRL, '\t\t\tc.move_hit_reset()\n', '\t\t\tpass\n'), ('ForceFeedback works nothing out', CTRL, 'Op.forceFeedback_waveform:\n\t\t\t\t\tfor x: PackedByteArray in p[1]:\n\t\t\t\t\t\tExp.run(x, c)\n', 'Op.forceFeedback_waveform:\n\t\t\t\t\tfor x: PackedByteArray in p[1]:\n\t\t\t\t\t\tpass\n'),
            ('TargetVelSet\'s axes as each other', CTRL, 'axes.append(0 if p[0] == Op.targetVelSet_x else 1)', 'axes.append(1 if p[0] == Op.targetVelSet_x else 0)'), ('TargetVelSet sets one axis', CTRL, '\t\t\tfor axis: int in axes:\n', '\t\t\tfor axis: int in axes.slice(0, 1):\n'),
            ('TargetVelSet\'s id left unread', CTRL, '"targetVelSet": [Op.targetVelSet_id, ', '"targetVelSet": [-1, '),
            ('BindToTarget\'s id not read', CTRL, 'Op.bindToTarget_id:\n\t\t\t\tcrun.tg_id = ', 'Op.bindToTarget_id:\n\t\t\t\tcrun.tg_value = '), ('BindToTarget\'s time not read', CTRL, 'Op.bindToTarget_time:\n\t\t\t\tcrun.tg_time = ', 'Op.bindToTarget_time:\n\t\t\t\tcrun.tg_value = '),
            ('BindToTarget\'s x into y', CTRL, 'crun.tg_pos.x = Exp.eval_f(p[1][0], c)', 'crun.tg_pos.y = Exp.eval_f(p[1][0], c)'), ('BindToTarget\'s y into x', CTRL, 'crun.tg_pos.y = Exp.eval_f(p[1][1], c)', 'crun.tg_pos.x = Exp.eval_f(p[1][1], c)'),
            ('BindToTarget\'s parts as each other', CTRL, '["H", "M", ""][Exp.eval_i(p[1][2], c)]', '["M", "H", ""][Exp.eval_i(p[1][2], c)]'), ('BindToTarget starts as TargetBind', CTRL, 'crun.bt_begin()', 'crun.tg_begin()'),
            ('GameMakeAnim: x and y as each other', CTRL, 'crun.explod.relative[i] = ', 'crun.explod.relative[1 - i] = '), ('GameMakeAnim: random\'s axes', CTRL, 'Op.gameMakeAnim_random:\n\t\t\t\tfor i in v.size():\n\t\t\t\t\tcrun.explod_random(i, ', 'Op.gameMakeAnim_random:\n\t\t\t\tfor i in v.size():\n\t\t\t\t\tcrun.explod_random(1 - i, '),
            ('GameMakeAnim: under the other way', CTRL, 'crun.explod.layer = 0 if Exp.eval_b(v[0], c) else 1', 'crun.explod.layer = 1 if Exp.eval_b(v[0], c) else 0'), ('GameMakeAnim: the prefix not taken', CTRL, 'crun.explod.set_anim(v[0].get_string_from_utf8(), ', 'crun.explod.set_anim("", '),
            ):
        add(I, path, 'part A: ' + label, tuple(pair))
    # the turned, sized and blended pictures, EnvColor, ModifyExplod, a blow that takes a projectile, and who is left of a side (probes 91 to 94 and
    # the harness's cases; labelled "part B:")
    ENV_COLOR = 'runtimes/godot/vibugen_runtime/core/env_color.gd'
    for label, path, *pair in (
            ('NumEnemy counts the living', ENTITY, '\treturn Redirect.enemies(self).size()', '\treturn Redirect.enemies(self).filter(func(x) -> bool: return x.alive()).size()'),
            ('a dead partner is none', ENTITY, 'return p if p != null and p.team_side > 0 else null', 'return p if p != null and p.team_side > 0 and p.alive() else null'),
            ('a match begun with one\'s own most', WORLD, 'clampi(asked_power, 0, e.power_max())', 'clampi(asked_power, 0, int(e.constants["data.power"]))'),
            ('a side of two goes on while one stands', WORLD, 'team_mode[team] == 1 and simul_lose_on_ko', 'team_mode[team] == 1 and false'),
            ('a side of two that the computer plays ends with one', WORLD, 'simul_lose_on_ko and ai_level.get(e.player_no, 0.0) == 0.0', 'simul_lose_on_ko'),
            ('a blow with P leaves the projectile', WORLD, '\t\t\tp.flag_cancel()\n', ''), ('and is spent by nothing', WORLD, '\t\t\tp.flag_cancel()\n\t\t\tgetter.hitdef_contact = true\n', '\t\t\tp.flag_cancel()\n'),
            ('and has its own hit by it too', WORLD, '\t\t\tgetter.hitdef_contact = true\n\t\t\tcontinue\n', '\t\t\tgetter.hitdef_contact = true\n'),
            ('a blow without P too', WORLD, 'if getter.atk_tmp != 0 and getter.hitdef.hitflag & HitDef.HF_P != 0 and', 'if getter.atk_tmp != 0 and'),
            ('a blow with P when it is over', WORLD, 'if getter.atk_tmp != 0 and getter.hitdef.hitflag', 'if getter.hitdef.hitflag'),
            ('a blow with P at one\'s own side\'s', WORLD, '(getter.hitdef.affectteam == 0 or (hd.teamside != getter.team_side) == (getter.hitdef.affectteam > 0))', 'true'),
            ('a blow with P by its Clsn2', WORLD, 'projectile_clsn_check(p, 2, getter, 1)', 'projectile_clsn_check(p, 2, getter, 2)'),
            ('a blow with P at a projectile\'s Clsn1', WORLD, 'projectile_clsn_check(p, 2, getter, 1)', 'projectile_clsn_check(p, 1, getter, 1)'),
            ('a blow with P and no p1stateno', WORLD, 'if state >= 0 and StateRunner.state_change_1(', 'if state >= 9999 and StateRunner.state_change_1('),
            ('a blow with P keeps the control', WORLD, 'char_data_of(getter.hitdef.state_pn)):\n\t\t\t\tgetter.ctrl = false', 'char_data_of(getter.hitdef.state_pn)):\n\t\t\t\tpass'),
            ('EnvColor never over', WORLD, '\t\tenv_color.step()\n', ''), ('EnvColor a tick more', ENV_COLOR, '\tif time > 0:\n', '\tif time > 1:\n'), ('EnvColor for ever', ENV_COLOR, '\tif time > 0:\n', '\tif time != 0:\n'),
            ('EnvColor of two ticks', ENV_COLOR, '\ttime = 1\n', '\ttime = 2\n'), ('EnvColor as the last one\'s', ENV_COLOR, '\tvalue = Vector3i(255, 255, 255)\n\ttime', '\ttime'), ('EnvColor under as the last one\'s', ENV_COLOR, '\ttime = 1\n\tunder = false\n', '\ttime = 1\n'),
            ('AngleDraw stays', RUNNER, '\t\te.angle_draw = false #', '\t\tpass #'), ('AngleDraw\'s scale stays', RUNNER, '\t\te.angle_draw_scale = Vector2.ONE\n', ''),
            ('Trans stays', RUNNER, '\t\te.trans = "default"\n', ''), ('Trans\'s alpha stays', RUNNER, '\t\te.alpha = Vector2i(255, 0)\n', ''),
            ('a picture turned without AngleDraw', ENTITY, '\tif not angle_draw:\n\t\treturn 0.0\n', ''), ('a picture turned one way whichever it faces', ENTITY, 'return -angle if facing < 0 else angle', 'return angle'),
            ('a picture turned the other way', ENTITY, 'return -angle if facing < 0 else angle', 'return angle if facing < 0 else -angle'), ('a picture without AngleDraw\'s scale', ENTITY, '* constants["size.yscale"]) * angle_draw_scale', '* constants["size.yscale"])'),
            ('an afterimage not turned', ENTITY, '\tnow.angle = draw_angle()\n', ''), ('an afterimage kept not turned', AFTER_IMAGE, '\t\tp.angle = angle\n', ''),
            ('the explods of an id, all', ENTITY, '(id_asked < 0 or x.id == id_asked))\n', 'true)\n'), ('the explods of an id, another\'s too', ENTITY, 'return x.id >= 0 and x.owner_id == id and (id_asked < 0 or x.id == id_asked))', 'return x.id >= 0 and (id_asked < 0 or x.id == id_asked))'),
            ('the engine\'s own explods changed too', ENTITY, 'return x.id >= 0 and x.owner_id == id and (id_asked < 0 or x.id == id_asked))', 'return x.owner_id == id and (id_asked < 0 or x.id == id_asked))'),
            ('ontop 0 leaves it in front', EXPLOD, '\telif ontop:\n\t\tlayer = 0\n', ''), ('ontop 0 takes any to the back', EXPLOD, '\telif ontop:\n\t\tlayer = 0\n', '\telse:\n\t\tlayer = 0\n'),
            *((f'a postype leaves {what}', EXPLOD, f'\tpostype = new_postype\n{before}{line}', f'\tpostype = new_postype\n{before}') for what, before, line in (
                ('the space', '', '\tspace = ""\n'), ('the offset', '\tspace = ""\n', '\toffset = Vector3.ZERO\n'), ('the pos', '\tspace = ""\n\toffset = Vector3.ZERO\n', '\trelative = Vector3.ZERO\n'),
                ('the place', '\tspace = ""\n\toffset = Vector3.ZERO\n\trelative = Vector3.ZERO\n', '\tstay_at(Vector3.ZERO)\n'),
                ('the velocity', '\tspace = ""\n\toffset = Vector3.ZERO\n\trelative = Vector3.ZERO\n\tstay_at(Vector3.ZERO)\n', '\tvelocity = Vector3.ZERO\n'))),
            ('a postype leaves the accel', EXPLOD, '\taccel = Vector3.ZERO\n\tbind_id', '\tbind_id'), ('a postype leaves whom it is bound to', EXPLOD, '\tbind_id = -2\n\tif bind', '\tif bind'),
            ('a postype leaves it unbound', EXPLOD, '\tif bind_time == 0:\n\t\tbind_time = 1\n\tif true', '\tif true'), ('a postype turns one that looks left', EXPLOD, '\tif true_facing() >= 0:\n\t\trelative_facing = 1.0\n', '\trelative_facing = 1.0\n'),
            ('a postype stands one on its feet', EXPLOD, '\tif vfacing >= 0:\n\t\tvfacing = 1.0\n', '\tvfacing = 1.0\n'),
            ('facing turns one that looks left', EXPLOD, '\tif true_facing() >= 0:\n\t\trelative_facing = v\n', '\trelative_facing = v\n'), ('facing goes by its own alone', EXPLOD, '\tif true_facing() >= 0:\n\t\trelative_facing = v\n', '\tif relative_facing >= 0:\n\t\trelative_facing = v\n'),
            ('vfacing turns one on its head', EXPLOD, '\tif vfacing >= 0:\n\t\tvfacing = v\n', '\tvfacing = v\n'),
            ('bindtime from where it was', EXPLOD, '\tbind_time = ticks\n\tstay_at(pos)\n', '\tbind_time = ticks\n'), ('ticks from the start', EXPLOD, 'return time + ticks if ticks > 0 else ticks', 'return ticks'),
            ('ticks from now below 0 too', EXPLOD, 'return time + ticks if ticks > 0 else ticks', 'return time + ticks'), ('ticks from now for 0 too', EXPLOD, 'return time + ticks if ticks > 0 else ticks', 'return time + ticks if ticks >= 0 else ticks'),
            ('a space given not kept', EXPLOD, '\tif space == "":\n\t\tspace = ', '\tif true:\n\t\tspace = '), ('None on the screen at the right edge', EXPLOD, '\t\tif postype != "Right":\n', '\t\tif postype == "Left":\n'),
            ('None on the stage from the screen\'s edge', EXPLOD, '\telif postype != "None":', '\telse:'), ('an edge on the stage not the camera\'s', EXPLOD, '\t\toffset.x = Support.f32(c.world.camera.screen_pos[0] / local_scale)\n', '\t\tpass\n'),
            ('P1 on the screen moves as on the stage', EXPLOD, '\tif space == "screen":\n\t\toffset = Vector3(at.x', '\tif false:\n\t\toffset = Vector3(at.x'),
            ('P1 on the screen without the ground', EXPLOD, 'Support.f32(Support.f32(p.world.camera.ground_level() * local_scale) + at.y)', 'at.y'),
            ('the zoom left out at the left', EXPLOD, 'Support.f32(relative.x / world.camera.scale)', 'relative.x'), ('the zoom left out at the right', EXPLOD, 'Support.f32(Support.f32(relative.x + world.game_width) / world.camera.scale)', 'Support.f32(relative.x + world.game_width)'),
            ('the right edge at the left', EXPLOD, 'Support.f32(Support.f32(relative.x + world.game_width) / world.camera.scale)', 'Support.f32(relative.x / world.camera.scale)'),
            ('bound on the screen only to a player', EXPLOD, 'or postype == "P1" or postype == "P2" or _before_1_1):', 'or postype == "P1" or postype == "P2"):'),
            ):
        add(A3, path, 'part B: ' + label, tuple(pair))
    for label, path, *pair in (
            ('two searches, one local', TRIGGERS, '\tif ent != "e" { // for e, the redirect\'s own local\n', '\tif false {\n'),
            ('AngleAdd sets', EFFECTS_GO, 'form = "e.angle = Support.f32(e.angle + %s)"', 'form = "e.angle = %s"'), ('AngleSet alone changes nothing', EFFECTS_GO, 'f.w.line("e.angle = 0.0")', 'f.w.line("pass")'),
            ('AngleDraw does not turn', EFFECTS_GO, 'f.w.line("e.angle_draw = true")', 'f.w.line("pass")'), ('AngleDraw\'s scale the last', EFFECTS_GO, '"e.angle_draw_scale.x *= %s"', '"e.angle_draw_scale.x = %s"'),
            ('AngleDraw\'s scales as each other', EFFECTS_GO, '"e.angle_draw_scale.x *= %s", "e.angle_draw_scale.y *= %s"', '"e.angle_draw_scale.y *= %s", "e.angle_draw_scale.x *= %s"'),
            ('EnvColor begins from the last', EFFECTS_GO, 'f.w.line(at + "begin()")', 'f.w.line("pass")'), ('EnvColor\'s value not read', EFFECTS_GO, 'f.colour(p, fallback, at+"value", done)', 'done()'),
            ('EnvColor\'s time not read', EFFECTS_GO, '[]string{at + "time = %s"}, done)\n\t\tcase "under"', '[]string{"e.fall_time = %s"}, done)\n\t\tcase "under"'), ('EnvColor\'s under the other way', EFFECTS_GO, '[]string{at + "under = %s"}', '[]string{at + "under = not %s"}'),
            ('Trans not taken', EFFECTS_GO, 'f.w.line("%s.trans = %q", at, oneFlag(p, 2))', 'f.w.line("%s.trans = %q", at, "default")'),
            ('Trans\'s alphas as each other', EFFECTS_GO, 'forms := []string{at + ".alpha.x = clampi(%s, 0, 255)", at + ".alpha.y = clampi(%s, 0, 255)"}', 'forms := []string{at + ".alpha.y = clampi(%s, 0, 255)", at + ".alpha.x = clampi(%s, 0, 255)"}'),
            *((f'ModifyExplod: {a}', EFFECTS_GO, b, c) for a, b, c in (
                ('all without a postype', 'case f.ch.mugen && (p.Name == "anim" || !placed && afterPostype[p.Name]):', 'case f.ch.mugen && p.Name == "anim":'),
                ('a MUGEN character as an IKEMEN GO one', '\t\tif f.ch.mugen {\n\t\t\tset(mugens, code)\n\t\t} else {\n\t\t\tset(ikemens, code)\n\t\t}\n', '\t\tset(ikemens, code)\n\t\t_ = mugens\n'),
                ('an IKEMEN GO character as a MUGEN one', '\t\tif f.ch.mugen {\n\t\t\tset(mugens, code)\n\t\t} else {\n\t\t\tset(ikemens, code)\n\t\t}\n', '\t\tset(mugens, code)\n\t\t_ = ikemens\n'),
                ('space not read', 'set(fmt.Sprintf("x.space = %q", oneFlag(p, 0)), "")', 'set(fmt.Sprintf("x.space = %q", ""), "")'),
                ('not placed again', 'set("x.place(e)", "")', 'set("pass", "")'), ('a random counts once for all it was drawn for', 'set("x.relative."+"xyz"[i:i+1]+" += %s", "e.random_part("+code+")")', 'set("x.relative."+"xyz"[i:i+1]+" = %s", "e.random_part("+code+")")'),
                ('a random\'s axes', '"x.relative."+"xyz"[i:i+1]+" += %s"', '"x.relative."+"yxz"[i:i+1]+" += %s"'), ('a value worked out for each', '\t\ttraced = traced || p.Name == "random"\n', ''),
                ('a value that leaves a trace, for each', 'traced = traced || leavesTrace(v.Expr)', '_ = v'), ('a vector\'s axes', '"x."+plain[p.Name]+"."+"xyz"[i:i+1]+" = %s"', '"x."+plain[p.Name]+"."+"yxz"[i:i+1]+" = %s"'),
                ('velocity and accel as each other', '"velocity": "velocity", "accel": "accel"}', '"velocity": "accel", "accel": "velocity"}'), ('scale not read', 'plain := map[string]string{"scale": "scale"', 'plain := map[string]string{"scale": "accel"'),
                ('removetime for supermovetime', '"removetime": "remove_time", "supermovetime": "super_move_time"', '"removetime": "super_move_time", "supermovetime": "remove_time"'),
                ('pausemovetime for supermovetime', '"supermovetime": "super_move_time", "pausemovetime": "pause_move_time"}[p.Name]', '"supermovetime": "pause_move_time", "pausemovetime": "super_move_time"}[p.Name]'),
                ('supermove the other way', '"x.super_move_time = -1 if %s else 0"', '"x.super_move_time = 0 if %s else -1"'), ('sprpriority not read', '"x.sprpriority = %s"', '"x.shadow.z = %s"'),
                ('ontop leaves the layer', '"x.set_ontop(%s)"', '"x.ontop = %s"'), ('under 0 puts it back', '"x.under = x.under or %s"', '"x.under = %s"'), ('under for ever', '"x.under = x.under or %s"', '"x.under = true or %s"'),
                ('removeongethit not read', '"x.remove_on_get_hit = %s"', '"x.held = %s"'), ('ignorehitpause not read', '"x.ignore_hit_pause = %s"', '"x.held = %s"'), ('shadow\'s parts', '"x.shadow."+"xyz"', '"x.shadow."+"yxz"'),
                ('the alphas as each other', '"x.alpha."+"xy"', '"x.alpha."+"yx"'), ('the alphas not bounded', '\t\t\t\tif !constantIn(p.Values[i].Expr, 0, 255) {', '\t\t\t\tif false {'), ('trans not taken', 'set(fmt.Sprintf("x.trans = %q", oneFlag(p, 2)), "")', 'set("pass", "")'),
                ('the id not read', 'f.intParam(p.Values[0].Expr, fallback, with)\n\t\treturn\n\t}\n\twith(id)', '}\n\twith(id)'))),
            ):
        add(PF, path, 'part B: ' + label, tuple(pair))
    for label, *pair in (
            ('AngleSet alone changes nothing', '\t\t\t\tcrun.angle = v\n', '\t\t\t\tif ctrl["params"].size() > 0:\n\t\t\t\t\tcrun.angle = v\n'), ('AngleAdd sets', 'crun.angle = Support.f32(crun.angle + Exp.eval_f(p[1][0], c))', 'crun.angle = Exp.eval_f(p[1][0], c)'),
            ('AngleDraw\'s value not read', '\t\t\t\t\t\tOp.angleDraw_value:\n\t\t\t\t\t\t\tcrun.angle = ', '\t\t\t\t\t\tOp.angleDraw_value:\n\t\t\t\t\t\t\tcrun.fall_time = '), ('AngleDraw\'s scale the last', 'crun.angle_draw_scale[i] *= ', 'crun.angle_draw_scale[i] = '),
            ('AngleDraw\'s scales as each other', 'crun.angle_draw_scale[i] *= ', 'crun.angle_draw_scale[1 - i] *= '), ('AngleDraw does not turn', '\t\t\t\tcrun.angle_draw = true\n', '\t\t\t\tpass\n'),
            ('Trans\'s alphas as each other', 'crun.alpha.x = clampi(Exp.eval_i(p[1][0], c), 0, 255)\n\t\t\t\t\t\tcrun.alpha.y = clampi(Exp.eval_i(p[1][1], c), 0, 255)', 'crun.alpha.y = clampi(Exp.eval_i(p[1][0], c), 0, 255)\n\t\t\t\t\t\tcrun.alpha.x = clampi(Exp.eval_i(p[1][1], c), 0, 255)'),
            ('Trans not taken', 'crun.trans = TRANS[Exp.eval_i(p[1][2], c)]', 'crun.trans = "default"'), ('Trans not bounded', 'crun.alpha.x = clampi(Exp.eval_i(p[1][0], c), 0, 255)', 'crun.alpha.x = Exp.eval_i(p[1][0], c)'),
            ('the kinds of transparency as each other', 'const TRANS := ["none", "add", "sub"', 'const TRANS := ["add", "none", "sub"'),
            ('EnvColor begins from the last', '\t\t\tc.world.env_color.begin()\n', ''), ('EnvColor\'s value not read', 'c.world.env_color.value[i] = ', 'c.alpha[0] = '), ('EnvColor\'s time not read', 'c.world.env_color.time = ', 'c.fall_time = '),
            ('EnvColor\'s under the other way', 'c.world.env_color.under = Exp', 'c.world.env_color.under = not Exp'),
            ('an Explod\'s space not read', 'made.space = ', 'var _space: String = '), ('the spaces as each other', 'const SPACES := ["", "stage", "screen"]', 'const SPACES := ["", "screen", "stage"]'),
            *((f'ModifyExplod: {a}', b, c) for a, b, c in (
                ('all without a postype', 'if p[0] in AFTER_POSTYPE and mugen and not placed:', 'if false:'), ('an IKEMEN GO character\'s nothing without a postype', 'if p[0] in AFTER_POSTYPE and mugen and not placed:', 'if p[0] in AFTER_POSTYPE and not placed:'),
                ('accel without a postype', 'Op.explod_velocity, Op.explod_accel]', 'Op.explod_velocity]'),
                ('the explods looked for by no id', '\t\t\tasked = Exp.eval_i(v[0], c)\n\t\t\tcontinue\n\t\tif found', '\t\t\tcontinue\n\t\tif found'),
                ('by the character\'s own version', 'var mugen := c.st_wgi().mugen_character()\n\tvar asked', 'var mugen: bool = c.state_owner.mugen_character()\n\tvar asked'),
                ('a postype as an IKEMEN GO one\'s', '\t\t\t\t\tif mugen:\n\t\t\t\t\t\tx.start_over(postype)\n', '\t\t\t\t\tif false:\n\t\t\t\t\t\tx.start_over(postype)\n'),
                ('a facing as an IKEMEN GO one\'s', '\t\t\t\t\tif mugen:\n\t\t\t\t\t\tx.turn_if_right(to)\n', '\t\t\t\t\tif false:\n\t\t\t\t\t\tx.turn_if_right(to)\n'), ('a vfacing as an IKEMEN GO one\'s', '\t\t\t\t\tif mugen:\n\t\t\t\t\t\tx.turn_if_upright(to)\n', '\t\t\t\t\tif false:\n\t\t\t\t\t\tx.turn_if_upright(to)\n'),
                ('space not read', '\t\t\t\t\tx.space = space\n', '\t\t\t\t\tpass\n'), ('a vector\'s axes', 'x[field][i] = to', 'x[field][1 - i] = to'), ('velocity and accel as each other', 'Op.explod_velocity: "velocity", Op.explod_accel: "accel"', 'Op.explod_velocity: "accel", Op.explod_accel: "velocity"'),
                ('random drawn for each', '\t\t\t\t\tvar part := crun.random_part(Exp.eval_f(v[i], c))\n\t\t\t\t\tfor x in found:\n\t\t\t\t\t\tx.relative[i] += part\n', '\t\t\t\t\tfor x in found:\n\t\t\t\t\t\tx.relative[i] += crun.random_part(Exp.eval_f(v[i], c))\n'),
                ('bindtime from the start', 'x.bind_for(ticks if mugen else x.from_now(ticks))', 'x.bind_for(ticks)'), ('bindtime from now for a MUGEN one', 'x.bind_for(ticks if mugen else x.from_now(ticks))', 'x.bind_for(x.from_now(ticks))'),
                *((f'{n} from the start', f'x.{f} = ticks if mugen else x.from_now(ticks)', f'x.{f} = ticks') for n, f in (('removetime', 'remove_time'), ('supermovetime', 'super_move_time'), ('pausemovetime', 'pause_move_time'))),
                ('supermove the other way', 'x.super_move_time = -1 if moves else 0', 'x.super_move_time = 0 if moves else -1'), ('sprpriority not read', '\t\t\t\t\tx.sprpriority = priority\n', '\t\t\t\t\tpass\n'),
                ('ontop leaves the layer', '\t\t\t\t\tx.set_ontop(on)\n', '\t\t\t\t\tx.ontop = on\n'), ('under 0 puts it back', 'x.under = x.under or on', 'x.under = on'), ('shadow\'s parts', 'x.shadow[i] = to', 'x.shadow[2 - i] = to'),
                ('removeongethit not read', '\t\t\t\t\tx.remove_on_get_hit = on\n', '\t\t\t\t\tpass\n'), ('ignorehitpause not read', '\t\t\t\t\tx.ignore_hit_pause = on\n', '\t\t\t\t\tpass\n'),
                ('the alphas not taken', '\t\t\t\t\tx.alpha = alpha\n', '\t\t\t\t\tpass\n'), ('trans not taken', '\t\t\t\t\tx.trans = trans\n', '\t\t\t\t\tpass\n'), ('not placed again', '\t\t\tx.place(crun)\n', '\t\t\tpass\n'))),
            ):
        add(I, CTRL, 'part B: ' + label, tuple(pair))

    return out


def apply(text, pairs):
    for old, new in pairs:
        if text.count(old) != 1:
            raise ValueError(f'{old!r} occurs {text.count(old)} times')
        text = text.replace(old, new)
    return text


# in place of a test's pattern: kinds of the harness's own cases, which are no Go test, each with its adapter
CASES = {'own': 'res://harness/camera_adapter.gd', 'turns': 'res://harness/camera_adapter.gd', 'drawn': 'res://harness/camera_adapter.gd', 'shots': 'res://harness/camera_adapter.gd', 'cam': 'res://harness/camera_adapter.gd', 'char': 'res://harness/char_adapter.gd', 'cmd': 'res://harness/cmd_adapter.gd'}


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
    first_probe, probe = probe_order()
    all_swaps = swaps()
    for form, path, label, pairs in all_swaps:  # every swap applies to the files as they are, --only or not
        try:
            apply(Path(os.path.join(REPO, path)).read_text(encoding='utf-8'), pairs)
        except ValueError as e:
            sys.exit(f'the swap "{form}: {label}" does not apply to {path}: {e}')
    if '--only' in sys.argv:
        only = sys.argv[sys.argv.index('--only') + 1]
        all_swaps = [s for s in all_swaps if only in f'{s[0]}: {s[2]}']
    if not all_swaps:
        sys.exit("no swaps selected")
    counts = {}
    for s in all_swaps:
        counts[s[0]] = counts.get(s[0], 0) + 1
    print(f'{len(all_swaps)} swaps: ' + ', '.join(f'{k} {n}' for k, n in counts.items()), flush=True)
    if '--list' in sys.argv:
        for form, path, label, _ in all_swaps:
            print(f'  {form}: {label} ({path})')
        return

    env = dict(os.environ, CGO_ENABLED='0', GOEXPERIMENT='arenas', VG_REQUIRE='1')
    exe = '.exe' if os.name == 'nt' else ''
    base = os.path.join(work, 'base.test' + exe)
    oracle = os.path.join(work, 'oracle' + exe)
    tests_dir = os.path.join(REPO, 'compiler', 'backend-godot')

    def fresh_rt(slot):
        rt = os.path.join(slot, 'rt')
        if os.path.exists(rt):
            shutil.rmtree(rt)
        shutil.copytree(GODOT_ROOT, rt, ignore=shutil.ignore_patterns('.godot', 'oracle'))
        return rt

    def build(src, out):
        code, log = run(['go', 'test', '-c', '-o', out, './backend-godot'], src, env)
        if code != 0:
            raise RuntimeError('the backend tests did not build:\n' + log)

    def check(slot, binary, pattern, baseline):
        if pattern in CASES:
            v = cases_verdict(work, oracle, env, slot, pattern, CASES[pattern])
            out = kept()
        else:
            tenv = slot_env(dict(env, VG_RUNTIME_SRC=os.path.join(slot, 'rt', 'vibugen_runtime'),
                                      VG_HARNESS_SRC=os.path.join(slot, 'rt', 'harness')), slot)
            code, out = run(test_args(binary, pattern, baseline), tests_dir, tenv)
            v = verdict(code, out)
        if v in ('pass', 'timeout'):
            return v, '', out
        # the line that says what failed: the excerpt's first (sweep.excerpt), in the failing test's own lines
        return v, excerpt(out).splitlines()[0].strip()[:140], out

    # the compiler's own checks run last, so that a plant a behaviour check catches is reported as caught by it
    times = Timings(work, 'swaps')
    checks = [('blend', '^(TestBlendCases|TestPalfxCases)$'),
              ('trace', '^(TestOpsTrace|TestNonFiniteProbe|TestBlockProbe|TestCommandProbe|TestAnimProbe|TestAnimSeedStop|TestPhysProbe|TestPhysProbe40|TestAttackStop|TestLogicForms|TestIntroSkipHalt|TestVarRangeSetProbe|TestGlobalFlags)$'),
              # apart, as in sweep.py: the trace group passed the time limit (187 s, 2026-12-21)
              # and trace3 apart too: trace passed it again with six jobs, 2026-12-22
              ('trace2', '^(TestRoundStartProbe|TestTimeOverProbe)$'),
              ('trace3', '^(TestCommonProbe|TestCommonProbe640|TestBolaWorld|TestBolaWorld46|TestCameraProbe|TestCameraProbe640|TestCameraSeedMoved)$'),
              ('probe', probe),  # apart: with them, trace passes the time limit
              ('hitdef', '^(TestHitDefStorage|TestMugenVersionRefused)$'),
              ('fall', '^TestFallProbe$'),  # apart for the same reason
              ('fall58i', '^TestFallProbe58i$/^p58i(a|b|b09|r2|c|d|e|f|g|o)$'),  # its twenty runs in two groups, for the same reason
              ('fall58i2', '^TestFallProbe58i$/^p58i(h|i|j|k|l|m|mik|n|p|q)$'),
              ('ko', '^TestKOProbe$/^p59(a|b|c|d|e|f|g|v)$'),  # its runs in two groups, for the same reason
              ('ko2', '^TestKOProbe$/^p59(h1|h2|k1|k2|l1|l2|n|o|p|q|r|s|t|u|w)$'),
              ('hit', '^TestHitProbe$'),  # apart for the same reason
              ('spark', '^(TestSparkProbe|TestOffsetProbe)$'),
              ('guard', '^TestGuardProbe$'),
              ('custom', '^TestCustomStateProbe$'),
              ('bind', '^TestBindProbe$'),
              ('pause', '^TestPauseProbe$'),
              ('explod', '^TestExplodProbe$'),
              ('override', '^TestHitOverrideProbe$'),
              ('reversal', '^TestReversalDefProbe$'),
              ('sprpriority', '^TestSprPriorityProbe$'),
              ('persist', '^TestHitDefPersistProbe$'),
              ('shotset', '^TestProjectileParams$'),
              ('shot78', '^(TestProjectileProbe|TestProjectileProbesFirst)$'),
              ('bola79', '^(TestBolaWorld79a|TestBolaWorld79b|TestBolaWorld79c)$'),
              ('placed', '^TestPlacedBy$'),
              ('helper', '^(TestHelperProbe|TestHelperProbeFirst)$'),
              ('bola81', '^(TestBolaWorld81a|TestBolaWorld81b|TestBolaWorld81c|TestBolaWorld81d)$'),
              ('helperhit', '^TestHelperHitProbe$'),
              ('helpershot', '^TestHelperShotProbe$'), ('team', '^(TestTeamProbe|TestSmallProbe|TestStoredParams)$'), ('pictures', '^(TestPictureProbe|TestBlowAtShotProbe)$'), ('sum', '^TestSumProbe$'),
              ('bola83', '^(TestBolaWorld83a|TestBolaWorld83b|TestBolaWorld83c)$'),  # apart for the same reason
              ('bola83b', '^(TestBolaWorld83d|TestBolaWorld83e)$'),
              ('own', 'own'),
              ('turns', 'turns'),
              ('drawn', 'drawn'),
              ('shots', 'shots'),
              ('char', 'char'),
              ('cam', 'cam'),
              ('cmd', 'cmd'),
              ('bola53', '^(TestBolaWorld53a|TestBolaWorld53b)$'),  # apart for the same reason
              ('bola65', '^(TestBolaWorld65a|TestBolaWorld65b)$'),  # the throw, a KO and the next round
              ('bola68', '^(TestBolaWorld68a|TestBolaWorld68b)$'),  # the supers and their effects
              ('bola74', '^(TestBolaWorld74a|TestBolaWorld74c)$'),  # generated fights, in two groups for the same reason
              ('bola74b', '^(TestBolaWorld74b|TestBolaWorld74d)$'),
              ('ground', '^TestGroundShift$'),
              ('holds', '^(TestNearestProbe|TestSearchAfterMove|TestTriggerShapes)$'),
              ('fourway', '^TestExprsFourWay$/none'),
              ('golden', '^(TestGoldenImage|TestTurnedImage)$/^gl_compatibility$'),
              ('compiler', '^(TestBranchScratch|TestPathBudget|TestCensus)$')]

    if first_probe:
        checks.insert(0, first_probe)

    def caught_by(slot, binary, item):
        """The first check the binary fails; (name,) when a check timed out; None when one could not run."""
        for name, pattern in checks:
            v, first, _ = times.measure(slot, item, name, check, slot, binary, pattern, False)
            if v == 'timeout':
                return (name,), first
            if v == 'error':
                return None, first
            if v != 'pass':
                return name, first
        return 'nothing', ''

    def copy_compiler(slot):
        """The slot's copy of compiler/, from which its Go swaps build."""
        src = os.path.join(slot, 'compiler')
        if os.path.exists(src):
            shutil.rmtree(src)
        shutil.copytree(os.path.join(REPO, 'compiler'), src, ignore=shutil.ignore_patterns('*.exe', 'testdata'))
        return src

    def failing(slot):
        """The checks the unaltered binary does not pass on the slot's fresh runtime copy, each with its verdict:
        none, or the slot is not sound. The output of each one it fails is kept in <work>/baseline-<slot>-<check>.log,
        which nothing removes."""
        fresh_rt(slot)
        failed = []
        for name, pattern in checks:
            v, _, out = times.measure(slot, 'baseline', name, check, slot, base, pattern, True)
            if v == 'error' and name != 'golden':  # the harness failed, not a check: once more, as for a swap
                say(f'{os.path.basename(slot)}: baseline {name} error, run again')
                v, _, out = times.measure(slot, 'baseline', name, check, slot, base, pattern, True)
            if v != 'pass':
                failed.append((name, v))
                log = os.path.join(work, f'baseline-{os.path.basename(slot)}-{name}.log')
                Path(log).write_text(out, encoding='utf-8', newline='\n')
        return failed

    slots = [os.path.join(work, f'w{k}') for k in range(jobs())]
    for slot in slots:
        copy_compiler(slot)
    build(os.path.join(slots[0], 'compiler'), base)  # from a copy, as each Go swap's binary is
    for cmd, where in ((['go', 'build', '-o', oracle, '.'], os.path.join(HERE, 'oracle')), ([oracle, '-gen', work], work), ([oracle, '-own', work], work)):
        code, log = run(cmd, where, env)
        if code != 0:
            raise RuntimeError('the oracle did not write its cases:\n' + log)
    no_golden = False
    with concurrent.futures.ThreadPoolExecutor(len(slots)) as pool:
        for slot, failed in zip(slots, pool.map(failing, slots)):
            if failed == [('golden', 'error')]:  # no display or GPU renderer here: the golden image cannot run
                no_golden = True
            elif failed:
                sys.exit(f'the unaltered code fails {", ".join(n for n, _ in failed)} in {slot}; its output is kept in '
                         f'{work}/baseline-{os.path.basename(slot)}-*.log')
    if no_golden:
        checks[:] = [c for c in checks if c[0] != 'golden']
        say('the golden image cannot run here (no display or GPU renderer): what only it can fail is not judged')

    def one(slot, swap, alone=False):
        """The swap's first failing check. A timeout among other runs gives 'deferred': the swap runs again alone at
        the end, where a timeout is a catch, named (timeout, alone)."""
        form, path, label, pairs = swap
        rt = fresh_rt(slot)
        if path.startswith('runtimes/'):
            p = os.path.join(rt, os.path.relpath(path, 'runtimes/godot'))
            text = apply(Path(p).read_text(encoding='utf-8'), pairs)
            Path(p).write_text(text, encoding='utf-8', newline='\n')
            binary = base
        else:
            mut = os.path.join(slot, 'mut.test' + exe)
            p = os.path.join(slot, 'compiler', os.path.relpath(path, 'compiler'))
            original = Path(p).read_text(encoding='utf-8')
            text = apply(original, pairs)
            Path(p).write_text(text, encoding='utf-8', newline='\n')
            try:
                build(os.path.join(slot, 'compiler'), mut)
            finally:
                Path(p).write_text(original, encoding='utf-8', newline='\n')
            binary = mut
        item = f'{form}: {label}' + (' (alone)' if alone else '')
        by, first = caught_by(slot, binary, item)
        if by is None:  # the harness failed, not a check: once more
            by, first = caught_by(slot, binary, item)
        if isinstance(by, tuple):
            by = f'{by[0]} (timeout, alone)' if alone else 'deferred'
        if by is None:
            by = 'error: the harness failed twice'
        if by == 'nothing' and no_golden:
            by = 'error: not judged, only the golden image could fail it, and it needs a display and a GPU'
        say(f'{form}: {label}: {by}')
        return by, first

    results = in_slots(work, all_swaps, jobs(), one)
    # each swap that timed out among others runs again alone, one job, nothing else running
    for k, swap in enumerate(all_swaps):
        if results[k][0] == 'deferred':
            results[k] = one(slots[0], swap, alone=True)
    rows = [f'| {form} | `{os.path.basename(path)}` | {label.replace("|", "&#124;")} | {by} | '
            f'{first.replace("|", "&#124;")} |' for (form, path, label, _), (by, first) in zip(all_swaps, results)]
    missed = [f'{form}: {label}' for (form, _, label, _), (by, _) in zip(all_swaps, results) if by == 'nothing']
    with open(os.path.join(work, 'swaps.md'), 'w', encoding='utf-8', newline='\n') as w:
        if first_probe:  # first-catcher labels change with --first: the table says so
            w.write(f'Made with --first {first_probe[0]}: its check runs before the others, so a swap it fails is '
                    'labelled with it here, where a run without the flag may label it otherwise.\n\n')
        w.write('| Form | File | Swap | Failed by | First failing line |\n|---|---|---|---|---|\n' + '\n'.join(rows) + '\n')
    by_form = {}
    for (form, _, _, _), (by, _) in zip(all_swaps, results):
        t = by_form.setdefault(form, [0, 0, 0])
        t[0] += 1
        t[1] += by == 'nothing'
        t[2] += by.startswith('error')
    print(f'{len(rows)} swaps, {len(missed)} that no check fails; by form: '
          + ', '.join(f'{f} {n - m - e} of {n} fail a check' + (f' ({e} not judged)' if e else '')
                      for f, (n, m, e) in by_form.items()))
    for m in missed:
        print('  ' + m)
    errors = [f'{form}: {label}' for (form, _, label, _), (by, _) in zip(all_swaps, results) if by.startswith('error')]
    if errors:
        sys.exit(f'{len(errors)} swaps not judged (the harness failed twice, or only the golden image, which cannot run '
                 f'here, could fail them): ' + '; '.join(errors))


if __name__ == '__main__':
    finish(main)
