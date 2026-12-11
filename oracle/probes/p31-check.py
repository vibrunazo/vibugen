"""Probe 31's measurements (p31-calibration.md), written for vibugen. Every number is printed; nothing is judged here
but what the page's expectations say, which are written down before the run.

    python oracle/probes/p31-check.py trace-equal <trace> <trace>   the T, E and V lines of two runs, line by line
    python oracle/probes/p31-check.py ikemen <run A out> <run B out> <tick,...>
    python oracle/probes/p31-check.py godot <png>
"""
import sys
from collections import Counter

from PIL import Image

FILL = (64, 96, 128)
# compiler/fixtures/art.go's palettes 1,1 (P1) and 1,2 (P2), index 0 to 6
PALS = [[(0, 0, 0), (20, 20, 40), (60, 120, 220), (180, 210, 255), (220, 40, 40), (250, 220, 60), (60, 200, 90)],
        [(0, 0, 0), (40, 20, 20), (230, 140, 40), (255, 220, 170), (150, 40, 220), (60, 220, 250), (200, 60, 160)]]


def tev(path):
    return [l.rstrip("\n") for l in open(path, encoding="utf-8") if l[:2] in ("T ", "E ", "V ")]


def trace_equal(a, b):
    la, lb = tev(a), tev(b)
    diff = sum(1 for x, y in zip(la, lb) if x != y) + abs(len(la) - len(lb))
    print(f"T, E and V lines: {len(la)} and {len(lb)}; {diff} differ")
    return diff == 0


def positions(trace):
    """(tick, player number) -> x relative to the camera, and facing, from the E lines."""
    pos = {}
    for l in open(trace, encoding="utf-8"):
        f = l.split()
        if f and f[0] == "E" and f[5] == "0":
            pos[(int(f[1]), int(f[4]))] = (float(f[10]), float(f[19]))
    return pos


def rgb(img):
    return img.convert("RGBA")


def box(pixels):
    xs = [p[0] for p in pixels]
    ys = [p[1] for p in pixels]
    return (min(xs), min(ys), max(xs) + 1, max(ys) + 1) if pixels else None


def blocks_uniform(img, b, n=3):
    """Whether every n x n cell from the box's corner holds one colour."""
    x0, y0, x1, y1 = b
    bad = 0
    for cy in range(y0, y1, n):
        for cx in range(x0, x1, n):
            cs = {img.getpixel((x, y))[:3] for x in range(cx, min(cx + n, x1)) for y in range(cy, min(cy + n, y1))}
            bad += len(cs) > 1
    return bad


def ikemen(out_a, out_b, ticks):
    pos = positions(f"{out_a}/p31a.trace")
    for t in ticks:
        a = rgb(Image.open(f"{out_a}/p31a-shot-{t}.png"))
        bimg = rgb(Image.open(f"{out_b}/p31b-shot-{t}.png"))
        w, h = a.size
        alpha = Counter(p[3] for p in a.getdata())
        other_b = [(x, y) for y in range(h) for x in range(w) if bimg.getpixel((x, y))[:3] != FILL]
        print(f"tick {t}: A {a.size}, B {bimg.size}, A's alpha {dict(alpha)}")
        print(f"  B, players invisible: {len(other_b)} pixels not the fill, in {box(other_b)}; "
              f"colours {Counter(bimg.getpixel(p)[:3] for p in other_b).most_common(4)}")
        drawn = [(x, y) for y in range(h) for x in range(w) if a.getpixel((x, y)) != bimg.getpixel((x, y))]
        for side, name, pal in ((lambda p: p[0] < w // 2, "P1", PALS[0]), (lambda p: p[0] >= w // 2, "P2", PALS[1])):
            px = [p for p in drawn if side(p)]
            b = box(px)
            if not b:
                print(f"  {name}: nothing drawn")
                continue
            cols = Counter(a.getpixel(p)[:3] for p in px)
            foreign = {c: n for c, n in cols.items() if c not in pal}
            pno = 1 if name == "P1" else 2
            guess = {}
            for d in (-1, 0, 1):
                if (t + d, pno) in pos:
                    x, _ = pos[(t + d, pno)]
                    guess[t + d] = round(w / 2 + 3 * x - 36, 3)
            print(f"  {name}: box {b} ({b[2] - b[0]}x{b[3] - b[1]}), 3x3 cells not of one colour: "
                  f"{blocks_uniform(a, b)}, colours {dict(cols.most_common(4))}, not in its palette: {foreign}; "
                  f"left edge if it shows tick t-1, t, t+1: {guess}")


def godot(path):
    img = rgb(Image.open(path))
    w, h = img.size
    pattern = [[(60, 120, 220), (20, 20, 40), (230, 140, 40), (40, 20, 20)],
               [(255, 255, 255), (1, 2, 3), (254, 253, 252), (128, 128, 128)]]
    ax, ay = 850, 408
    bad, inside = 0, set()
    for ty in range(2):
        for tx in range(4):
            for y in range(ay + 3 * ty, ay + 3 * ty + 3):
                for x in range(ax + 3 * tx, ax + 3 * tx + 3):
                    inside.add((x, y))
                    bad += img.getpixel((x, y))[:3] != pattern[ty][tx]
    bg_bad = sum(1 for y in range(h) for x in range(w) if (x, y) not in inside and img.getpixel((x, y))[:3] != FILL)
    print(f"godot: {img.size}; the pattern's {len(inside)} pixels: {bad} differ; the background's "
          f"{w * h - len(inside)}: {bg_bad} differ")


if __name__ == "__main__":
    cmd = sys.argv[1]
    if cmd == "trace-equal":
        sys.exit(0 if trace_equal(sys.argv[2], sys.argv[3]) else 1)
    elif cmd == "ikemen":
        ikemen(sys.argv[2], sys.argv[3], [int(t) for t in sys.argv[4].split(",")])
    elif cmd == "godot":
        godot(sys.argv[2])
