"""Check probe 17's trace against oracle/probes/p17-clean-movement.md.

    python oracle/probes/p17-check.py <out folder>/p17.trace
"""
import struct
import sys

f = lambda x: struct.unpack('f', struct.pack('f', x))[0]
T, E = {}, {}
for line in open(sys.argv[1]):
    a = line.split()
    if not a:
        continue
    if a[0] == 'T':
        T[int(a[1])] = float(a[6])
    elif a[0] == 'E' and a[5] == '0':
        E[(int(a[1]), int(a[4]))] = dict(state=int(a[7]), posx=float(a[10]), posy=float(a[11]), velx=float(a[12]),
                                         vely=float(a[13]), ctrl=int(a[18]))
P = lambda t, p=1: E[(t, p)]
wx = lambda t, p=1: T[t] + P(t, p)['posx']
fails = []


def chk(n, ok, d=''):
    print(('ok   ' if ok else 'FAIL ') + n + (': ' + str(d) if d else ''))
    if not ok:
        fails.append(n)


first_ctrl = min(t for (t, p) in E if p == 1 and E[(t, p)]['ctrl'] == 1 and t > 50)
chk('1 control from tick 140', first_ctrl == 140, first_ctrl)
x, bad = f(-70.0), []
for k in range(20):
    x, t = f(x + f(2.4)), 150 + k
    if P(t)['state'] != 20 or abs(wx(t) - x) > 1e-3 or abs(P(t)['velx'] - f(f(2.4) * f(0.85))) > 1e-5:
        bad.append((t, P(t)['state'], wx(t), x, P(t)['velx']))
chk('2 walking forward 150..169', not bad, bad[:3])
chk('3 stop: 170 state 0 x -19.96 velx 1.734; 171 x -19.96 velx 0',
    P(170)['state'] == 0 and abs(wx(170) + 19.96) < 1e-3 and abs(P(170)['velx'] - 1.734) < 1e-4 and
    abs(wx(171) + 19.96) < 1e-3 and P(171)['velx'] == 0)
chk('4 state 40 on 190..192, on the ground',
    all(P(t)['state'] == 40 and P(t)['posy'] == 0 for t in (190, 191, 192)) and P(189)['state'] == 0)
y, v, bad = f(0), f(-8.4), []
for t in range(193, 232):
    y, v = f(y + v), f(v + f(0.44))
    if P(t)['state'] != 50 or abs(P(t)['posy'] - y) > 1e-4 or abs(P(t)['vely'] - v) > 1e-4 or abs(wx(t) + 19.96) > 1e-3:
        bad.append((t, P(t)['state'], P(t)['posy'], y))
chk('5 airborne 193..231: state 50, y and vely as computed, x -19.96', not bad, bad[:3])
chk('6 landing: 232 state 52 y 0 vely 0; 233 52; 234 state 0 with ctrl',
    P(232)['state'] == 52 and P(232)['posy'] == 0 and P(232)['vely'] == 0 and P(233)['state'] == 52 and
    P(234)['state'] == 0 and P(234)['ctrl'] == 1)
x, bad = f(-19.959978103637695), []
for k in range(10):
    x, t = f(x + f(-2.2)), 250 + k
    if P(t)['state'] != 20 or abs(wx(t) - x) > 1e-3 or abs(P(t)['velx'] - f(f(-2.2) * f(0.85))) > 1e-5:
        bad.append((t, P(t)['state'], wx(t), x, P(t)['velx']))
chk('7 walking back 250..259', not bad, bad[:3])
chk('8 stop: 260 state 0, x -41.96, velx 0',
    P(260)['state'] == 0 and abs(wx(260) + 41.96) < 1e-3 and P(260)['velx'] == 0)
chk('9 P2 state 0 at x 70 from 140', all(P(t, 2)['state'] == 0 and abs(wx(t, 2) - 70) < 1e-3 for t in range(140, 300)))
print(len(fails), 'failed')
sys.exit(1 if fails else 0)
