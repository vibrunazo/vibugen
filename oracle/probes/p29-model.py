# Probe 29's expected values, written for vibugen, from reading IKEMEN GO v1.0.0 (bytecode.go StateBlock.Run 4575-4732,
# changeState.Run 5196-5222; char.go changeStateEx 6727-6756, stateChange1 6561-6676, stateChange2 6704-6725,
# actionRun 11922-12192; compiler.go 6893-6902 for persistent). Written before any run.
#
# State 1000's controllers, in order (c: the row's name; ps: persistent; io: the interpreter only):
#   c0  VarSet var(10) = var(10) + 1
#   c1  VelSet x
#   c2  VelSet y = ifelse(var(10) % 2 = 1, -0.5, 0.5)
#   c3  VarSet var(20) = var(20) + 1, trigger1 = var(10) % 3 = 0
#   c4  VarSet var(21) = var(21) + 1, persistent 0          (io)
#   c5  VarSet var(22) = var(22) + 1, persistent 2          (io)
#   c6  VarSet var(23) = var(23) + 1, persistent 3          (io)
#   c7  VarSet var(24) = var(24) + 1, persistent 2, trigger1 = var(10) % 2 = 0  (io)
#   c8  VarSet var(29) = var(29) + 1, persistent 200        (io)
#   c9  VarAdd var(25) += 2                                 (io)
#   c10 VarAdd fvar(26) += 0.25                             (io)
#   c11 ChangeState 1000, trigger1 = var(10) % 10 = 4
#   c12 VarSet var(27) = var(27) + 1
import sys

MAXI = 2**31 - 1


def persist(p):
    if p > 128:
        return 1
    if p != 1 and p <= 0:
        return MAXI
    return p


ROWS = [  # (name, persistent, trigger, action)
    ('c0', 1, None, lambda v: v.__setitem__(10, v[10] + 1)),
    ('c1', 1, None, None),
    ('c2', 1, None, lambda v: v.__setitem__('vy', -0.5 if v[10] % 2 == 1 else 0.5)),
    ('c3', 1, lambda v: v[10] % 3 == 0, lambda v: v.__setitem__(20, v[20] + 1)),
    ('c4', persist(0), None, lambda v: v.__setitem__(21, v[21] + 1)),
    ('c5', persist(2), None, lambda v: v.__setitem__(22, v[22] + 1)),
    ('c6', persist(3), None, lambda v: v.__setitem__(23, v[23] + 1)),
    ('c7', persist(2), lambda v: v[10] % 2 == 0, lambda v: v.__setitem__(24, v[24] + 1)),
    ('c8', persist(200), None, lambda v: v.__setitem__(29, v[29] + 1)),
    ('c9', 1, None, lambda v: v.__setitem__(25, v[25] + 2)),
    ('c10', 1, None, lambda v: v.__setitem__('f26', v['f26'] + 0.25)),
    ('c11', 1, lambda v: v[10] % 10 == 4, 'change'),
    ('c12', 1, None, lambda v: v.__setitem__(27, v[27] + 1)),
]


def run_state(v, ps):
    """StateBlock.Run for each row: whether a ChangeState stopped the state."""
    for i, (name, p, trig, act) in enumerate(ROWS):
        if ps[i] != MAXI:
            ps[i] -= 1
        if ps[i] > 0:
            continue
        if trig is not None and not trig(v):
            continue
        if act == 'change':
            return True  # stop: the block returns before its counter is set
        if act is not None:
            act(v)
        ps[i] = p
    return False


def tick(v, st, first):
    """One tick of actionRun for a player in state 1000 (state -1 changes nothing once there)."""
    if first:  # entry: state -1's ChangeState waits for stateChange2, which runs the Statedef
        st['ps'] = [0] * len(ROWS)
        v['vy'] = 0.0
        st['entries'] += 1
    changed = run_state(v, st['ps'])
    nest = 0
    while changed and nest < 2500:  # changeStateEx's loop: stateChange1 (new counters), stateChange2, run
        st['ps'] = [0] * len(ROWS)
        v['vy'] = 0.0  # the Statedef's velset = 0, 0
        st['entries'] += 1
        nest += 1
        changed = run_state(v, st['ps'])
    v['y'] += v['vy']


def main():
    v = {k: 0 for k in (10, 20, 21, 22, 23, 24, 25, 27, 29)}
    v.update({'f26': 0.0, 'vy': 0.0, 'y': 0.0})
    st = {'entries': 0}
    print('tick v10 v20 v21 v22 v23 v24 v29 v25 f26 v27 vel_y pos_y entries')
    for t in range(140, 170):
        tick(v, st, t == 140)
        print(t, v[10], v[20], v[21], v[22], v[23], v[24], v[29], v[25], v['f26'], v[27], v['vy'], v['y'],
              st['entries'])


main()
