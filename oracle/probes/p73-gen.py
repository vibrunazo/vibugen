"""Probe 73's matches (p73-kfm.md), written for vibugen: the keys of each case and the states it should go through, from one table.

    python oracle/probes/p73-gen.py <out folder>            writes p73<run>.input and p73<run>.cases for each run, and p73.runs: each run's
                                                            options for IKEMEN GO | for the runtime's harness | where the
                                                            runtime stops by name on the last tick
    python oracle/probes/p73-gen.py --table                 prints the page's table

A case gives each player's keys by its own frame count, forward and back by the side the player stands on, and, for each player, the states
its trace must show in that order (others may come between) and those it must not. Only state numbers are here, nothing of the character's."""
import sys

RUNS, ORDER = {}, []
OPTIONS = {"": ("", ""), "power": ("-p1.power 3000 -p2.power 3000", "power=3000,3000"), "life": ("-p1.life 60 -p2.life 100 -p1.power 3000", "life=60,100 power=3000,0"),
           "end": ("-rounds 1 -p1.life 60", "life=60,1000"), "time": ("-time 2 -p2.life 500", "life=1000,500"), "draw": ("-time 2", "")}
SIDE = {1: 1, 2: -1}  # which way each faces: 1 to the right


class Run:
    def __init__(self, name, title, flags=""):
        self.name, self.title, self.flags = name, title, flags
        self.cases, self.events, self.at, self.side = [], [], 200, dict(SIDE)
        RUNS[name] = self
        ORDER.append(name)

    def case(self, title, length, one=(), two=(), never1=(), never2=(), crossed=False):
        self.cases.append((self.at, self.at + length - 1, title, list(one), list(two), list(never1), list(never2)))
        c = Case(self, self.at)
        self.at += length
        self.cross_after = crossed
        return c

    def swap(self):
        self.side = {1: -self.side[1], 2: -self.side[2]}


class Case:
    def __init__(self, run, at):
        self.run, self.at = run, at

    def key(self, p, a, b, what):
        """Player p holds what from a to b of the case: F, B, U, D and the buttons."""
        out = ""
        for k in what:
            if k == "F":
                k = "R" if self.run.side[p] > 0 else "L"
            elif k == "B":
                k = "L" if self.run.side[p] > 0 else "R"
            out += k
        self.run.events.append((self.at + a, self.at + b, p, out))
        return self

    def meet(self, n=32):
        return self.key(1, 0, n, "F").key(2, 0, n, "F")

    def seq(self, p, t, steps, button):
        """A command: each step held for two frames from t on, then the button for one."""
        for s in steps:
            if s:
                self.key(p, t, t + 1, s)
            t += 2
        self.key(p, t, t, button)
        return self


QCF, QCB, DP = ["D", "DF", "F"], ["D", "DB", "B"], ["F", "D", "DF"]
FF = ["F", "", "F"]
NORMALS = {"x": 200, "y": 210, "a": 230, "b": 240}
LOW = {"x": 400, "y": 410, "a": 430, "b": 440}
AIR = {"x": 600, "y": 610, "a": 630, "b": 640}
HIT = [5000, 5001]

# ---- a: the movement
r = Run("a", "the movement")
r.case("both walk to each other", 40, [20, 0], [20, 0]).meet(30)
r.case("P1 walks back", 40, [20, 0], []).key(1, 0, 20, "B")
r.case("P1 crouches and stands", 50, [10, 11, 12, 0]).key(1, 0, 25, "D")
r.case("P1 jumps up", 60, [40, 50, 52, 0]).key(1, 0, 2, "U")
r.case("P1 jumps up twice", 100, [40, 50, 45, 50, 52, 0]).key(1, 0, 2, "U").key(1, 22, 25, "U")
r.case("P1 runs", 60, [100, 0]).seq(1, 0, FF, "F").key(1, 7, 25, "F")
r.case("P1 hops back", 60, [105, 106, 0]).seq(1, 0, ["B", ""], "B").key(1, 5, 5, "B")
r.case("P1 jumps back, and P2 up", 80, [40, 50, 52, 0], [40, 50, 52, 0]).key(1, 0, 4, "UB").key(2, 0, 2, "U")
r.case("P1 runs and jumps", 110, [100, 40, 50, 52, 0]).seq(1, 0, FF, "F").key(1, 7, 14, "F").key(1, 15, 18, "UF")
r.case("the two meet again", 60, [20, 0], [20, 0]).meet(45)
r.case("P1 jumps over P2: both turn", 80, [40, 50, 52, 0], []).key(1, 0, 6, "UF")
r.swap()
r.case("from the other side they meet", 50, [20, 0], [20, 0]).meet(35)
r.case("P2 jumps over P1 while P1 crouches", 90, [10, 11, 12, 0], [40, 50, 52, 0]).key(2, 4, 10, "UF").key(1, 0, 60, "D")
r.swap()
r.case("back at their sides they meet", 50, [20, 0], [20, 0]).meet(35)
r.case("P2 hops back, P1 runs after it", 80, [100, 0], [105, 106, 0]).seq(2, 0, ["B", ""], "B").key(2, 5, 5, "B").seq(1, 8, FF, "F").key(1, 15, 30, "F")
r.case("P2 runs, P1 walks back", 60, [20, 0], [100, 0]).seq(2, 0, FF, "F").key(2, 7, 25, "F").key(1, 0, 25, "B")
r.case("P2 jumps up twice, P1 forward under it", 110, [20, 0], [40, 50, 45, 50, 52, 0]).key(2, 0, 2, "U").key(2, 22, 25, "U").key(1, 5, 20, "F")

# ---- b: the standing and the crouching normals
r = Run("b", "the standing and the crouching normals: missed, hit, guarded")
for k, s in list(NORMALS.items()) + list(LOW.items()):
    low = s >= 400
    c = r.case(f"{s} missed", 100, [s, 11 if low else 0], [], never2=HIT + [150, 152]).key(1, 0, 32, "B").key(2, 0, 20, "B").key(1, 36, 36 if not low else 85, "D" if low else k)
    if low:
        c.key(1, 42, 42, k)
    c = r.case(f"{s} hits", 150 if s == 440 else 105, [s], [5070, 5071, 5110, 5120] if s == 440 else HIT + [0]).meet(40)
    if low:
        c.key(1, 42, 60, "D")
    c.key(1, 46, 46, k)
    guard = [152, 153] if low else [150, 151]
    c = r.case(f"{s} guarded, {'crouching' if low else 'standing'}", 100, [s], guard, never2=HIT).meet(32)
    if low:
        c.key(1, 34, 56, "D")
    c.key(1, 40, 40, k).key(2, 38, 80, "DB" if low else "B")
r.case("200 on a crouching one", 105, [200], [10, 11]).meet(32).key(2, 34, 90, "D").key(1, 44, 44, "x")
r.case("240 on a crouching one", 105, [240], [10, 11, 5010, 5011, 11]).meet(32).key(2, 34, 90, "D").key(1, 44, 44, "b")
r.case("240 guarded crouching", 105, [240], [152, 153], never2=HIT).meet(32).key(2, 38, 85, "DB").key(1, 40, 40, "b")
r.case("410 guarded standing", 100, [410], [150, 151], never2=HIT).meet(32).key(1, 34, 56, "D").key(1, 40, 40, "y").key(2, 38, 80, "B")
r.case("200 into 210", 120, [200, 210], HIT + [0]).meet(32).key(1, 38, 38, "x").key(1, 55, 55, "y")
r.case("400 into 440", 170, [400, 440], [5070, 5071, 5110, 5120]).meet(32).key(1, 34, 80, "D").key(1, 40, 40, "x").key(1, 60, 60, "b")

# ---- c: the normals in the air
r = Run("c", "the normals in the air: missed, on one that stands, that jumps, and that guards on the ground and in the air")
for k, s in AIR.items():
    r.case(f"{s} missed", 90, [40, 50, s, 52, 0], [], never2=HIT).key(1, 0, 25, "B").key(1, 28, 30, "U").key(1, 40, 40, k)
    r.case(f"{s} on one that stands", 160, [40, 50, s, 52, 0], HIT + [0]).meet(36).key(1, 38, 66, "B").key(1, 68, 71, "UF").key(1, 96, 96, k)
    r.case(f"{s} on one that jumps", 190, [40, 50, s], [40, 50, 5020, 5030]).meet(40).key(1, 42, 44, "U").key(2, 42, 44, "U").key(1, 54, 54, k)
    r.case(f"{s} guarded standing", 160, [40, 50, s, 52, 0], [150, 151], never2=HIT).meet(40).key(1, 42, 70, "B").key(1, 72, 75, "UF").key(1, 100, 100, k).key(2, 90, 125, "B")
    r.case(f"{s} guarded in the air", 130, [40, 50, s, 52, 0], [40, 50, 132, 154, 155], never2=[5020]).meet(40).key(1, 42, 44, "U").key(2, 42, 44, "U").key(1, 54, 54, k).key(2, 50, 90, "B")
r.case("600 into 610", 200, [600, 610], [5020]).meet(40).key(1, 42, 44, "U").key(2, 42, 44, "U").key(1, 54, 54, "x").key(1, 66, 66, "y")

# ---- d: orders of two attacks, cancels, juggling, the two corners
r = Run("d", "two attacks on one tick, a normal cancelled, juggling to the last point, hits in both corners")
r.case("the same normal on one tick: both hit", 110, [200] + HIT, [200] + HIT).meet(40).key(1, 46, 46, "x").key(2, 46, 46, "x")
r.case("210 and 200, contact on one tick, priority 4 over 3: 210 wins", 110, [210], [200] + HIT, never1=HIT).meet(40).key(1, 46, 46, "y").key(2, 51, 51, "x")
r.case("the other way round", 110, [200] + HIT, [210], never2=HIT).meet(40).key(1, 51, 51, "x").key(2, 46, 46, "y")
r.case("210 and 230, contact on one tick, both priority 4", 110, [210] + HIT, [230] + HIT).meet(40).key(1, 46, 46, "y").key(2, 50, 50, "a")
r.case("200 cancelled into 1000", 200, [200, 1000], [5000]).meet(40).key(1, 46, 46, "x").seq(1, 50, QCF, "x")
r.case("230 cancelled into 1200", 170, [230, 1200], [5000]).meet(40).key(1, 46, 46, "a").seq(1, 50, QCB, "x")
r.case("1100, then 600 and 610 at the falling one: the points run out", 230, [1100], [5000]).meet(40).seq(1, 44, DP, "x").key(1, 90, 90, "x").key(1, 98, 98, "x").key(1, 106, 106, "x").key(1, 114, 114, "x")
r.case("1000, then 230 and 230 again at the falling one", 230, [1000], [5050]).meet(40).seq(1, 44, QCF, "x").key(1, 88, 88, "a").key(1, 99, 99, "a").key(1, 110, 110, "a").key(1, 121, 121, "a")
r.case("P2 to the right corner", 190, [20], [20]).key(2, 0, 180, "B").key(1, 0, 180, "F")
for k, s in (("x", 200), ("y", 210), ("b", 240)):
    r.case(f"{s} in the right corner", 100, [s], HIT + [0]).key(1, 0, 38, "F").key(1, 44, 44, k)
r.case("240 guarded in the right corner", 100, [240], [150, 151]).key(1, 0, 38, "F").key(1, 44, 44, "b").key(2, 40, 85, "B")
r.case("1000 in the right corner", 220, [1000], [5050]).key(1, 0, 38, "F").seq(1, 44, QCF, "x")
r.case("P2 hits out of the corner: P1 slides", 100, HIT, [240]).key(1, 0, 38, "F").key(2, 44, 44, "b")
r.case("P1 to the left corner, P2 after it", 330, [20], [20]).key(1, 0, 320, "B").key(2, 0, 320, "F")
for k, s in (("x", 200), ("y", 210), ("b", 240)):
    r.case(f"P2's {s} in the left corner", 100, HIT + [0], [s]).key(2, 0, 38, "F").key(2, 44, 44, k)
r.case("P2's 240 guarded in the left corner", 100, [150, 151], [240]).key(2, 0, 38, "F").key(2, 44, 44, "b").key(1, 40, 85, "B")
r.case("P2's 1000 in the left corner", 220, [5050], [1000]).key(2, 0, 38, "F").seq(2, 44, QCF, "x")

# ---- e: the specials
SPECIALS = [("1000", QCF, "x", 1000), ("1010", QCF, "y", 1010), ("1050", FF, "a", 1050), ("1060", FF, "b", 1060), ("1070", FF, "ab", 1070),
            ("1100", DP, "x", 1100), ("1110", DP, "y", 1110), ("1120", DP, "xy", 1120), ("1200", QCB, "x", 1200), ("1210", QCB, "y", 1210), ("1220", QCB, "xy", 1220),
            ("1400", QCF, "a", 1400), ("1410", QCF, "b", 1410), ("1420", QCF, "ab", 1420), ("1020", QCF, "xy", 1020)]
for run, what, some in (("e", "hit", SPECIALS[:7]), ("n", "hit", SPECIALS[7:]), ("f", "guard", SPECIALS)):
    r = Run(run, {"e": "the first seven specials that hit", "n": "the other eight", "f": "the specials that are guarded, and missed"}[run], "power")
    for title, steps, button, s in some:
        after = [1071] if s == 1070 else [s + 1] if s in (1050, 1060) else []
        if what == "hit":
            r.case(f"{title} hits", 250, [s] + after, [1025, 1026] if s == 1020 else [5000]).meet(50).seq(1, 60, steps, button)
        else:
            r.case(f"{title} guarded", 170, [s] + after, [150, 151]).meet(50).seq(1, 60, steps, button).key(2, 62, 125, "B")
    if what == "guard":
        for b, s, n in (("a", 1050, 1055), ("ab", 1070, 1075)):
            r.case(f"{s}, then {n}", 250, [s, n, 1056], []).meet(50).seq(1, 60, FF, b).key(1, 88, 88, "a").key(1, 91, 91, "a").key(1, 94, 94, "a")

r = RUNS["n"]
r.swap()  # 1020 leaves them at each other's side
r.case("P2 to the left corner", 190, [20], [20]).key(2, 0, 180, "B").key(1, 0, 180, "F")
r.case("1020 hits in the corner: P2 off the wall", 260, [1020], [1025, 1026, 1027, 1028]).key(1, 0, 38, "F").seq(1, 48, QCF, "xy")

# ---- g: the supers
r = Run("g", "the supers: hit, guarded, begun while the other attacks, is in the air, is in a hit pause", "power")
TRIPLE, SMASH = QCF + QCF, QCB + QCB
def super_(c, p, t, steps, button="x"):
    return c.seq(p, t, steps, button)
super_(r.case("3000 hits", 330, [3000], [5000, 5050]).meet(50), 1, 60, TRIPLE)
super_(r.case("3050 hits", 330, [3050, 3051], [5000]).meet(50), 1, 60, SMASH)
super_(r.case("P2's 3000 guarded", 260, [150, 151], [3000]).meet(50).key(1, 66, 200, "B"), 2, 60, TRIPLE)
super_(r.case("3000 while P2 is in 240", 330, [3000], [240]).meet(50).key(2, 68, 68, "b"), 1, 60, TRIPLE)
super_(r.case("P2's 3050 while P1 is in the air", 330, [40, 50], [3050]).meet(50).key(1, 62, 64, "U"), 2, 60, SMASH)
super_(r.case("P2's 3000 out of its 400 that hit, while P1 still shakes", 330, [5000], [400, 3000]).meet(50).key(2, 52, 63, "D").key(2, 58, 58, "x"), 2, 64, ["DF", "F", "D", "DF", "F"])

# ---- h: a KO by a super, the next round, the end of the match
r = Run("h", "a super that KOs, the next round, P2's KO of P1 in it, the last round's win", "life")
super_(r.case("3000 KOs P2", 700, [3000, 181], [5150]).meet(50), 1, 60, TRIPLE)
r.case("the second round: they meet", 260, [0], [0]).key(1, 200, 250, "F").key(2, 200, 250, "F")
r.case("hits in the second round", 300, HIT + [0], [240, 0]).meet(20).key(2, 30, 30, "b").key(2, 130, 160, "F").key(2, 170, 170, "b")

r = Run("m", "a match of one round: P2 KOs P1 with a normal", "end")
r.case("240 KOs P1, and the match ends", 900, [5150], [240, 181]).meet(50).key(2, 60, 60, "b")

# ---- k, l: the time runs out
r = Run("k", "the time over with P2 at half its life", "time")
r.case("nobody moves for 120 ticks", 500, [181], [170])
r = Run("l", "the time over with both the same", "draw")
r.case("nobody moves for 120 ticks", 500, [170], [170])

# ---- i: falls and recoveries
r = Run("i", "falls: got up from, recovered from near the ground and in the air, the taunt")
r.case("1000 fells P2: it lies and gets up", 260, [1000], [5000, 5050, 5100, 5110, 5120, 0]).meet(50).seq(1, 60, QCF, "x")
r.case("the same, P2 presses for its recovery", 260, [1000], [5050, 5200]).meet(50).seq(1, 60, QCF, "x").key(2, 92, 92, "xy").key(2, 96, 96, "xy").key(2, 100, 100, "xy").key(2, 104, 104, "xy").key(2, 108, 108, "xy")
c = r.case("1110, recovered in the air", 260, [1110], [5050, 5210]).meet(50).seq(1, 60, DP, "y")
for t in range(90, 140, 3):
    c.key(2, t, t, "xy")
r.case("P2 fells P1, which taunts afterwards", 330, [5050, 5110, 5120, 0, 195, 0], [1000]).meet(50).seq(2, 60, QCF, "x").key(1, 260, 260, "s")
r.case("P1 taunts and is hit out of it", 130, [195, 5000], [240]).meet(50).key(1, 58, 58, "s").key(2, 64, 64, "b")
r.case("the throw thrown, recovered from", 330, [810], [820, 821]).meet(50).key(1, 51, 62, "F").key(1, 56, 56, "y").key(2, 110, 110, "xy").key(2, 114, 114, "xy").key(2, 118, 118, "xy").key(2, 122, 122, "xy")

# ---- j: what the engine draws itself
r = Run("j", "the engine's own draws: buttons pressed lying down, two throws on one tick")
r.case("P2 lies and presses", 260, [1000], [5110, 5120]).meet(50).seq(1, 60, QCF, "x")
for t in range(110, 190, 6):
    r.events.append((r.cases[-1][0] + t, r.cases[-1][0] + t, 2, "xa"))
r.case("two throws on one tick", 330).meet(50).key(1, 51, 60, "F").key(2, 51, 60, "F").key(1, 56, 56, "y").key(2, 56, 56, "y")
r.case("440 trips P1, which presses", 200, [5070, 5110, 5120], [440]).meet(50).key(2, 52, 80, "D").key(2, 58, 58, "b")
for t in range(75, 170, 5):
    r.events.append((r.cases[-1][0] + t, r.cases[-1][0] + t, 1, "y"))


# ---- t: the throw
r = Run("t", "the throw: forward, backward, by the other, recovered from high and low")
r.case("P1 throws forward", 330, [810], [820, 821, 5100, 5110, 5120, 0]).meet(50).key(1, 51, 62, "F").key(1, 56, 56, "y")
r.case("P1 throws backward: they change sides", 330, [810], [820, 821, 5100, 5110, 5120, 0]).meet(50).key(1, 52, 60, "B").key(1, 53, 53, "y")
r.swap()
r.case("P2 throws P1", 330, [820, 821, 5100, 5110, 5120, 0], [810]).meet(50).key(2, 51, 62, "F").key(2, 56, 56, "y")
c = r.case("P2 recovers as soon as it can", 330, [810], [820, 821]).meet(50).key(1, 51, 62, "F").key(1, 56, 56, "y")
for t in range(95, 150):
    c.key(2, t, t, "xy" if t % 2 else "")

# ---- u: the counters
r = Run("u", "the counters: standing, crouching, in the air, missed, one out of another, one left into the guard, by either player")
BLOCK = lambda c, p, t: c.key(p, t, t + 2, "F").key(p, t + 1, t + 1, "x")
for off, k, s in ((0, "x", 1300), (3, "x", 5000), (1, "y", 1300), (5, "y", 1300), (2, "a", 1300), (6, "b", 1310)):  # 5000: too late
    BLOCK(r.case(f"{NORMALS[k]}, countered {off} ticks later", 110, [s], [NORMALS[k]]).meet(20).key(2, 30, 30, k), 1, 30 + off)
BLOCK(r.case("a counter left into the guard", 120, [1300, 1310, 130], [210]).meet(20).key(2, 30, 30, "y").key(1, 35, 70, "B"), 1, 31)
c = r.case("a second counter out of the first", 170, [1300, 1310, 1300], [210]).meet(20).key(2, 30, 30, "y").key(2, 78, 78, "x")
BLOCK(BLOCK(BLOCK(c, 1, 31), 1, 63), 1, 80)
for off, k, s in ((0, "x", 1100), (3, "x", 5010), (2, "y", 1320), (3, "a", 1330)):  # 1100: the keys give that command too
    BLOCK(r.case(f"{LOW[k]}, countered low {off} ticks later", 120, [s], [LOW[k]]).meet(16).key(1, 18, 60, "D").key(2, 18, 60, "D").key(2, 30, 30, k), 1, 30 + off)
for off, k, s in ((1, "x", 1340), (2, "x", 1350), (4, "x", 5020), (2, "y", 1340), (4, "y", 1340), (2, "a", 1350), (4, "b", 1340), (6, "b", 5020)):
    BLOCK(r.case(f"{AIR[k]}, countered in the air {off} ticks later", 130, [s], [AIR[k]]).meet(24).key(1, 30, 32, "U").key(2, 30, 32, "U").key(2, 42, 42, k), 1, 42 + off)
for off, k in ((1, "x"), (2, "y")):
    BLOCK(r.case(f"P1's {NORMALS[k]}, countered by P2", 110, [NORMALS[k]], [1300]).meet(24).key(1, 30, 30, k), 2, 30 + off)
BLOCK(r.case("P1's 400, countered low by P2", 120, [400], [1320]).meet(24).key(1, 26, 70, "D").key(2, 26, 70, "D").key(1, 40, 40, "x"), 2, 41)
BLOCK(r.case("P1's 610, countered in the air by P2", 130, [610], [1340]).meet(24).key(1, 30, 32, "U").key(2, 30, 32, "U").key(1, 42, 42, "y"), 2, 44)
c = r.case("a counter in the air, and another on landing", 150, [1340, 1351, 1300], []).meet(24).key(1, 30, 32, "U")
for t in range(44, 84, 4):
    BLOCK(c, 1, t)

# ---- v: what the runs above left
r = Run("v", "what the runs above left", "power")
r.case("1060, then 1055", 250, [1060, 1061, 1055, 1056], []).meet(50).seq(1, 60, FF, "b").key(1, 88, 88, "a").key(1, 91, 91, "a").key(1, 94, 94, "a")
r.case("P2 is hit in its hop back", 170, [240], [105, 5020]).meet(50).seq(2, 56, ["B", ""], "B").key(1, 54, 54, "b")
r.case("P2 is hit out of 1000", 170, [240, 0], [1000, 5000]).meet(50).seq(2, 56, QCF, "x").key(1, 56, 56, "b")


def show(seq):
    return " ".join(map(str, seq)) or "-"


def main():
    if sys.argv[1] == "--table":
        for n in ORDER:
            r = RUNS[n]
            print(f"\n**p73{n}**, {r.title}.\n\n| Frame | Case | P1 | P2 |\n|---|---|---|---|")
            for a, b, title, one, two, n1, n2 in r.cases:
                no = lambda n: f"; not {show(n)}" if n else ""
                print(f"| {a} | {title} | {show(one)}{no(n1)} | {show(two)}{no(n2)} |")
        return
    with open(f"{sys.argv[1]}/p73.runs", "w", newline="\n") as f:
        for n in sorted(ORDER):
            f.write(f"p73{n}|{OPTIONS[RUNS[n].flags][0]}|{OPTIONS[RUNS[n].flags][1]}|{'the match is over' if n == 'm' else ''}\n")
    for n in ORDER:
        r = RUNS[n]
        with open(f"{sys.argv[1]}/p73{n}.input", "w", newline="\n") as f:
            f.write(f"# Probe 73 (p73-kfm.md), run {n}: {r.title}. Written by p73-gen.py.\nseed 12345\npmtime 0\nframes {r.at + 40}\n")
            for a, b, p, k in sorted(r.events):
                if k:
                    f.write(f"{a}-{b} p{p} {k}\n")
        with open(f"{sys.argv[1]}/p73{n}.cases", "w", newline="\n") as f:
            for a, b, title, one, two, n1, n2 in r.cases:
                f.write(f"{a} {b} | {' '.join(map(str, one))} | {' '.join(map(str, two))} | {' '.join(map(str, n1))} | {' '.join(map(str, n2))} | {title}\n")


if __name__ == "__main__":
    main()
