"""Build the arena's sparks, its dust and its on-screen display in Affinity from the scripts in this folder.

    python tools/affinity/build.py                       # all of them: export the pictures of every design
    python tools/affinity/build.py hit_light             # one of them; the display is called hud
    python tools/affinity/build.py hit_light --force     # draw it again from its script, replacing the design
    python tools/affinity/build.py hit_light --preview   # draw it from its script, leave it in the working folder
    python tools/affinity/build.py --check               # only check the pictures that are there
    python tools/affinity/build.py --clean               # remove the working folder

VIBUGEN_DESIGN_DIR names the folder that keeps the designs. A design that is there is the source: it may hold hand
edits, so its pictures are exported as they are and the file is never written, unless --force is given. Even then a
design stays as it is unless drawn.json beside it shows that nobody changed it since it was drawn. A design that is not
there is drawn from its script first.

Affinity needs to be running with its MCP server on (port 6767). Its scripts can only read and write on the Desktop,
so the work happens in a folder there and the results are copied out of it. A spark's script starts with its settings:
`// canvas:` in pixels, `// ticks:` for each frame at 60 a second, and `// blend:`. A frame added to a design by hand
needs its ticks added there. effects/sparks.json is written from these lines. The display has settings of its own, and
hud/hud.json is written from them and from where things are in the design; hud_screen.png in the working folder shows
the pictures put together as the game does.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import shutil
import sys
from pathlib import Path

from PIL import Image, ImageChops

sys.dont_write_bytecode = True  # no __pycache__ in this folder
import hud
from affinity_mcp import Affinity, AffinityError

HERE = Path(__file__).resolve().parent
ARENA = HERE.parent.parent / "examples" / "godot-fighting-arena"
EFFECTS = ARENA / "effects"
WORK = Path.home() / "Desktop" / "vibugen_affinity_work"
SPARKS = ["hit_light", "hit_medium", "hit_hard", "hit_super", "guard", "super_start", "dust",
          "land_light", "land_medium", "land_hard"]
DESIGNS = [*SPARKS, hud.NAME]
RECORD = "drawn.json"  # beside the designs: what each was when it was last drawn from its script
PIXELS_PER_UNIT = 4  # a spark's canvas pixels for each pixel of a 320x240 screen

EXPORT = """
alone();
doc = Document.load(`${WORK}/${NAME}.afdesign`);
finish(`${WORK}/out/${NAME}.afdesign`, () => {
  const names = frames().map(labelOf).filter((name) => !name.startsWith('_'));
  if ([...names].sort().join() !== [...LAYERS].sort().join()) throw new Error(`the layers are ${names}, and should be ${LAYERS}`);
  exportFrames();
});
"""


def settings(name: str) -> dict:
    source = (HERE / f"{name}.js").read_text(encoding="utf8")
    found = dict(re.findall(r"^// (canvas|ticks|blend): (.+)$", source, re.M))
    return {"canvas": int(found["canvas"]), "ticks": [int(n) for n in found["ticks"].split()], "blend": found["blend"].strip()}


def constants(name: str) -> dict:
    """What a design's script finds set: kit.js says what each means. LAYERS are the top-level layers it has to have."""
    if name == hud.NAME:
        display = hud.settings()
        return {"CANVAS": display["canvas"], "ORIGIN": 0, "UNIT": display["unit"], "TICKS": [], "LAYERS": hud.LAYERS,
                "DIGIT_STEP": display["digit_step"], "MARKER_STEP": display["marker_step"], "NAME_OUTLINE": display["name_outline"]}
    spark = settings(name)
    return {"CANVAS": [spark["canvas"]] * 2, "ORIGIN": spark["canvas"] / 2, "UNIT": PIXELS_PER_UNIT, "TICKS": spark["ticks"],
            "LAYERS": [f"frame_{i:02}" for i in range(len(spark["ticks"]))]}


def home(name: str) -> Path:
    """The folder of the arena that a design's pictures go to."""
    return hud.HOME if name == hud.NAME else EFFECTS / name


def designs() -> Path:
    folder = os.environ.get("VIBUGEN_DESIGN_DIR")
    if not folder:
        sys.exit("VIBUGEN_DESIGN_DIR is not set: point it at the folder that keeps the .afdesign files")
    if not Path(folder).is_dir():
        sys.exit(f"VIBUGEN_DESIGN_DIR is not a folder: {folder}")
    return Path(folder)


def fingerprint(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def keep(name: str, drawn: Path) -> None:
    """Puts a design just drawn into the designs' folder and notes what it was, so that a later edit can be told."""
    design, record = designs() / f"{name}.afdesign", designs() / RECORD
    shutil.copyfile(drawn, design)
    known = json.loads(record.read_text(encoding="utf8")) if record.exists() else {}
    record.write_text(json.dumps({**known, name: fingerprint(design)}, indent=2) + "\n", encoding="utf8", newline="\n")


def edited(name: str) -> bool:
    """True when the design that is there is not the one this program last put there, or nothing says that it is."""
    design, record = designs() / f"{name}.afdesign", designs() / RECORD
    known = json.loads(record.read_text(encoding="utf8")) if record.exists() else {}
    return design.exists() and known.get(name) != fingerprint(design)


def build(name: str, affinity: Affinity, preview: bool, force: bool) -> bool:
    if force and not preview and edited(name):
        print(f"{name}: NOT drawn again: the design may hold hand edits, {RECORD} does not know it as it is. Move it away first to have it drawn anew")
        return False
    out = WORK / "out"
    shutil.rmtree(out, ignore_errors=True)
    out.mkdir(parents=True)
    design = None if preview else designs() / f"{name}.afdesign"
    draw = preview or force or not design.exists()
    if draw:
        body = (HERE / f"{name}.js").read_text(encoding="utf8")
    else:
        shutil.copy2(design, WORK / design.name)
        body = EXPORT
    said = run_script(name, affinity, body, **constants(name))
    if not said:
        return False
    made = finish_display(out, said) if name == hud.NAME else finish_spark(out)
    if not check(name, made):
        return False
    if preview:
        return True
    images, target = sorted(made.glob("*.png")), home(name)
    target.mkdir(parents=True, exist_ok=True)
    for old in target.glob("*.png"):
        if not (made / old.name).exists():
            old.unlink()
    changed = [image for image in images if not same_picture(image, target / image.name)]
    for image in changed:
        shutil.copyfile(image, target / image.name)
    if name == hud.NAME:
        shutil.copyfile(made / hud.INDEX, target / hud.INDEX)
    print(f"{name}: {len(changed)} pictures changed")
    if draw:
        keep(name, out / design.name)
        print(f"{name}: drew the design and its pictures")
    else:
        print(f"{name}: exported the design that is there (--force draws it again)")
    return True


def run_script(name: str, affinity: Affinity, body: str, **constants: object) -> str:
    """Runs kit.js and `body` in Affinity, with `constants` set in front of them. Gives what they said, or nothing if they failed."""
    known = {"WORK": WORK.as_posix(), "NAME": name, **constants}
    header = "const " + ", ".join(f"{key} = {json.dumps(value)}" for key, value in known.items()) + ";\n"
    try:
        said = affinity.run(header + (HERE / "kit.js").read_text(encoding="utf8") + body).strip()
    except AffinityError as error:
        said = str(error)
    print(said)
    if f"{name}: saved" not in said:  # Affinity reports a script's error as ordinary output
        print(f"{name}: FAILED, nothing was changed")
        return ""
    return said


def finish_spark(out: Path) -> Path:
    """A spark's frames are what Affinity exported."""
    for image in out.glob("frame_*.png"):
        save_pixels(Image.open(image), image)
    return out


def finish_display(out: Path, said: str) -> Path:
    """The display's pictures are cut out of what Affinity exported. Shows them on a screen, in the working folder."""
    made, parts = out / hud.NAME, hud.cut(out)
    told = hud.index(parts, json.loads(re.search(r"^text name (.+)$", said, re.M)[1]))
    made.mkdir()
    for part, (_, image) in parts.items():
        save_pixels(image, made / f"{part}.png")
    (made / hud.INDEX).write_text(tidy(told) + "\n", encoding="utf8", newline="\n")
    scene = out / "_scene.png"  # a design may have lost it: the game does not need it
    hud.screen(told, parts, Image.open(scene) if scene.exists() else Image.new("RGBA", (hud.WIDTH, hud.HEIGHT), "#284838")).save(WORK / "hud_screen.png")
    return made


def tidy(value: object, depth: int = 0) -> str:
    """JSON with everything that fits on a line on one line."""
    line, step = json.dumps(value), "  " * (depth + 1)
    if depth and len(line) <= 100 or not isinstance(value, (dict, list)):
        return line
    inner = [f"{json.dumps(key)}: {tidy(v, depth + 1)}" for key, v in value.items()] if isinstance(value, dict) else [tidy(v, depth + 1) for v in value]
    left, right = "{}" if isinstance(value, dict) else "[]"
    return f"{left}\n{step}" + f",\n{step}".join(inner) + f"\n{step[2:]}{right}"


def save_pixels(image: Image.Image, path: Path) -> None:
    """Affinity writes the time and its own name into a PNG; only the pixels are kept."""
    clean = Image.new("RGBA", image.size)
    clean.paste(image.convert("RGBA"))
    clean.save(path, optimize=True)


def same_picture(new: Path, old: Path) -> bool:
    """True when two frames look the same: Affinity renders soft edges a level or two differently from run to run."""
    if not old.exists() or Image.open(new).size != Image.open(old).size:
        return False
    for shade in (0, 255):
        a, b = (Image.alpha_composite(Image.new("RGBA", image.size, (shade,) * 3 + (255,)), image) for image in map(Image.open, (new, old)))
        if max(high for _, high in ImageChops.difference(a.convert("RGB"), b.convert("RGB")).getextrema()) > 3:
            return False
    return True


def check(name: str, folder: Path) -> bool:
    """Says what is wrong with the pictures in `folder`; for a spark: sizes, empty or repeated frames, anything touching the edge."""
    if name == hud.NAME:
        faults = hud.check(folder)
        print(f"{name}: {len(list(folder.glob('*.png')))} pictures, " + ("; ".join(faults) or "no faults"))
        return not faults
    spark, faults, last = settings(name), [], None
    images = sorted(folder.glob("frame_*.png"))
    if len(images) != len(spark["ticks"]):
        faults.append(f"{len(images)} frames for {len(spark['ticks'])} ticks entries")
    for path in images:
        image = Image.open(path)
        if image.mode != "RGBA" or image.size != (spark["canvas"],) * 2:
            faults.append(f"{path.name} is {image.mode} {image.size}")
        box = image.getchannel("A").getbbox()
        if box is None:
            faults.append(f"{path.name} is empty")
        elif min(box[0], box[1], image.width - box[2], image.height - box[3]) < 1:
            faults.append(f"{path.name} touches the edge of the canvas")
        if image.info:
            faults.append(f"{path.name} carries metadata: {', '.join(image.info)}")
        if image.tobytes() == last:
            faults.append(f"{path.name} repeats the frame before it")
        last = image.tobytes()
    print(f"{name}: {len(images)} frames, {sum(spark['ticks'])} ticks, " + ("; ".join(faults) or "no faults"))
    return not faults


def write_index() -> None:
    """Writes effects/sparks.json for every spark that has frames."""
    index = {"ticks_per_second": 60, "pixels_per_unit": PIXELS_PER_UNIT, "sparks": {}}
    for name in SPARKS:
        spark = settings(name) if (HERE / f"{name}.js").exists() and (EFFECTS / name).is_dir() else None
        if spark:
            index["sparks"][name] = {
                "size": [spark["canvas"]] * 2,
                "axis": [spark["canvas"] // 2] * 2,
                "blend": spark["blend"],
                "frames": [{"file": f"{name}/frame_{i:02}.png", "ticks": ticks} for i, ticks in enumerate(spark["ticks"])],
            }
    (EFFECTS / "sparks.json").write_text(tidy(index) + "\n", encoding="utf8", newline="\n")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("names", nargs="*", metavar="design", help=f"any of {', '.join(DESIGNS)}; all of them when none is named")
    parser.add_argument("--preview", action="store_true", help="draw only, and leave the results in the working folder")
    parser.add_argument("--force", action="store_true", help="draw designs that already exist again, replacing them")
    parser.add_argument("--check", action="store_true", help="check the pictures that are there, without Affinity")
    parser.add_argument("--clean", action="store_true", help="remove the working folder")
    args = parser.parse_args()
    unknown, names = set(args.names) - set(DESIGNS), args.names or DESIGNS
    if unknown:
        parser.error(f"no such design: {', '.join(sorted(unknown))}")
    good = True
    if args.check:
        good = all([check(name, home(name)) for name in names])
    elif args.names or not args.clean:
        if not args.preview:
            designs()
        try:
            with Affinity() as affinity:
                good = all([build(name, affinity, args.preview, args.force) for name in names])
        except (AffinityError, ValueError) as error:
            print(error)
            good = False
        if not args.preview and set(names) & set(SPARKS):
            write_index()
    if args.clean:
        shutil.rmtree(WORK, ignore_errors=True)
        print("removed the working folder")
    return 0 if good else 1


if __name__ == "__main__":
    sys.exit(main())
