"""Build the hit and guard sparks in Affinity from the scripts in this folder.

    python tools/affinity/build.py                       # all five: export the frames of every design
    python tools/affinity/build.py hit_light             # one of them
    python tools/affinity/build.py hit_light --force     # draw it again from its script, replacing the design
    python tools/affinity/build.py hit_light --preview   # draw it from its script, leave it in the working folder
    python tools/affinity/build.py --check               # only check the frames that are there
    python tools/affinity/build.py --clean               # remove the working folder

VIBUGEN_DESIGN_DIR names the folder that keeps the designs. A design that is there is the source: it may hold hand
edits, so its frames are exported as they are and the file is never written, unless --force is given. A design that is
not there is drawn from its script first.

Affinity needs to be running with its MCP server on (port 6767). Its scripts can only read and write on the Desktop,
so the work happens in a folder there and the results are copied out of it. Each script starts with its settings:
`// canvas:` in pixels, `// ticks:` for each frame at 60 a second, and `// blend:`. A frame added to a design by hand
needs its ticks added there. effects/sparks.json is written from these lines.
"""

from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import sys
from pathlib import Path

from PIL import Image, ImageChops

sys.dont_write_bytecode = True  # no __pycache__ in this folder
from affinity_mcp import Affinity, AffinityError

HERE = Path(__file__).resolve().parent
EFFECTS = HERE.parent.parent / "examples" / "godot-fighting-arena" / "effects"
WORK = Path.home() / "Desktop" / "vibugen_affinity_work"
SPARKS = ["hit_light", "hit_medium", "hit_hard", "hit_super", "guard"]
PIXELS_PER_UNIT = 4  # canvas pixels for each pixel of a 320x240 screen

EXPORT = """
doc = Document.load(`${WORK}/${NAME}.afdesign`);
finish(`${WORK}/out/${NAME}.afdesign`, () => {
  const names = frames().map(labelOf), wanted = TICKS.map((_, i) => `frame_${String(i).padStart(2, '0')}`);
  if (names.join() !== wanted.join()) throw new Error(`the layers are ${names}, the ticks are for ${wanted}`);
  exportFrames();
});
"""


def settings(name: str) -> dict:
    source = (HERE / f"{name}.js").read_text(encoding="utf8")
    found = dict(re.findall(r"^// (canvas|ticks|blend): (.+)$", source, re.M))
    return {"canvas": int(found["canvas"]), "ticks": [int(n) for n in found["ticks"].split()], "blend": found["blend"].strip()}


def designs() -> Path:
    folder = os.environ.get("VIBUGEN_DESIGN_DIR")
    if not folder:
        sys.exit("VIBUGEN_DESIGN_DIR is not set: point it at the folder that keeps the .afdesign files")
    if not Path(folder).is_dir():
        sys.exit(f"VIBUGEN_DESIGN_DIR is not a folder: {folder}")
    return Path(folder)


def build(name: str, affinity: Affinity, preview: bool, force: bool) -> bool:
    spark = settings(name)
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
    header = f"const WORK = '{WORK.as_posix()}', NAME = '{name}', CANVAS = {spark['canvas']}, UNIT = {PIXELS_PER_UNIT}, TICKS = {spark['ticks']};\n"
    try:
        said = affinity.run(header + (HERE / "kit.js").read_text(encoding="utf8") + body).strip()
    except AffinityError as error:
        said = str(error)
    print(said)
    if f"{name}: saved" not in said:  # Affinity reports a script's error as ordinary output
        print(f"{name}: FAILED, nothing was changed")
        return False
    images = sorted(out.glob("frame_*.png"))
    for image in images:
        # Affinity writes the time and its own name into the file; only the pixels are kept.
        pixels = Image.open(image).convert("RGBA")
        clean = Image.new("RGBA", pixels.size)
        clean.paste(pixels)
        clean.save(image, optimize=True)
    if not check(name, out):
        return False
    if preview:
        return True
    target = EFFECTS / name
    target.mkdir(parents=True, exist_ok=True)
    for old in target.glob("frame_*.png"):
        if not (out / old.name).exists():
            old.unlink()
    changed = [image for image in images if not same_picture(image, target / image.name)]
    for image in changed:
        shutil.copyfile(image, target / image.name)
    print(f"{name}: {len(changed)} frames changed")
    if draw:
        shutil.copyfile(out / design.name, design)
        print(f"{name}: drew the design and its frames")
    else:
        print(f"{name}: exported the design that is there (--force draws it again)")
    return True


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
    """Says what is wrong with the frames in `folder`: sizes, empty or repeated frames, anything touching the edge."""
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
    text = json.dumps(index, indent=2)
    text = re.sub(r"\[\s+(\d+),\s+(\d+)\s+\]", r"[\1, \2]", text)
    text = re.sub(r'\{\s+("file": "[^"]+"),\s+("ticks": \d+)\s+\}', r"{\1, \2}", text)
    (EFFECTS / "sparks.json").write_text(text + "\n", encoding="utf8", newline="\n")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("names", nargs="*", metavar="spark", help=f"any of {', '.join(SPARKS)}; all of them when none is named")
    parser.add_argument("--preview", action="store_true", help="draw only, and leave the results in the working folder")
    parser.add_argument("--force", action="store_true", help="draw designs that already exist again, replacing them")
    parser.add_argument("--check", action="store_true", help="check the frames that are there, without Affinity")
    parser.add_argument("--clean", action="store_true", help="remove the working folder")
    args = parser.parse_args()
    unknown = set(args.names) - set(SPARKS)
    if unknown:
        parser.error(f"no such spark: {', '.join(sorted(unknown))}")
    good = True
    if args.check:
        good = all([check(name, EFFECTS / name) for name in args.names or SPARKS])
    elif args.names or not args.clean:
        if not args.preview:
            designs()
        try:
            with Affinity() as affinity:
                good = all([build(name, affinity, args.preview, args.force) for name in args.names or SPARKS])
        except AffinityError as error:
            print(error)
            good = False
        if not args.preview:
            write_index()
    if args.clean:
        shutil.rmtree(WORK, ignore_errors=True)
        print("removed the working folder")
    return 0 if good else 1


if __name__ == "__main__":
    sys.exit(main())
