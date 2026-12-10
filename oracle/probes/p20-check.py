"""Check probe 20's headless trace against oracle/probes/p20-clean-palfx.md.

    python oracle/probes/p20-check.py <out folder>/p20.trace
"""
import sys

L, state = {}, {}
t = None
for line in open(sys.argv[1]):
    a = line.split()
    if not a:
        continue
    if a[0] == 'T':
        t = int(a[1])
    elif a[0] == 'E' and a[5] == '0':
        state[(t, int(a[4]))] = int(a[7])
    elif a[0] == 'L':
        L[(t, int(a[1]))] = line[len('L ' + a[1] + ' '):].strip()
ids = sorted({i for (_, i) in L})
P1, P2 = ids[0], ids[1]
fails = []


def chk(n, ok, d=''):
    print(('ok   ' if ok else 'FAIL ') + n + (': ' + str(d) if d else ''))
    if not ok:
        fails.append(n)


A = min(tt for (tt, p) in state if p == 1 and state[(tt, p)] == 230)
chk('1 A is tick 140', A == 140, A)
eadd = ['30 0 -20', '58 14 -20', '70 20 -20', '58 14 -20', '30 0 -20', '2 -14 -20', '-10 -20 -20', '2 -14 -20']
bad = []
for k in range(20):
    want = ('enable true time %d cycle [8 0 0 0] sintime [%d 0 0 0] add [30 0 -20] mul [256 200 256] sinadd [40 20 0] '
            'color 0.5 hue 0 invertall true eadd [%s] emul [256 200 256] ecolor 0.5 ehue 0 einvertall true'
            % (19 - k, (k + 1) % 8, eadd[k % 8]))
    if L[(A + k, P1)] != want:
        bad.append((A + k, L[(A + k, P1)]))
chk('2 P1 on A + k, k = 0..19', not bad, bad[:2])
end = ('enable false time 0 cycle [8 0 0 0] sintime [4 0 0 0] add [30 0 -20] mul [256 200 256] sinadd [40 20 0] '
       'color 0.5 hue 0 invertall true eadd [58 14 -20] emul [256 200 256] ecolor 0.5 ehue 0 einvertall true')
chk('3 ended from A + 20', all(L[(tt, P1)] == end for (tt, i) in L if i == P1 and tt >= A + 20),
    [L[(tt, P1)] for (tt, i) in L if i == P1 and tt >= A + 20 and L[(tt, P1)] != end][:1])
chk('4 P2 never enabled', all(not v.startswith('enable true') for (tt, i), v in L.items() if i == P2))
print(len(fails), 'failed')
sys.exit(1 if fails else 0)
