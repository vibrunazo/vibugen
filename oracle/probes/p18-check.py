"""Check probe 18's trace against oracle/probes/p18-clean-hitdef.md.

    python oracle/probes/p18-check.py <out folder>/p18.trace
"""
import sys

E = {}
for line in open(sys.argv[1]):
    a = line.split()
    if a and a[0] == 'E' and a[5] == '0':
        E[(int(a[1]), int(a[4]))] = dict(state=int(a[7]), mtype=a[9], posx=float(a[10]), life=int(a[16]),
                                         power=int(a[17]), ctrl=int(a[18]), hitpause=int(a[20]), shake=int(a[22]))
P = lambda t, p: E[(t, p)]
fails = []


def chk(n, ok, d=''):
    print(('ok   ' if ok else 'FAIL ') + n + (': ' + str(d) if d else ''))
    if not ok:
        fails.append(n)


A = min(t for (t, p) in E if p == 1 and E[(t, p)]['state'] == 200)
chk('1 A is tick 140', A == 140, A)
chk('3 on A: P1 hitpause 8; P2 state 5000, move type H, hitpause 0, shake 10, life 1000',
    P(A, 1)['hitpause'] == 8 and P(A, 2)['state'] == 5000 and P(A, 2)['mtype'] == 'H' and P(A, 2)['hitpause'] == 0
    and P(A, 2)['shake'] == 10 and P(A, 2)['life'] == 1000, (P(A, 1), P(A, 2)))
chk('4 on A + 1: P2 life 950; P1 power +35, P2 power +30',
    P(A + 1, 2)['life'] == 950 and P(A + 1, 1)['power'] - P(A, 1)['power'] == 35 and
    P(A + 1, 2)['power'] - P(A, 2)['power'] == 30)
chk('5 P1 hitpause 8 - k, 0 from A + 8; P1 does not move',
    all(P(A + k, 1)['hitpause'] == max(0, 8 - k) for k in range(20)) and all(P(A + k, 1)['posx'] == -70 for k in range(38)))
chk('6 P2 shake 10 - k on A + k, k = 0..10', all(P(A + k, 2)['shake'] == 10 - k for k in range(11)))
chk('7 P2 in 5000 on A..A + 10, 5001 on A + 11',
    all(P(A + k, 2)['state'] == 5000 for k in range(11)) and P(A + 11, 2)['state'] == 5001)
chk('8 P1 back in state 0 with control on A + 38',
    P(A + 37, 1)['state'] == 200 and P(A + 38, 1)['state'] == 0 and P(A + 38, 1)['ctrl'] == 1)
print(len(fails), 'failed')
sys.exit(1 if fails else 0)
