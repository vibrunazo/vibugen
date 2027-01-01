"""Probe 90's fights on IKEMEN GO's headless build (oracle/probes/p90-fights.md): each benchmark character named against an opponent, with vibugen's
common states, through fight-gen.py's generated keys. Nothing it writes may be committed: it is made from other people's characters.

  python -B oracle/probes/p90-fights.py <release> <headless.exe> <work folder> <opponent> <seeds, 1,2> <character> [<character> ...]

A character is named by its folder beside the repository, as in docs/benchmark-count.md; its .def is the one TestBenchmarkCount takes. An even seed puts the
character on the right, with both sides' power full. The keys begin on tick 200, or on the one
after an @, as in dio@400: one pressed while a long intro goes on would skip it, which the runtime stops at by name. It leaves <work>/<character>-<opponent>-<seed>.trace and .replay and <work>/fights.list, for TestLocalFights (VG_FIGHTS).
"""
import concurrent.futures
import glob
import os
import re
import shutil
import subprocess
import sys

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TICKS, JOBS = 3000, 5


def text(path):
    return open(path, encoding="latin-1").read()


def found():
    """The folder's name: its .def. Of several the one named as its folder is, else the shortest name, as TestBenchmarkCount does."""
    def named(path):
        return os.path.basename(path)[:-4].lower() == os.path.basename(os.path.dirname(path)).lower()

    out = {}
    for base, deep in (("../community-chars", 1), ("../community-chars", 2), ("../engines/mugen-1.1b1/mugen-1.1b1/chars", 1)):
        root = os.path.normpath(os.path.join(REPO, base))
        for path in sorted(glob.glob(os.path.join(root, *["*"] * deep, "*.def")), key=lambda p: (named(p), -len(p))):
            t = text(path)
            if re.search(r"(?im)^\s*cmd\s*=", t) and re.search(r"(?im)^\s*cns\s*=", t):
                out[os.path.relpath(path, root).split(os.sep)[0]] = path
    return out


def cmd_of(path):
    return os.path.join(os.path.dirname(path), re.search(r"(?im)^\s*cmd\s*=\s*([^;\r\n]*?)\s*(;.*)?$", text(path))[1])


def main():
    release, engine, work, other, seeds, *names = sys.argv[1:]
    work = os.path.abspath(work)
    defs = found()
    begins = {n: at or "200" for n, _, at in (a.partition("@") for a in names)}
    names = list(begins)
    shutil.rmtree(os.path.join(work, "chars"), ignore_errors=True)
    os.makedirs(os.path.join(work, "chars"), exist_ok=True)
    for n in {*names, other}:  # one folder each, by the character's name: run.sh's list is parted by spaces
        shutil.copytree(os.path.dirname(defs[n]), os.path.join(work, "chars", n))
    free = list(range(JOBS))

    def fight(name, seed):
        pair = (name, other) if seed % 2 else (other, name)
        run = f"{name}-{other}-{seed}"
        script = os.path.join(work, run + ".input")
        subprocess.run([sys.executable, "-B", os.path.join(REPO, "oracle/probes/fight-gen.py"), *[cmd_of(defs[n]) for n in pair], str(seed), str(TICKS), script, begins[name]],
                       check=True, stdout=subprocess.DEVNULL)
        slot = free.pop()
        rel = subprocess.run(["bash", "-c", 'realpath --relative-to="$(cd "$1" && pwd)" "$(cd "$2" && pwd)"', "-", REPO, os.path.join(work, "chars")], check=True, capture_output=True, text=True).stdout.strip()
        env = dict(os.environ, VG_ENGINE=engine, VG_STCOMMON="common/vibugen-common.cns", VG_CHARS=" ".join(f"{rel}/{n}" for n in sorted(set(pair))))
        args = ["bash", "oracle/run.sh", release, os.path.join(work, f"run{slot}").replace("\\", "/"), script.replace("\\", "/"), work.replace("\\", "/")]
        for side, n in zip(("-p1", "-p2"), pair):
            args += [side, f"{n}/{os.path.basename(defs[n])}"]
        if seed % 2 == 0:
            args += ["-p1.power", "3000", "-p2.power", "3000"]
        done = subprocess.run(args, cwd=REPO, env=env, stdin=subprocess.DEVNULL, capture_output=True, text=True, errors="replace")
        free.append(slot)
        if done.returncode or not os.path.exists(os.path.join(work, run + ".trace")):
            return f"{run}: IKEMEN GO's run failed: {(done.stderr or done.stdout).strip()[-300:]}", None
        ticks = sum(l.startswith("T ") for l in open(os.path.join(work, run + ".trace"), encoding="utf-8", errors="replace"))
        return f"{run}: {ticks} ticks", "|".join([run, pair[0], pair[1], os.path.basename(defs[pair[0]]), os.path.basename(defs[pair[1]]), "power=3000,3000" if seed % 2 == 0 else ""])

    with concurrent.futures.ThreadPoolExecutor(JOBS) as pool:
        made = list(pool.map(lambda a: fight(*a), [(n, int(s)) for n in names for s in seeds.split(",")]))
    for line, _ in made:
        print(line)
    with open(os.path.join(work, "fights.list"), "w", encoding="utf-8", newline="\n") as f:
        f.writelines(l + "\n" for _, l in made if l)
    return 0 if all(l for _, l in made) else 1


sys.exit(main())
