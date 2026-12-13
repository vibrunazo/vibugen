"""Probe 39's model (p39-phys.md): IKEMEN GO v1.0.0's movement mechanics as read, run over vgphys and p39.input.

Read in IKEMEN GO's source at v1.0.0, char.go: CharList.commandUpdate 13236-13319 (the automatic turn, then
updateFBFlip, then the input update), autoTurn 6490-6504, shouldFaceP2 6534-6559, p2 5136-5146, CharList.enemyNear
14247-14340, rdDistX 9089-9101, distX 8977-8995, actionPrepare 11717-11835 (the hard-coded keys), actionRun
11922-12192 (the guard flag 11959-11967, the landing 12037-12041), posUpdate 9793-9867, gravity 9699-9701,
getStandFriction 9703-9708, getCrouchFriction 9710-9715, changeStateEx 6727-6756; input.go's InputBuffer (counts);
anim.go as probe 35 read it. Floats are float32, rounded after each operation, as Go rounds them. Written before the
run (commit 1edf705); corrected after it in two places, each marked "after the run": Pos x and P2BodyDist y, and
after probe 40's run in one: the state number an enemy's waiting change shows; and after probe 39's second run (move
type H) in one: the run order.

Probe 40 (p40-phys.md) runs the same model over p40.input: vgphys's mode 2 (var(46), set by a press of a), which
turns state 10's slide off and keeps P1 out of state 2000; state 30, after which state 52 has control; ChangeState's own
automatic turn (changeStateEx 6732-6738), read for it before its run.

    python p39-model.py [--input I] [--last N]            the table of every tick, both players
    python p39-model.py [--input I] [--last N] --check T  compare with a trace's E, V and W lines (exit 1 on a
                                                          difference)
"""
import struct
import sys


def f32(x):
    return struct.unpack('f', struct.pack('f', x))[0]


# vgphys's constants, as its .cns writes them, each as Go reads a float32
WALK_FWD, WALK_BACK = f32(2.4), f32(-2.2)
JUMP_Y, AIRJUMP_Y = f32(-8.4), f32(-8.1)
YACCEL, STAND_FRICTION, CROUCH_FRICTION = f32(0.44), f32(0.85), f32(0.82)
AIRJUMP_HEIGHT, AIRJUMP_NUM = 35, 1
SLIDE = f32(3)  # state 10's VelSet x at its time 0, the fixture's own slide
SNAP = f32(1)  # posUpdate's 1 / originLs: localscl 1, and a game width of 320 (the stage's 4:3 aspect)

# vgphys.air: each action's element times
ACTIONS = {0: [-1], 5: [1], 6: [1], 10: [2], 11: [-1], 12: [2], 20: [-1], 40: [3], 41: [-1], 47: [2]}

# vgphys's states: type, physics, anim, ctrl (None: no change) as their Statedefs write them
STATES = {0: ('S', 'S', 0, 1), 10: ('C', 'C', 10, 0), 11: ('C', 'C', 11, 1), 12: ('S', 'S', 12, 0),
          20: ('S', 'S', 20, 1), 30: ('S', 'S', 0, 1), 40: ('S', 'S', 40, 0), 45: ('A', 'A', 41, 0), 50: ('A', 'A', 41, 1),
          52: ('S', 'S', 47, 0), 1000: ('S', 'N', 0, None), 2000: ('S', 'N', 0, None), 2001: ('S', 'S', 0, None),
          2002: ('S', 'S', 0, None)}
POWER_MAX = 3000
# the size boxes ([Size]: ground.back 15, ground.front 16, air.back 12, air.front 12, height 60): back, top, front,
# bottom, by state type; actionRun sets the widths and heights from them after the states
SIZEBOX = {'S': (-15, -60, 16, 0), 'C': (-15, -60, 16, 0), 'A': (-12, -60, 12, 0)}


class Anim:
    """probe 35's clock, for actions of one element (all vgphys's are)"""

    def __init__(self, no):
        self.no, self.frames = no, ACTIONS[no]
        self.total = -1 if self.frames[-1] == -1 else sum(self.frames)
        self.loop = self.total
        self.curelem = self.cet = self.ct = 0

    def anim_time(self):
        return self.ct - self.total

    def step(self):
        t = self.frames[0]
        if self.total > 0 and self.ct >= self.total:
            self.cet, self.curelem = 0, 0
        self.cet += 1
        if self.total != -1 and self.cet >= t:
            self.cet, self.curelem = 0, 0
        if self.total != -1 and self.ct >= self.total:
            self.ct = self.total - self.loop
        self.ct += 1

    def elem_back(self):  # the trace's element: animElemNo(-1), 0 when undefined (-1 < -curtime)
        return 1 if self.ct >= 1 else 0


class Buffer:
    def __init__(self):
        self.u = self.d = self.b = self.f = 0

    @staticmethod
    def adv(held, buf):
        if held != (buf > 0):
            return 1 if held else -1
        return buf + 1 if held else buf - 1

    def update(self, u, d, b, f):
        self.u, self.d = self.adv(u, self.u), self.adv(d, self.d)
        self.b, self.f = self.adv(b, self.b), self.adv(f, self.f)


class Player:
    def __init__(self, slot, x, facing):
        self.slot, self.id = slot, 56 + slot
        self.x, self.y, self.vx, self.vy = f32(x), f32(0), f32(0), f32(0)
        self.facing = facing
        self.state, self.time, self.prev = 0, 0, 0
        self.stype, self.physics, self.mtype, self.ctrl = 'S', 'S', 'I', 1
        self.anim = Anim(0)
        self.buf = Buffer()
        self.fbflip = facing < 0
        self.pending = None
        self.airjumps = 0
        self.setup_done = False
        self.power, self.count, self.posfreeze = 0, 0, False
        self.size = SIZEBOX['S']  # the size box as actionRun last set it
        self.rec = {}  # state -3's records (vgphys's var and fvar)
        self.mode = 0  # var(46): 1 once a is pressed (probe 40)
        self.been30 = False  # var(47): 1 once in state 30
        self.var51 = 0  # var(51), which state 2002's ChangeState reads and then assigns
        self.pressed = set()  # the buttons pressed this tick: command "a", "x", "y" (one button, time 1)
        self.world = None

    def change_anim(self, no):
        self.anim = Anim(no)

    def change_state(self, no, ctrl=None, minus=0):  # changeStateEx: the turn, its ctrl, then stateChange1 (waits)
        # the automatic turn of a MUGEN character with control, standing or crouching, from state code (minus <= 0;
        # actionPrepare's keys run at minus 3), in round state 2 (changeStateEx 6732-6738)
        if minus <= 0 and self.ctrl and self.stype in ('S', 'C') and should_face_p2(self, self.world):
            auto_turn(self)
        if ctrl is not None:
            self.ctrl = ctrl
        self.prev = self.state
        self.pending = no

    def enter(self, world=None):  # stateChange2 and the Statedef
        no = self.pending
        self.pending = None
        self.state, self.time = no, 0
        stype, physics, anim, ctrl = STATES[no]
        self.stype, self.physics, self.mtype = stype, physics, 'I'  # every vgphys Statedef writes movetype I
        if anim is not None:
            self.change_anim(anim)
        if ctrl is not None:
            self.ctrl = ctrl
        if no == 2002 and should_face_p2(self, world):  # facep2 = 1 (step 3's follow-up)
            self.facing = -self.facing
            self.vx = f32(-self.vx)
        if no == 2001:  # poweradd = 100, facep2 = 1
            self.power = min(max(self.power + 100, 0), POWER_MAX)
            if should_face_p2(self, world):
                self.facing = -self.facing
                self.vx = f32(-self.vx)


def holdfwd(p):
    return p.buf.f > 0


def holdback(p):
    return p.buf.b > 0


def run_state(p, world):
    """the current state's controllers, as vgphys writes them; a ChangeState runs the new state at once"""
    for _ in range(10):
        s, t, at = p.state, p.time, p.anim.anim_time()
        if s == 0:
            if p.anim.no == 5 and at == 0:
                p.change_anim(0)
            if 'y' in p.pressed:
                p.change_state(30)
            else:
                return
        elif s == 30:
            if t == 0:
                p.been30 = True  # var(47)
            if 'x' in p.pressed:
                p.change_state(0)
            else:
                return
        elif s == 1000:
            p.setup_done = True
            p.change_state(0)
        elif s == 20:
            if holdfwd(p):
                p.vx = WALK_FWD
            if holdback(p):
                p.vx = WALK_BACK
            if p.anim.no == 5 and at == 0:
                p.change_anim(20)
            return
        elif s == 10:
            if t == 0 and p.mode == 0:
                p.vx = SLIDE
            if at == 0:
                p.change_state(11)
            else:
                return
        elif s == 12:
            if at == 0:
                p.change_state(0)
            else:
                return
        elif s == 40:
            if at == 0:
                p.vx, p.vy = f32(0), JUMP_Y
                p.change_state(50)
            else:
                return
        elif s == 45:
            if t == 0:
                p.vy = AIRJUMP_Y
                p.change_state(50)
            else:
                return
        elif s == 52:
            if t == 0:
                p.vy = f32(0)
                p.y = f32(0)
            if t == 0 and p.been30:
                p.ctrl = 1  # CtrlSet, a row of part 2, once state 30 has set var(47)
            if at == 0:
                p.change_state(0)
            else:
                return
        elif s == 2000:
            if t == 0:
                p.x = f32(p.x + f32(f32(10) * p.facing))  # PosAdd: addX, along the facing
                p.vx = f32(p.vx + 1)  # VelAdd
                p.vy = f32(p.vy + p.vx)  # its y, Vel x after x is added (step 3's follow-up)
            if t == 3:
                p.vx = f32(p.vx * f32(0.5))  # VelMul
            if t == 6:
                p.ctrl = 1  # CtrlSet
            if t == 8:
                p.ctrl = 0
            if t == 9:
                p.stype, p.mtype = 'A', 'H'  # StateTypeSet; movetype H since step 3's second part (p39-phys.md)
            if t == 12:
                p.facing = -p.facing  # Turn: setFacing, which flips vel x too
                p.vx = f32(-p.vx)
            if t == 12:
                p.power = min(max(300, 0), POWER_MAX)  # PowerSet, after the Turn (step 3's follow-up)
            if t == 15:
                p.power = min(max(p.power + 500, 0), POWER_MAX)  # PowerAdd
            if t == 18:
                p.power = min(max(1200, 0), POWER_MAX)  # PowerSet
            if t == 21:
                p.vy = f32(p.vy + YACCEL)  # Gravity
            if t == 24:
                p.vy, p.y = f32(-1), f32(0)  # VelSet y -1 (step 3's follow-up), PosSet
            if 27 <= t <= 29:
                p.posfreeze = True  # PosFreeze
            if t == 30:
                p.vy, p.y = f32(0), f32(0)  # VelSet, PosSet (step 3's follow-up)
            if t == 33:
                p.change_state(2001, ctrl=1)  # SelfState, ctrl 1
            else:
                return
        elif s == 2001:
            if t == 10:
                p.change_state(2002, ctrl=1)
            else:
                return
        elif s == 2002:  # step 3's follow-up
            if t == 0:
                p.vx, p.vy = f32(f32(0 * 2) + f32(0.25)), f32(0)  # VelSet: fvar(31) is 0
            if t == 5:
                p.var51, value = 12, p.var51  # value is read before ctrl assigns var(51)
                p.change_state(value, ctrl=1)
            else:
                return
        else:  # 11, 50: nothing of their own
            return
        p.enter(world)  # the ChangeState from the current state: stateChange2 and the new state, in this turn


def auto_turn(p):  # autoTurn's change: the turning animation standing or crouching, then setFacing
    if p.stype == 'S' and p.anim.no != 5:
        p.change_anim(5)
    if p.stype == 'C' and p.anim.no != 6:
        p.change_anim(6)
    p.facing = -p.facing  # setFacing: the facing flips, and so does vel x
    p.vx = f32(-p.vx)


def should_face_p2(p, world):
    e = world.p2(p)
    if e is None:
        return False
    dist = f32(p.facing * f32(e.x - p.x))  # rdDistX: facing * distX (localscl 1), MUGEN 1.0: no truncation
    return dist < 0


class World:
    def __init__(self, keys):
        self.players = [Player(0, -70, 1), Player(1, 70, -1)]
        for p in self.players:
            p.world = self
        self.keys = keys  # tick -> slot -> set of keys

    def p2(self, c):  # enemyNear(c, 0, true): the nearest enemy, by distX * facing, 30 more when behind
        best = None
        for e in self.players:
            if e is c:
                continue
            d = f32(f32(e.x - c.x) * c.facing)
            if d < 0:
                d = f32(d - 30)
            if best is None or abs(d) < best[0]:
                best = (abs(d), e)
        return best[1] if best else None

    def record(self, p, n):
        """state -3's rows, read before anything in the turn changes them"""
        e = [q for q in self.players if q is not p][0]  # p2 and enemynear: the one enemy
        r = p.rec
        # Pos x: after the run, the position minus the camera's x (bytecode.go 2308); the camera is not modelled, so
        # this is world x, and check() subtracts the trace's camx
        r['f20'], r['f21'], r['f22'] = p.x, p.y, p.vy
        r['f23'] = f32(p.facing * f32(e.x - p.x))  # P2Dist x: rdDistX
        r['f24'] = f32(e.y - p.y)  # P2Dist y
        cb, ob = p.size, e.size
        dist = f32(e.x - p.x)
        cw = f32(cb[2] * p.facing)
        if ((f32(dist * p.facing) >= 0) == (p.facing != e.facing)):
            ow = f32(ob[2] * e.facing)
        else:
            ow = f32(ob[0] * e.facing)
        r['f25'] = f32(p.facing * f32(f32(dist - cw) + ow))  # P2BodyDist x
        # P2BodyDist y: after the run, for a character without ikemenversion it is P2Dist y (p2BodyDistY, char.go
        # 9137-9145: "In Mugen, P2BodyDist Y simply does the same as P2Dist Y"), not bodyDistY
        r['f26'] = r['f24']
        r['f27'], r['f28'], r['f29'] = f32(1), f32(16), f32(60)  # const(size.xscale), (size.ground.front), (height)
        r['30'], r['31'], r['32'] = int(p.stype == 'S'), int(p.stype == 'C'), int(p.stype == 'A')
        r['33'], r['34'], r['35'], r['36'] = int(p.mtype == 'I'), p.ctrl, p.prev, p.power
        r['37'], r['38'], r['39'] = p.facing, p.id, n  # GameTime: matchTime, n during tick n
        # P2StateNo and EnemyNear's StateNo: after probe 40's run, the number a change waiting from actionPrepare's
        # keys has already set (stateChange1 sets ss.no), not the state the enemy has entered
        seen = e.pending if e.pending is not None else e.state
        r['40'], r['41'], r['42'], r['43'] = int(e.stype == 'S'), int(e.mtype == 'I'), seen, seen
        r['44'], r['45'] = int(p.buf.f > 0), int(p.buf.b > 0)  # command = "holdfwd", "holdback" (/$F, /$B)
        r['46'] = p.mode
        r['48'] = e.id  # enemynear(ifelse(var(0), 0, 1.0)), id: var(0) is 1, so enemynear(0), the one enemy
        r['f33'] = f32(0.5)  # fvar(32) * 3 + .5, fvar(32) unset
        # var(56) and var(60): var(1) is the count before this tick's (state -2 runs after -3); var(0) is 1, so the
        # || takes its right operand (1) and the ifelse its int arm (step 3's follow-up, the second rows)
        r['56'] = (p.count + 7) * 3 + 4 * 1
        r['60'] = (p.count + 3) * 5 * (p.count * 7 + 11)

    def tick(self, n):
        ps = self.players
        # commandUpdate: the automatic turn, updateFBFlip, the input update
        for p in ps:
            if p.ctrl and (p.state in (0, 11, 20) or p.state == 52 and p.anim.anim_time() == 0):
                if should_face_p2(p, self):
                    auto_turn(p)
            p.fbflip = p.facing < 0
            held = self.keys.get(n, {}).get(p.slot, set())
            before = self.keys.get(n - 1, {}).get(p.slot, set())
            p.pressed = {k for k in 'axy' if k in held and k not in before}
            right, left = 'R' in held, 'L' in held
            fwd, back = (left, right) if p.fbflip else (right, left)
            p.buf.update('U' in held, 'D' in held, back, fwd)
        # actionPrepare: the flags reset, then the hard-coded keys (inguarddist is false: no enemy attacks), in the run
        # order. After probe 39's second run: CharList.updateRunOrder (char.go 13322-13374), at the tick's start, ranks
        # an attacker 5, an idle player 4, another player 3, ties by id; under move type H P1 takes its turn after P2
        order = sorted(ps, key=lambda q: (-(5 if q.mtype == 'A' else 4 if q.mtype == 'I' else 3), q.id))
        for p in order:
            p.posfreeze = False
            b = p.buf
            if p.ctrl:
                if p.stype == 'S' and b.u > 0:
                    if p.state != 40:
                        p.change_state(40, minus=3)
                elif p.stype == 'A' and b.u == 1 and p.y <= -AIRJUMP_HEIGHT and p.airjumps < AIRJUMP_NUM:
                    if p.state != 45 or p.time > 0:
                        p.airjumps += 1
                        p.change_state(45, minus=3)
                elif p.stype == 'S' and b.d > 0:
                    if p.state != 10:
                        if p.state != 100:
                            p.vx = f32(0)
                        p.change_state(10, minus=3)
                elif p.stype == 'C' and b.d <= 0:
                    if p.state != 12:
                        p.change_state(12, minus=3)
                elif p.stype == 'S' and ((b.f > 0) != (b.b > 0)):
                    if p.state != 20:
                        p.change_state(20, minus=3)
            if p.state == 20 and (b.b > 0) == (b.f > 0):
                p.change_state(0, minus=3)
            if p.stype != 'A':
                p.airjumps = 0
        # actionRun, each player's turn, in the run order
        for p in order:
            if p.setup_done:  # state -3: the mode, then the records; state -2: the count
                if 'a' in p.pressed:
                    p.mode = 1
                self.record(p, n)
                p.count += 1
            if not p.setup_done and n >= 140:  # state -1: into the set-up state at round state 2
                p.change_state(1000, minus=-1)
            if p.count == 220 and p.slot == 0 and p.mode == 0:  # state -1: P1 into the controllers' state, ctrl 0
                p.change_state(2000, ctrl=0, minus=-1)
            if p.pending is not None:
                p.enter(self)
            run_state(p, self)
            p.size = SIZEBOX[p.stype]  # the widths and heights, before posUpdate and the landing
            # posUpdate
            if p.posfreeze:
                pass  # x held at its old position, y and z not moved
            else:
                p.x = f32(p.x + f32(p.vx * p.facing))
                p.y = f32(p.y + p.vy)
            if p.physics == 'S':
                p.vx = f32(p.vx * STAND_FRICTION)
                if abs(p.vx) < SNAP:
                    p.vx = f32(0)
            elif p.physics == 'C':
                p.vx = f32(p.vx * CROUCH_FRICTION)
            elif p.physics == 'A':
                p.vy = f32(p.vy + YACCEL)
            if p.physics == 'A' and p.vy > 0 and p.y >= 0 and p.state != 105:
                p.change_state(52)  # type A: no turn
                p.enter(self)  # from actionRun, minus 0: state 52 runs at once
                run_state(p, self)
            p.time += 1
        # globalTick: the animations step
        for p in ps:
            p.anim.step()


def read_input(path):
    keys = {}
    for line in open(path):
        line = line.split('#')[0].split()
        if len(line) != 3 or not line[1].startswith('p'):
            continue
        span, slot, k = line[0], int(line[1][1:]) - 1, line[2]
        a, _, b = span.partition('-')
        for t in range(int(a), int(b or a) + 1):
            keys.setdefault(t, {}).setdefault(slot, set()).update(k)
    return keys


def run(first=140, last=None, input_path=None):
    import os
    keys = read_input(input_path or os.path.join(os.path.dirname(os.path.abspath(__file__)), INPUT))
    w = World(keys)
    rows = {}
    for n in range(first, (last or LAST) + 1):
        w.tick(n)
        for p in w.players:
            rows[(n, p.slot)] = dict(state=p.state, stype=p.stype, vx=p.vx, vy=p.vy, anim=p.anim.no,
                                     elem=p.anim.elem_back(), ctrl=p.ctrl, facing=p.facing, x=p.x, y=p.y,
                                     power=p.power, holdfwd=int(p.buf.f > 0), holdback=int(p.buf.b > 0),
                                     rec=dict(p.rec))
    return rows


LAST, INPUT = 419, 'p39.input'


def check(trace):
    rows = run()
    got, t, cam = {}, None, {}
    for line in open(trace):
        f = line.split()
        if not f:
            continue
        if f[0] == 'T':
            t = int(f[1])
            cam[t] = f32(float(f[6]))
        elif f[0] == 'E' and (int(f[1]), int(f[2])) in rows:
            got.setdefault((int(f[1]), int(f[2])), {}).update(state=int(f[7]), stype=f[8], vx=f32(float(f[12])),
                vy=f32(float(f[13])), anim=int(f[14]), elem=int(f[15]), ctrl=int(f[18]), facing=int(float(f[19])))
        elif f[0] == 'V' and (int(f[1]), int(f[2])) in rows:
            for kv in f[3:]:
                k, v = kv.split('=')
                got.setdefault((int(f[1]), int(f[2])), {})['rec:' + k] = f32(float(v)) if k.startswith('f') else int(v)
        elif f[0] == 'W' and t is not None:
            for slot in (0, 1):
                if (t, slot) in rows and f[1] == str(56 + slot):
                    got.setdefault((t, slot), {}).update(x=f32(float(f[3])), y=f32(float(f[5])))
    compared = differ = 0
    for key in sorted(rows):
        want, g = rows[key], got.get(key, {})
        values = {k: want[k] for k in ('state', 'stype', 'vx', 'vy', 'anim', 'elem', 'ctrl', 'facing', 'x', 'y')}
        values['power'] = want['power']
        if key[0] > 140:  # state -3 records from the tick after the set-up
            values.update({'rec:' + k: v for k, v in want['rec'].items()})
            values['rec:f20'] = f32(want['rec']['f20'] - cam[key[0] - 1])  # read before the tick's camera move
        for k, w in values.items():
            if k == 'power':
                continue  # the E line's power is compared through var(36), Power, which records it
            if k in ('rec:46', 'rec:48', 'rec:f33', 'rec:56', 'rec:60') and k not in g:
                continue  # a run made before these were recorded
            compared += 1
            if g.get(k) != w:
                differ += 1
                if differ <= 40:
                    print('tick %d slot %d %s: model %r, trace %r' % (key[0], key[1], k, w, g.get(k)))
    print('%d values compared, %d differ' % (compared, differ))
    return differ == 0


if __name__ == '__main__':
    args = sys.argv[1:]
    while args and args[0] in ('--input', '--last'):
        if args[0] == '--input':
            INPUT = args[1]
        else:
            LAST = int(args[1])
        args = args[2:]
    if len(args) == 2 and args[0] == '--check':
        sys.exit(0 if check(args[1]) else 1)
    cols = ['state', 'stype', 'vx', 'vy', 'anim', 'elem', 'ctrl', 'facing', 'x', 'y', 'holdfwd', 'holdback']
    print('tick slot ' + ' '.join(cols))
    for (n, slot), r in sorted(run().items()):
        print('%d %d ' % (n, slot) + ' '.join(('%.9g' % r[c]) if isinstance(r[c], float) else str(r[c]) for c in cols))
