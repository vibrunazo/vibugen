"""A generated fight: both players' keys drawn from a seed, for runs that meet orders nobody writes a scenario for.

  python oracle/probes/fight-gen.py <P1's .cmd> <P2's .cmd> <seed> <frames> <out.input> [<first frame with a key> [<never> [<also>]]]

Each player does one thing after another, drawn by weight: walk towards the other, walk back (which guards), jump, crouch and
press, press while standing, give one of its character's own commands (read from its .cmd, so nothing of a character is kept
here), press what it likes for a while, or stand. Forward is the side it starts on, so a player that has crossed the other walks
and gives its commands the wrong way round until it is crossed again: that is wanted too. <never>, such as xy,ab,Db, are keys no
player holds together: for a character whose move on them is not compiled yet (- for none). <also>, such as p1@300:Dab, are
buttons pressed on a frame whatever the player does, with the directions held from six frames before: a move no command string
gives whole. The generator is written out here
(the minimal standard one), so that a seed gives the same fight under any Python."""
import re
import sys

BUTTONS = "abcxyzs"
WEIGHTS = [("forward", 26), ("back", 10), ("jump", 11), ("crouch", 11), ("press", 14), ("command", 20), ("mash", 4), ("stand", 4)]


class Draw:
    def __init__(self, seed):
        self.s = seed

    def below(self, n):
        self.s = 16807 * self.s % 2147483647
        return self.s % n

    def between(self, lo, hi):
        return lo + self.below(hi - lo + 1)

    def of(self, items):
        return items[self.below(len(items))]


def commands(path):
    """The command strings of a .cmd that hands could give: at most ten elements."""
    out = []
    for line in open(path, encoding="latin-1"):
        line = line.split(";")[0].strip()
        m = re.match(r"(?i)command\s*=\s*(.+)$", line)
        if m:
            steps = [re.sub(r"[~/$>\d\s]", "", e) for e in m[1].split(",")]
            if len(steps) <= 10 and all(re.fullmatch(r"[UDBFabcxyzs+]+", e) for e in steps):
                out.append([e.replace("+", "") for e in steps])
    return out


def keys_of(element, forward):
    back = "L" if forward == "R" else "R"
    return "".join({"F": forward, "B": back}.get(k, k) for k in element)


def player(draw, cmds, forward, first, frames):
    """[(from, to, keys)] of one player."""
    back = "L" if forward == "R" else "R"
    out, t = [], first + draw.below(20)
    total = sum(w for _, w in WEIGHTS)
    while t < frames - 60:
        n = draw.below(total)
        for what, w in WEIGHTS:
            if n < w:
                break
            n -= w
        if what == "forward":
            d = draw.between(8, 40)
            out.append((t, t + d, forward))
        elif what == "back":
            d = draw.between(8, 45)
            out.append((t, t + d, back))
        elif what == "jump":
            d = draw.between(20, 45)
            out.append((t, t + 3, draw.of(["U", "U" + forward, "U" + forward, "U" + back])))
            if draw.below(3):
                b = t + draw.between(8, 30)
                out.append((b, b + 1, draw.of("abxy")))
        elif what == "crouch":
            d = draw.between(12, 35)
            out.append((t, t + d, "D" + draw.of(["", "", back])))
            if draw.below(4):
                b = t + draw.between(4, d)
                out.append((b, b + 1, draw.of("abxy")))
        elif what == "press":
            d = draw.between(3, 25)
            out.append((t, t + 1, draw.of(["a", "b", "x", "y", "x", "y", forward + "y", back + "y", "c", "z", "xy", "ab"])))
            if not draw.below(40):
                out.append((t, t + 1, "s"))
        elif what == "command" and cmds:
            d, steps = 0, draw.of(cmds)
            for i, e in enumerate(steps):
                hold = draw.between(1, 3)
                out.append((t + d, t + d + hold - 1, keys_of(e, forward)))
                again = i + 1 < len(steps) and steps[i + 1] == e # let go between two of the same
                d += hold + (draw.between(1, 2) if again else int(draw.below(4) == 0))
            d += draw.between(1, 20)
        elif what == "mash":
            d = draw.between(10, 40)
            for i in range(0, d, 3):
                out.append((t + i, t + i, draw.of("abxy") + draw.of(["", "", "D", forward, back])))
        else:
            d = draw.between(3, 25)
        t += d + 1
    return out


def without(events, never):
    """The events, less the buttons that would complete a set of keys that is never held."""
    held, out = {}, []
    for f, t, keys in events:
        for ban in never:
            if any(set(ban) <= held.get(i, set()) | set(keys) for i in range(f, t + 1)):
                keys = "".join(k for k in keys if k not in ban or k.isupper())
        if keys:
            out.append((f, t, keys))
            for i in range(f, t + 1):
                held.setdefault(i, set()).update(keys)
    return out


def main():
    a = sys.argv[1:]
    seed, frames = int(a[2]), int(a[3])
    first = int(a[5]) if len(a) > 5 else 200
    never = a[6].split(",") if len(a) > 6 and a[6] != "-" else []
    also = [re.match(r"(p[12])@(\d+):(\w+)$", x).groups() for x in a[7].split(",")] if len(a) > 7 else []
    draw = Draw(seed)
    lines = ["# A generated fight (fight-gen.py), seed %d, %d frames" % (seed, frames), "seed %d" % seed, "pmtime 0", "frames %d" % frames]
    held = []
    for p, path, forward in (("p1", a[0], "R"), ("p2", a[1], "L")):
        held += [(f, t, p, k) for f, t, k in without(player(draw, commands(path), forward, first, frames), never)]
    for who, at, keys in also:
        at, clear = int(at), []
        for f, t, p, k in held: # its other keys make way
            if p != who or t < at - 6 or f > at:
                clear.append((f, t, p, k))
            else:
                clear += [(a0, b0, p, k) for a0, b0 in ((f, at - 7), (at + 1, t)) if a0 <= b0]
        held = clear + [(at - 6, at - 1, who, re.sub("[abcxyzs]", "", keys)), (at, at, who, keys)]
    for f, t, p, k in sorted(held):
        lines.append("%d-%d %s %s" % (f, t, p, k) if t > f else "%d %s %s" % (f, p, k))
    with open(a[4], "w", encoding="ascii", newline="\n") as o:
        o.write("\n".join(lines) + "\n")
    print("%s: %d lines" % (a[4].replace("\\", "/").split("/")[-1], len(held)))


if __name__ == "__main__":
    main()
