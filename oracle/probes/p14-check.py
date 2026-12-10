"""Check probe 14's base trace against the expected answers in oracle/probes/p14-fixtures.md.

    python oracle/probes/p14-check.py <out folder>/p14.trace
"""
import sys
from collections import defaultdict

path = sys.argv[1]
E = defaultdict(dict)   # tick -> key -> entity
T = {}
cur = None
for line in open(path, encoding="utf-8"):
    f = line.split()
    if not f:
        continue
    if f[0] == "T":
        T[int(f[1])] = f
    elif f[0] == "E":
        t, slot, eid, pno, helper, owner, state = int(f[1]), int(f[2]), int(f[3]), int(f[4]), int(f[5]), int(f[6]), int(f[7])
        e = dict(id=eid, pno=pno, helper=helper, owner=owner, state=state, posx=float(f[10]), velx=float(f[12]),
                 pausetime=int(f[21]), cmds=f[24], v={})
        cur = e
        E[t][slot] = e
    elif f[0] == "V":
        for kv in f[3:]:
            k, v = kv.split("=")
            cur["v"][k] = float(v)

ticks = sorted(E)
fails = []


def check(name, ok, detail=""):
    print(("ok   " if ok else "FAIL ") + name + (": " + detail if detail else ""))
    if not ok:
        fails.append(name)


def players(t):
    return {e["pno"]: e for e in E[t].values() if not e["helper"]}


def helper(t, owner, state_set):
    for e in E[t].values():
        if e["helper"] and e["owner"] == owner and e["state"] in state_set:
            return e
    return None


p_ids = {p: e["id"] for p, e in players(0).items()}
H10 = {1100}
H11 = {1110}
# the pause window, from the trace
paused = [t for t in ticks if players(t)[1]["pausetime"] > 0]
print("pause: ticks", paused[0] if paused else None, "to", paused[-1] if paused else None, "(", len(paused), "ticks )",
      "pausetime at first and last:", players(paused[0])[1]["pausetime"] if paused else None,
      players(paused[-1])[1]["pausetime"] if paused else None)
before_pause = [t for t in ticks if not paused or t < paused[0]]

# 1. stcommon beside
check("1 stcommon: var(50) = 7 from tick 0, both",
      all(players(t)[p]["v"]["50"] == 7 for t in ticks for p in (1, 2)))
check("1 stcommon: state 1000 on tick 0, both", all(players(0)[p]["state"] == 1000 for p in (1, 2)),
      str([players(0)[p]["state"] for p in (1, 2)]))
# 2. && in a controller
for var, want in (("1", 2), ("11", 12), ("3", 0), ("2", 5), ("4", 0)):
    got = {players(t)[p]["v"][var] for t in ticks for p in (1, 2)}
    check(f"2 var({var}) = {want} throughout, both", got == {want}, str(got))
# 3. && in a Statedef header
check("3 var(5) = 0 throughout (first header exits early)", {players(t)[p]["v"]["5"] for t in ticks for p in (1, 2)} == {0})
check("3 var(7): 0 before tick 20, 8 from tick 20",
      all(players(t)[p]["v"]["7"] == (8 if t >= 20 else 0) for t in ticks for p in (1, 2)),
      str([(t, players(t)[1]["v"]["7"]) for t in (19, 20, 21)]))
# 4. repeated parameter
check("4 var(30) = 111", {players(t)[p]["v"]["30"] for t in ticks for p in (1, 2)} == {111})
# 5. nested redirects
want5 = {1: (20, 22, 10), 2: (10, 12, 20)}
bad = [(t, p, tuple(players(t)[p]["v"][k] for k in ("f1", "f2", "f3"))) for t in before_pause if t >= 1 for p in (1, 2)
       if tuple(players(t)[p]["v"][k] for k in ("f1", "f2", "f3")) != want5[p]]
check("5 nested redirects from tick 1", not bad, str(bad[:3]))
t0 = {p: tuple(players(0)[p]["v"][k] for k in ("f1", "f2", "f3")) for p in (1, 2)}
check("5 nested redirects on tick 0: P1 0,0,10; P2 10,0,20", t0 == {1: (0, 0, 10), 2: (10, 0, 20)}, str(t0))
# 6. run order
bad10, bad11, bad22 = [], [], []
for t in before_pause:
    if t < 1 or t + 1 not in E:
        continue
    for p in (1, 2):
        pl, owner = players(t)[p], p_ids[p]
        h10, h10n, h11 = helper(t, owner, H10), helper(t + 1, owner, H10), helper(t, owner, H11)
        if t + 1 in before_pause and h10n and pl["v"]["f10"] != h10n["v"]["f10"]:
            bad10.append((t, p, pl["v"]["f10"], h10n["v"]["f10"]))
        if pl["v"]["f11"] != h11["v"]["f10"]:
            bad11.append((t, p, pl["v"]["f11"], h11["v"]["f10"]))
        if h10["v"]["22"] != t or h11["v"]["22"] != t + 1:
            bad22.append((t, p, h10["v"]["22"], h11["v"]["22"]))
check("6 a player reads helper 10 (runs before) moved: its own read on the next tick", not bad10, str(bad10[:3]))
check("6 a player reads helper 11 (runs after) not yet moved: its own read on the same tick", not bad11, str(bad11[:3]))
check("6 helper 10 reads its parent's counter before the parent's turn (t), helper 11 after (t + 1)", not bad22,
      str(bad22[:3]))
h0 = [(helper(0, p_ids[p], H10)["v"]["22"], helper(0, p_ids[p], H11)["v"]["22"]) for p in (1, 2)]
check("6 on tick 0 both helpers read 1", h0 == [(1, 1), (1, 1)], str(h0))
# 7. state change from -2
check("7 state 1001 on tick 20, 1000 on tick 19", all(players(20)[p]["state"] == 1001 and players(19)[p]["state"] == 1000
                                                      for p in (1, 2)))
check("7 var(8) = 100 on tick 20", all(players(20)[p]["v"]["8"] == 100 for p in (1, 2)),
      str([players(20)[p]["v"]["8"] for p in (1, 2)]))
check("7 var(9) stops at 19", all(players(t)[p]["v"]["9"] == min(t, 19) for t in before_pause for p in (1, 2)),
      str([(t, players(t)[1]["v"]["9"]) for t in (18, 19, 20, 21)]))
# 8. AnimElemTime
def anim_time(t):
    return t if t <= 10 else [10, 5, 6, 7, 8, 9][(t - 10) % 6]
def elem(t):
    if t <= 3:
        return 1
    if t <= 6:
        return 2
    if t <= 9:
        return 3
    return 2 if anim_time(t) in (10, 5, 6) else 3
bad8 = []
for t in range(0, 31):
    for p in (1, 2):
        v = players(t)[p]["v"]
        a = anim_time(t)
        want = (a, a - 4, a - 7, elem(t), a - 10, 1 if a == 4 else 0, 1 if a == 0 else 0)
        got = tuple(int(v[k]) for k in ("40", "41", "42", "43", "44", "45", "46"))
        if got != want:
            bad8.append((t, p, got, want))
check("8 AnimElemTime(1..3), AnimElemNo(0), AnimTime, AnimElem = 2, AnimElem = 1, ticks 0 to 30", not bad8,
      "; ".join(f"t{t} P{p} got {g} want {w}" for t, p, g, w in bad8[:6]))
# 9. VelSet z
vz = {(helper(t, p_ids[p], H11)["v"]["f20"], helper(t, p_ids[p], H11)["v"]["f21"]) for t in before_pause for p in (1, 2)}
check("9 helper 11: vel z 0.5, pos z 0", vz == {(0.5, 0.0)}, str(vz))
# 10. [Remap]
for var, ones in (("51", {5}), ("53", {11})):
    got = {t for t in ticks if players(t)[1]["v"][var] == 1}
    check(f"10 P1 var({var}) is 1 on ticks {sorted(ones)} only", got == ones, str(sorted(got)))
for var, frm in (("52", 5), ("54", 11)):
    ok = all(players(t)[1]["v"][var] == (1 if t >= frm else 0) for t in ticks)
    check(f"10 P1 var({var}) is 1 from tick {frm}", ok)
check("10 P2: vars 51..54 all 0", {players(t)[2]["v"][k] for t in ticks for k in ("51", "52", "53", "54")} == {0})
# 11. the pause
check("11 the pause starts on tick 31 and lasts 30 ticks", bool(paused) and paused[0] == 31 and len(paused) == 30,
      f"{paused[0] if paused else None}..{paused[-1] if paused else None}")
print("\n%d failed" % len(fails), fails)
