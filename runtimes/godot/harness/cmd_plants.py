#!/usr/bin/env python3
"""Does the command cases' check see a wrong bound or a wrong operand in the command matcher? Plants, written for vibugen.

The sweep (sweep.py) deletes statements; it never turns < into <= or reads a sibling's counter. Each plant here changes
one bound, operand or table entry of vibugen_runtime/input in a copy of the runtime, and runs the harness's command
cases (run.sh <work> cmd) on it: a plant must make them fail. Some plants are equivalent, and say why: no case can
tell them apart, and the run fails if one is caught, since then its reason is wrong. A check that could not run (the
kit did not start or run Godot, the harness wrote nothing) is an error, not a catch: the plant runs once more, and one
that errs twice is reported as not judged and fails the run. A hang the kit's timeout ends is a catch.

    python runtimes/godot/harness/cmd_plants.py <work folder> [--jobs <n>]

Needs Go (cgo off), Python, and GODOT_BIN, the Godot 4.8 engine, which runs only through the owner's kit
(addons/godot_kit). Prints one line per plant with the count of cases that fail, and fails if kit.py leftovers then
finds a Godot that names the work folder.
"""
import os
import shutil
import sys

from sweep import GODOT_ROOT, HERE, KIT, in_slots, jobs, leftovers, run, say, slot_env

CMD = 'vibugen_runtime/input/command.gd'
BUF = 'vibugen_runtime/input/input_buffer.gd'
LIST = 'vibugen_runtime/input/command_list.gd'
SOCD = 'vibugen_runtime/input/input_reader.gd'

# (label, file, the text, what it becomes, None or why no case can tell it apart)
PLANTS = [
    ('curtime < as <=', CMD, 'if not complete_frame and cur_time < max_time:',
     'if not complete_frame and cur_time <= max_time:', None),
    ('a step timer > as >=', CMD, 'if max_step_time > 0 and step_timers[i] > max_step_time:',
     'if max_step_time > 0 and step_timers[i] >= max_step_time:', None),
    ('a charge < as <=', CMD, 'ibuf.state_charge(k.key, k.tilde, k.dollar) < k.charge_time:',
     'ibuf.state_charge(k.key, k.tilde, k.dollar) <= k.charge_time:', None),
    ('charge_time > 1 as > 0', CMD, 'if k.charge_time > 1 and', 'if k.charge_time > 0 and', None),
    ('a press == 1 as >= 1', CMD, 'if t <= 0 or not k.slash and t != 1:', 'if t <= 0:', None),
    ('no curtime reset at step 0', CMD, 'if i == 0:\n\t\t\t\tcur_time = 0', 'if false:\n\t\t\t\tcur_time = 0', None),
    ('the previous step kept on a match', CMD, 'if i > 0:\n\t\t\t\tcompleted[i - 1] = false',
     'if false:\n\t\t\t\tcompleted[i - 1] = false', None),
    ("_check_key's release test inverted", CMD, 'if sk.key == k and sk.tilde:', 'if sk.key == k and not sk.tilde:',
     None),
    ('no buffer countdown', CMD, 'cur_buf_time -= 1', 'pass', None),
    ('the ">" check without its L and R stop', CMD, 'if CommandKey.is_ikemen_only(sk.key):', 'if false:', None),
    ('a completed command takes maxbuftime', CMD, 'cur_buf_time = maxi(cur_buf_time, max_buf_time + extratime)',
     'cur_buf_time = max_buf_time + extratime', None),
    ('a button release without its previous value', BUF, 'if button_buf[i] < 0 or button_prev[i] > 0:',
     'if button_buf[i] < 0:',
     'state then reads 0 instead of a negative number, and every reader compares it with > 0 or == 1'),
    ("$UB's release reads B for F", BUF, 'return mini(absi(d_buf), absi(f_buf))', 'return mini(absi(d_buf), absi(b_buf))',
     None),
    ("$DB's hold reads F for B", BUF, 'held = d_buf > 0 and b_buf > 0', 'held = d_buf > 0 and f_buf > 0', None),
    ("DB's charge reads F for B", BUF, 'mini(d_prev, b_prev))', 'mini(d_prev, f_prev))', None),
    ("$UF's charge reads B for F", BUF, 'return mini(u_prev, f_prev)', 'return mini(u_prev, b_prev)', None),
    ('a charge without the int32 wrap', BUF, 'return maxi(0, mini(S.i32(-conflict), held))',
     'return maxi(0, mini(-conflict, held))', None),
    # an idle command's early way out (Command.step)
    ('idle: out before the buffer time counts down', CMD, 'if cur_buf_time > 0 and not hold:',
     'if not steps.is_empty() and cur_time == 0 and not completed.has(true) and not steps[0].or_logic and not _keys_match(steps[0], ibuf):\n\t\treturn\n\tif cur_buf_time > 0 and not hold:', None),
    ('idle: the buffer time counts down in a pause', CMD, 'if cur_buf_time > 0 and not hold:',
     'if cur_buf_time > 0 and (not hold or cur_time == 0 and not completed.has(true)):', None),
    ('idle: by the first step alone', CMD, 'if cur_time == 0 and not completed.has(true) and not steps', 'if not steps', None),
    ('idle: by the time alone', CMD, 'if cur_time == 0 and not completed.has(true) and', 'if cur_time == 0 and', None),
    ('idle: by the steps alone', CMD, 'if cur_time == 0 and not completed.has(true) and', 'if not completed.has(true) and', None),
    ('idle: the first step as a press only', CMD, 'and not _keys_match(steps[0], ibuf):',
     'and steps[0].keys.any(func(k: CommandKey) -> bool: return ibuf.state(k.key, k.tilde, k.dollar) != 1):', None),
    ('idle: the first step without "~"', CMD, 'and not _keys_match(steps[0], ibuf):',
     'and steps[0].keys.any(func(k: CommandKey) -> bool: return ibuf.state(k.key, false, k.dollar) <= 0):', None),
    ('idle: the first step by its first key', CMD, 'and not _keys_match(steps[0], ibuf):',
     'and (steps[0].keys.is_empty() or ibuf.state(steps[0].keys[0].key, steps[0].keys[0].tilde, steps[0].keys[0].dollar) <= 0):', None),
    ('idle: "|" does not stop', CMD, ' and not steps[0].or_logic and', ' and', None),
    # what each named key reads, worked out once a tick (InputBuffer.readings)
    ('readings: before the buttons are read', BUF,
     '\tfor i in 10:\n\t\tbutton_buf[i] = _advance(buttons & (1 << i) != 0, button_buf[i])\n\t_read_keys()\n',
     '\t_read_keys()\n\tfor i in 10:\n\t\tbutton_buf[i] = _advance(buttons & (1 << i) != 0, button_buf[i])\n', None),
    ('readings: kept through a reset', BUF, '\treader.reset()\n\t_read_keys()\n', '\treader.reset()\n',
     'nothing is stepped between a reset and the next tick\'s input, which works the readings out again'),
    ('readings: "~" and "$" share a place', BUF, 'int(k.tilde) << 1 | int(k.dollar)', 'int(k.tilde or k.dollar)', None),
    ('readings: "$" is not told apart', BUF, ' | int(k.dollar)\n', '\n', None),
    ('readings: a second list takes the first one\'s places', LIST, '\tbuffer = p_buffer\n',
     '\tbuffer = p_buffer\n\tbuffer._places.clear()\n\tbuffer._named.clear()\n', None),
    ('readings: a refused key has a place', BUF, '\tif CommandKey.is_ikemen_only(k.key):\n\t\treturn -1\n', '', None),
    # commands at rest, grouped by their first step (CommandList.step)
    ('at rest: a buffered command is not stepped', CMD, 'return cur_buf_time <= 0 and cur_time == 0 and', 'return cur_time == 0 and', None),
    ('at rest: by the steps alone', CMD, 'return cur_buf_time <= 0 and cur_time == 0 and', 'return cur_buf_time <= 0 and', None),
    ('at rest: by the time alone', CMD, 'cur_time == 0 and not completed.has(true)\n', 'cur_time == 0\n', None),
    ('at rest: "|" does not stop', CMD, 'return first.or_logic or _keys_match(first, ibuf)', 'return not first.or_logic and _keys_match(first, ibuf)', None),
    ('at rest: an awake command stepped twice', LIST, 'if c.at_rest(): # the others are awake', 'if true:', None),
    ('at rest: only the first of a group', LIST, '\t\t\tfor c in waiting:\n', '\t\t\tfor c in waiting.slice(0, 1):\n', None),
    ('at rest: a reset leaves them awake', LIST, '\t_awake.clear()\n', '', None),
    ('at rest: "/" is not told apart', LIST, 'k.key, k.slash, k.tilde, k.dollar, k.charge_time', 'k.key, k.tilde, k.dollar, k.charge_time', None),
    ('at rest: "~" is not told apart', LIST, 'k.key, k.slash, k.tilde, k.dollar, k.charge_time', 'k.key, k.slash, k.dollar, k.charge_time', None),
    ('at rest: "$" is not told apart', LIST, 'k.key, k.slash, k.tilde, k.dollar, k.charge_time', 'k.key, k.slash, k.tilde, k.charge_time', None),
    ('at rest: a charge is not told apart', LIST, 'k.key, k.slash, k.tilde, k.dollar, k.charge_time', 'k.key, k.slash, k.tilde, k.dollar', None),
    ('at rest: "|" is not told apart', LIST, 'var first := [c.steps[0].or_logic]', 'var first := []', None),
    ('SOCD methods 1 and 3 swapped', SOCD, '1: # the one held last', '3: # the one held last', None),
]


def main():
    work = os.path.abspath(sys.argv[1])
    os.makedirs(work, exist_ok=True)
    assert os.environ.get('GODOT_BIN'), 'GODOT_BIN must name the Godot 4.8 engine'
    env = dict(os.environ, CGO_ENABLED='0')
    oracle = os.path.join(work, 'oracle' + ('.exe' if os.name == 'nt' else ''))
    assert run(['go', 'build', '-o', oracle, '.'], os.path.join(HERE, 'oracle'), env)[0] == 0
    assert run([oracle, '-gen', work], work)[0] == 0

    def harness(slot):
        """'pass', 'fail' with the count of cases that differ, 'timeout', or 'error' (the harness failed)."""
        res = os.path.join(slot, 'cmd.results')
        if os.path.exists(res):
            os.remove(res)
        code, _ = run([sys.executable, KIT, 'scratch', 'harness/runner.gd', '--project', os.path.join(slot, 'rt'),
                       '--no-import', '--strict', '--follow-parent', '--timeout', '120', '--',
                       'res://harness/cmd_adapter.gd', 'cmd', os.path.join(work, 'cmd.cases'), res, 'vg-work=' + slot],
                      work, slot_env(env, slot))
        if code in ('timeout', 124):
            return 'timeout'
        if code == 3:
            return 'fail (a script error)'
        if code == 2 or not os.path.exists(res):
            return 'error'
        code, out = run([oracle, '-compare', os.path.join(work, 'cmd.expected'), res], work)
        return 'pass' if code == 0 else 'fail: ' + out.strip().split('\n')[-1].split(' (left out')[0]

    def fresh(slot, plant=None):
        rt = os.path.join(slot, 'rt')
        if os.path.exists(rt):
            shutil.rmtree(rt)
        shutil.copytree(GODOT_ROOT, rt, ignore=shutil.ignore_patterns('.godot', 'oracle'))
        if plant:
            _, f, old, new, _ = plant
            p = os.path.join(rt, f)
            s = open(p, encoding='utf-8').read()
            assert s.count(old) == 1, f'{plant[0]}: the text occurs {s.count(old)} times in {f}'
            s = s.replace(old, new)
            if plant[0] == 'SOCD methods 1 and 3 swapped':
                assert s.count('3: # the one held first') == 1
                s = s.replace('3: # the one held first', '1: # the one held first')
            open(p, 'w', encoding='utf-8', newline='\n').write(s)

    def baseline(slot):
        fresh(slot)
        return harness(slot)

    if baseline(os.path.join(work, 'w0')) != 'pass':
        sys.exit('the unaltered runtime does not pass the command cases')

    def one(slot, plant):
        fresh(slot, plant)
        v = harness(slot)
        if v == 'error':  # the harness failed, not the check: once more
            v = harness(slot)
        say(f'{plant[0]}: {v}')
        return v

    verdicts = in_slots(work, PLANTS, jobs(), one)
    wrong = []
    for plant, v in zip(PLANTS, verdicts):
        label, why = plant[0], plant[4]
        if v == 'error':
            wrong.append(f'{label}: not judged, the harness failed twice')
        elif why is None and v == 'pass':
            wrong.append(f'{label}: no case fails')
        elif why is not None and v != 'pass':
            wrong.append(f'{label}: caught, though called equivalent ({why})')
    caught = sum(1 for p, v in zip(PLANTS, verdicts) if p[4] is None and v != 'pass' and v != 'error')
    print(f'{len(PLANTS)} plants: {caught} caught, {sum(1 for p in PLANTS if p[4])} equivalent as stated'
          if not wrong else f'{len(PLANTS)} plants, {len(wrong)} wrong')
    for w in wrong:
        print('  ' + w)
    leftovers(work)
    if wrong:
        sys.exit(1)


if __name__ == '__main__':
    main()
