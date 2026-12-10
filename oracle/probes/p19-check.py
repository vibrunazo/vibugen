"""Check probe 19's trace against oracle/probes/p19-clean-projectile.md.

    python oracle/probes/p19-check.py <out folder>/p19.trace
"""
import sys

E, P = {}, {}
for line in open(sys.argv[1]):
    a = line.split()
    if a and a[0] == 'E' and a[5] == '0':
        E[(int(a[1]), int(a[4]))] = dict(state=int(a[7]), mtype=a[9], life=int(a[16]), power=int(a[17]), ctrl=int(a[18]),
                                         hitpause=int(a[20]), shake=int(a[22]))
    elif a and a[0] == 'P':
        P[int(a[1])] = dict(id=int(a[4]), x=float(a[5]), y=float(a[6]))
Q = lambda t, p: E[(t, p)]
fails = []


def chk(n, ok, d=''):
    print(('ok   ' if ok else 'FAIL ') + n + (': ' + str(d) if d else ''))
    if not ok:
        fails.append(n)


A = min(t for (t, p) in E if p == 1 and E[(t, p)]['state'] == 210)
C = A + 22
chk('1 A is tick 140', A == 140, A)
chk('2 projectile x = -36 + 4k, y -40, until it hits', all(t in P and P[t]['x'] == -36 + 4 * (t - A) and P[t]['y'] == -40
                                                          for t in range(A, C)), sorted(P)[:1] + sorted(P)[-1:])
chk('3, 4 contact on A + 22: P2 state 5000, H, shake 8, life 1000; P1 no hitpause',
    Q(C, 2)['state'] == 5000 and Q(C, 2)['mtype'] == 'H' and Q(C, 2)['shake'] == 8 and Q(C, 2)['life'] == 1000 and
    Q(C - 1, 2)['state'] == 0 and Q(C, 1)['hitpause'] == 0)
chk('4 the projectile at x 52 on A + 22', C in P and P[C]['x'] == 52, P.get(C))
chk('5 the projectile frozen at 52 on A + 22 to A + 27, gone from A + 28',
    all(t in P and P[t]['x'] == 52 for t in range(C, C + 6)) and all(t not in P for t in range(C + 6, C + 30)),
    'last P line on tick %d' % max(P))
chk('6 on A + 23: P2 life 960; P2 power +24, P1 power +28',
    Q(C + 1, 2)['life'] == 960 and Q(C + 1, 2)['power'] - Q(C, 2)['power'] == 24 and
    Q(C + 1, 1)['power'] - Q(C, 1)['power'] == 28)
chk('7 P2 shake 8 - k; state 5001 from A + 31',
    all(Q(C + k, 2)['shake'] == 8 - k for k in range(9)) and Q(A + 30, 2)['state'] == 5000 and Q(A + 31, 2)['state'] == 5001)
chk('8 P1 no hitpause; state 0 with control on A + 40',
    all(Q(t, 1)['hitpause'] == 0 for t in range(A, A + 41)) and Q(A + 39, 1)['state'] == 210 and Q(A + 40, 1)['state'] == 0
    and Q(A + 40, 1)['ctrl'] == 1)
print(len(fails), 'failed')
sys.exit(1 if fails else 0)
