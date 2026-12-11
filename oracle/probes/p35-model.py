"""Probe 35's model (p35-anims.md): IKEMEN GO v1.0.0's animation clock as read, run over vganim's schedule.

Read in IKEMEN GO's source at v1.0.0: anim.go (the reader's total, loop and pre-loop times 410-435, Reset 465,
AnimTime 485, AnimElemTime 489-503, AnimElemNo 504-548, SetAnimElem 587-619, animSeek 620-648, UpdateSprite 649-672 for
its clock, Action 784-830, AnimationTable.get 1227-1235) and char.go (changeAnimEx 4648-4688, changeAnim 4690-4716,
setAnimElem 4727-4753, animElemNo 5238, animElemTime 5245, selfAnimExist 5269, animTime 5276, changeStateEx 6727-6756,
actionRun 11922-12192, tick 12477-12495). Written before the run (commit 48627d5); corrected after it in two places,
each marked "after the run": the trace's element field, and persistence in a negative state. Extended after it, before
their own run, with the rows vganim gained (action 14, two changes onto elements of 0 ticks, SelfAnimExist(1 / 0)).

    python p35-model.py            the table of every tick, both players
    python p35-model.py --check T  compare with a trace's E anim and elem fields and its V lines (exit 1 on a
                                   difference)
"""
import sys

# vganim.air: each action's element times and its loop start (the element index Loopstart precedes)
ACTIONS = {0: ([10, 10], 0), 10: ([3, 2, 4, 1], 2), 11: ([2, 0, 3, -1], 0), 12: ([2, -1, 3], 0), 13: ([3, 2, 0], 0),
           14: ([2, 0, 3], 1)}  # 14, and the rows reaching it, joined after the first run: see p35-anims.md


class Anim:
    """A copy of the table's animation (AnimationTable.get): the clock at 0, as read."""

    def __init__(self, no):
        self.frames, self.loopstart = list(ACTIONS[no][0]), ACTIONS[no][1]
        self.totaltime = self.looptime = self.prelooptime = 0
        f = self.frames
        if f[-1] == -1:
            self.totaltime = -1
        else:
            tmp = 0
            for i, t in enumerate(f):
                if t == -1:
                    self.totaltime, self.looptime, self.prelooptime = 0, -tmp, 0
                self.totaltime += t
                if i < self.loopstart:
                    self.prelooptime += t
                    tmp += t
                else:
                    self.looptime += t
            if self.totaltime == -1:
                self.prelooptime = 0
        self.curelem = self.curelemtime = self.curtime = 0

    def anim_time(self):
        return self.curtime - self.totaltime

    def elem_time(self, elem):  # Animation.AnimElemTime
        if elem > len(self.frames):
            t = self.anim_time()
            return min(t, 0)
        e, t = max(0, elem) - 1, self.curtime
        for i in range(e):
            t -= max(0, self.frames[i])
        return t

    def elem_no(self, time):  # Animation.AnimElemNo
        f, n = self.frames, len(self.frames)
        i, oldt = self.curelem, 0
        if time <= 0:
            time += self.curelemtime
            loop = False
            while True:
                if time >= 0:
                    return i + 1
                i -= 1
                if i < 0 or (self.curelem >= self.loopstart and i < self.loopstart):
                    if time == oldt:
                        break
                    oldt = time
                    loop = True
                    i = n - 1
                time += max(0, f[i])
                if loop and i == n - 1 and f[i] == -1:
                    return i + 1
        else:
            time += self.curelemtime
            while True:
                time -= max(0, f[i])
                if time < 0 or (i == n - 1 and f[i] == -1):
                    return i + 1
                i += 1
                if i >= n:
                    if time == oldt:
                        break
                    oldt = time
                    i = self.loopstart
        return n

    def seek(self, elem):  # Animation.animSeek
        f, n = self.frames, len(self.frames)
        elem = max(elem, 0)
        foo = True
        while True:
            self.curelem = elem
            while self.curelem < n and f[self.curelem] <= 0:
                if self.curelem == n - 1 and f[self.curelem] == -1:
                    break
                self.curelem += 1
            if self.curelem < n:
                break
            foo = not foo
            if foo:
                self.curelem = n - 1
                break
        self.curelem = min(max(self.curelem, 0), n - 1)

    def update_sprite_clock(self):  # the clock in Animation.UpdateSprite
        if self.totaltime > 0:
            if self.curtime >= self.totaltime:
                self.curelemtime, self.curelem = 0, self.loopstart
            self.seek(self.curelem)
            if self.prelooptime < 0:
                raise SystemExit("a negative pre-loop time: not in this fixture")

    def set_elem(self, elem, elemtime):  # Animation.SetAnimElem
        self.curelem = max(0, elem - 1)
        if self.curelem >= len(self.frames):
            self.curelem = 0
        if elemtime != 0:
            ft = self.frames[self.curelem]
            if elemtime < 0 or (ft != -1 and elemtime >= ft):
                elemtime = 0
        self.curelemtime = elemtime
        self.update_sprite_clock()
        self.curtime = 0
        self.curtime = -self.elem_time(self.curelem + 1) + self.curelemtime

    def action(self):  # Animation.Action
        f, n = self.frames, len(self.frames)
        self.update_sprite_clock()

        def nxt():
            if self.totaltime != -1 or self.curelem < n - 1:
                self.curelemtime = 0
                while True:
                    self.curelem += 1
                    if (self.totaltime == -1 and self.curelem == n - 1) or self.curelem >= n or f[self.curelem] > 0:
                        break

        if f[self.curelem] <= 0:
            nxt()
        if self.curelem < n:
            self.curelemtime += 1
            if self.curelemtime >= f[self.curelem]:
                nxt()
                if self.curelem >= n:
                    self.curelem = self.loopstart
        else:
            self.curelem = self.loopstart
        if self.totaltime != -1 and self.curtime >= self.totaltime:
            self.curtime = self.totaltime - self.looptime
        self.curtime += 1


class Player:
    def __init__(self, side):
        self.side = side
        self.state, self.time = 0, 0
        self.anim_no, self.anim = 0, None  # before tick 140: the common states' action 0, its clock not modelled
        self.v = {i: 0 for i in VARS}

    def change_anim(self, no):  # Char.changeAnim: a missing action changes nothing
        if no in ACTIONS:
            self.anim_no, self.anim = no, Anim(no)

    def set_anim_elem(self, elem, elemtime):  # Char.setAnimElem, then Animation.SetAnimElem
        if elem < 1 or elem > len(self.anim.frames):
            elem, elemtime = 1, 0
        elif elemtime != 0:
            ft = self.anim.frames[elem - 1]
            if elemtime < 0 or (ft != -1 and elemtime >= ft):
                elemtime = 0
        self.anim.set_elem(elem, elemtime)

    # the triggers: None is undefined, which VarSet stores as 0
    def elem_no(self, t):
        return self.anim.elem_no(t) if t >= -self.anim.curtime else None

    def elem_time(self, e):
        return self.anim.elem_time(e) if 1 <= e <= len(self.anim.frames) else None

    def old_elem(self, e, cmp):  # jsf8 (animelemtime e) (cmp _ 0)
        t = self.elem_time(e)
        return None if t is None else int(cmp(t))

    def store(self, i, x):
        self.v[i] = 0 if x is None else int(x)

    def record_after(self):  # rows 37 to 39 of states 1000 and 1001
        self.store(37, self.elem_no(0))
        self.store(38, self.anim.anim_time())
        self.store(39, self.elem_time(1))

    def tick(self, n):
        a = self.anim
        if self.state >= 1000:  # state -3
            self.store(20, a.anim_time())
            self.store(21, self.elem_no(0))
            self.store(22, self.elem_time(1))
            self.store(23, self.elem_time(2))
            self.store(24, self.elem_time(4))
            self.store(25, self.old_elem(2, lambda t: t == 0))
            self.store(26, self.old_elem(2, lambda t: t >= 0))
            self.store(27, self.old_elem(9, lambda t: t == 0))
            self.store(28, None)  # !(undefined) is undefined
            self.store(29, self.elem_no(-2))
            self.store(30, self.elem_no(3))
            self.store(31, self.elem_no(-100))
            self.store(32, self.anim_no)
            self.store(33, 13 in ACTIONS)
            self.store(34, 999 in ACTIONS)
            self.store(35, None)  # SelfAnimExist(1 / 0): an undefined number gives undefined
        # state -2. After the run: IKEMEN GO's compiler reads persistent only in a state numbered 0 or more
        # (compiler.go 6893), so both rows keep persistent 1 and run on every tick their trigger holds
        if self.state >= 1000:
            self.v[40] += 1
            self.v[41] += 1
        if self.state == 0 and n >= 140:  # state -1 at round state 2: into state 1000, whose Statedef sets the anim
            self.state, self.time = 1000, 0
            self.change_anim(10 if self.side == 1 else 11)
        if self.state == 1000:
            t = self.time
            if t == 14:
                self.change_anim(12 if self.side == 1 else 13)
            if t == 24:
                self.change_anim(10)
                self.set_anim_elem(3, 0)
            if t == 30:  # after the run: elemtime = 1 left the fixture, outside the scope (scope-table.md)
                self.change_anim(10)
                self.set_anim_elem(2, 0)
            if t == 34:
                self.change_anim(11)
                self.set_anim_elem(7, 0)
            if t == 38:
                self.change_anim(999)
            if t == 41:
                self.change_anim(11)
                self.set_anim_elem(2, 0)
            self.record_after()
            if t == 46:  # ChangeState value = 1001, anim = 13: the anim first, then state 1001 runs in this tick
                self.change_anim(13)
                self.state, self.time = 1001, 0
        if self.state == 1001:
            if self.time == 10 or self.time == 20:
                self.change_anim(10)
            if self.time == 26:
                self.change_anim(14)
            if self.time == 36:
                self.change_anim(14)
                self.set_anim_elem(2, 0)
            if self.time == 44:
                self.change_anim(13)
                self.set_anim_elem(3, 0)
            self.record_after()
        self.time += 1
        self.anim.action()  # Char.tick: the step, after the states (globalTick)
        # After the run: the tracer's animElemNo(0) is IKEMEN GO's Lua function, which asks for the character's
        # animElemNo(-1), "because animations step before scripts run" (script.go 8015-8018); undefined is 0
        return self.anim_no, self.elem_no(-1) or 0


VARS = list(range(20, 36)) + [37, 38, 39, 40, 41]


def run(first=140, last=239):
    players = [Player(1), Player(2)]
    rows = {}
    for n in range(first, last + 1):
        for slot, p in enumerate(players):
            anim, elem = p.tick(n)
            rows[(n, slot)] = (anim, elem, dict(p.v))
    return rows


def check(trace):
    rows, got = run(), {}
    for line in open(trace):
        f = line.split()
        if not f or f[0] not in ("E", "V"):
            continue
        n, slot = int(f[1]), int(f[2])
        if (n, slot) not in rows:
            continue
        g = got.setdefault((n, slot), {})
        if f[0] == "E":
            g["anim"], g["elem"] = int(f[14]), int(f[15])
        else:
            for kv in f[3:]:
                k, v = kv.split("=")
                g[int(k)] = int(v)
    compared = differ = 0
    for key, (anim, elem, v) in sorted(rows.items()):
        g = got.get(key)
        if g is None:
            print("tick %d slot %d: not in the trace" % key)
            differ += 1
            continue
        want = {"anim": anim, "elem": elem, **{i: v[i] for i in VARS}}
        for k, w in want.items():
            compared += 1
            if g.get(k) != w:
                differ += 1
                if differ <= 40:
                    print("tick %d slot %d %s: model %s, trace %s" % (key[0], key[1], k, w, g.get(k)))
    print("%d values compared, %d differ" % (compared, differ))
    return differ == 0


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--check":
        sys.exit(0 if check(sys.argv[2]) else 1)
    head = ["tick", "slot", "anim", "elem"] + ["v%d" % i for i in VARS]
    print(" ".join(head))
    for (n, slot), (anim, elem, v) in sorted(run().items()):
        print(" ".join(str(x) for x in [n, slot, anim, elem] + [v[i] for i in VARS]))
