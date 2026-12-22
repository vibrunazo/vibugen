"""The arena's display: cuts the layers Affinity exports into the game's pictures, and composes a screen from them.

build.py runs this for the design `hud`. Every place comes from the design itself: a layer is exported on the whole
canvas, and its picture is cut to whole units around what is drawn there. examples/godot-fighting-arena/hud/README.md
says how the game puts the pictures together; `screen` does the same.
"""

from __future__ import annotations

import json
import re
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

HERE = Path(__file__).resolve().parent
NAME = "hud"
INDEX = "hud.json"
HOME = HERE.parent.parent / "examples" / "godot-fighting-arena" / "hud"
WINDOW = 3  # pixels of the arena's window for each unit
WIDTH, HEIGHT = 320, 240
WORDS = ["round_1", "round_2", "final_round", "fight", "ko"]
FONT, FONT_FILE, FONT_LICENCE = "Protest Riot", "ProtestRiot-Regular.ttf", "ProtestRiot-OFL.txt"  # for the fighters' names
PICTURES = ["life_frame", "life_lost", "life_fill", "power_frame", "power_fill", "round_open", "round_won",
            *(f"digit_{n}" for n in range(10)), *(f"word_{word}" for word in WORDS)]
LAYERS = [*PICTURES, "name"]
EXAMPLE = {"life": (0.62, 0.34), "before": (0.8, 0.34), "power": (0.7, 0.25), "won": (1, 1), "time": 47, "word": "final_round",
           "names": ("Bola", "Master Thunderfist")}


def settings() -> dict:
    source = (HERE / f"{NAME}.js").read_text(encoding="utf8")
    found = dict(re.findall(r"^// (canvas|pixels per unit|digit step|marker step|name outline): (.+)$", source, re.M))
    tones = dict(re.findall(r"^const (LIGHT|INK) = '(#\w+)'", source, re.M))
    return {"canvas": [int(n) for n in found["canvas"].split()], "unit": int(found["pixels per unit"]),
            "digit_step": float(found["digit step"]), "marker_step": float(found["marker step"]),
            "name_outline": float(found["name outline"]), "light": tones["LIGHT"], "ink": tones["INK"]}


def cut(folder: Path) -> dict[str, tuple[list[int], Image.Image]]:
    """Gives each layer's place, [x, y, width, height] in units, and its picture. The digits share one canvas."""
    unit = settings()["unit"]
    layers = {name: Image.open(folder / f"{name}.png").convert("RGBA") for name in PICTURES}
    boxes = {}
    for name, image in layers.items():
        box = image.getchannel("A").getbbox()
        if box is None:
            raise ValueError(f"the layer {name} is empty")
        boxes[name] = [box[0] // unit, box[1] // unit, -(-box[2] // unit), -(-box[3] // unit)]
    digits = [boxes[name] for name in boxes if name.startswith("digit_")]
    shared = [min(b[0] for b in digits), min(b[1] for b in digits), max(b[2] for b in digits), max(b[3] for b in digits)]
    parts = {}
    for name, image in layers.items():
        x, y, right, bottom = shared if name.startswith("digit_") else boxes[name]
        parts[name] = [x, y, right - x, bottom - y], image.crop([v * unit for v in (x, y, right, bottom)])
    return parts


def span(parts: dict, name: str) -> list[float]:
    """Where a bar's fill begins and ends, in units across the screen: its picture has a clear margin around it."""
    (x, _, _, _), image = parts[name]
    left, _, right, _ = image.getchannel("A").point(lambda alpha: 255 * (alpha >= 128)).getbbox()
    unit = settings()["unit"]
    return [round(x + left / unit, 2), round(x + right / unit, 2)]


def writing(sample: dict) -> dict:
    """The place and the size of the fighters' names, in units, from what kit.js told of the sample in the design."""
    if sample["font"] != FONT:
        raise ValueError(f"the name in the design is in {sample['font']}, and the game's font is {FONT}")
    x, y, _, h = sample["box"]
    left, _, _, below = ImageFont.truetype(str(HOME / FONT_FILE), 1000).getbbox(sample["words"], anchor="ls")
    unit, em = settings()["unit"], sample["em"]
    return {"at": [round((x - left * em / 1000) / unit, 1), round((y + h - below * em / 1000) / unit, 1)], "font_size": round(em / unit, 2)}


def index(parts: dict, sample: dict) -> dict:
    """What hud.json says: the places and sizes, in units, and how the bars, the timer and the markers move."""
    set_up, name = settings(), writing(sample)

    def part(name: str) -> dict:
        x, y, w, h = parts[name][0]
        return {"file": f"{name}.png", "at": [x, y], "size": [w, h]}

    digits = part("digit_0")
    return {
        "screen": [WIDTH, HEIGHT],
        "pixels_per_unit": set_up["unit"],
        "life": {"frame": part("life_frame"), "lost": part("life_lost"), "fill": part("life_fill"),
                 "span": span(parts, "life_fill"), "empties_from": "left"},
        "power": {"frame": part("power_frame"), "fill": part("power_fill"),
                  "span": span(parts, "power_fill"), "empties_from": "right"},
        "round": {"open": part("round_open"), "won": part("round_won"), "step": set_up["marker_step"]},
        "timer": {"at": digits["at"], "size": digits["size"], "step": set_up["digit_step"],
                  "digits": [f"digit_{n}.png" for n in range(10)]},
        "words": {word: part(f"word_{word}") for word in WORDS},
        "name": {**name, "width": round(parts["round_open"][0][0] + set_up["marker_step"] - name["at"][0], 1), "font": FONT_FILE,
                 "color": set_up["light"], "outline_color": set_up["ink"], "outline": set_up["name_outline"]},
    }


def check(folder: Path) -> list[str]:
    """Says what is wrong with the pictures in `folder`, or between them and hud.json."""
    if not (folder / INDEX).exists():
        return [f"{INDEX} is missing"]
    told, faults = json.loads((folder / INDEX).read_text(encoding="utf8")), []
    sizes = {file: told["timer"]["size"] for file in told["timer"]["digits"]}
    for group in ("life", "power", "round", "words"):
        sizes |= {part["file"]: part["size"] for part in told[group].values() if isinstance(part, dict)}
    there = {path.name for path in folder.glob("*.png")}
    wanted = {f"{name}.png" for name in PICTURES}
    faults += [f"{name} is missing" for name in (told["name"]["font"], FONT_LICENCE) if not (HOME / name).exists()]
    faults += [f"{name} is missing" for name in sorted(wanted - there)] + [f"{name} is not part of the display" for name in sorted(there - wanted)]
    faults += [f"{INDEX} does not list {name}" for name in sorted(wanted - sizes.keys())]
    for name in sorted(there & sizes.keys()):
        image = Image.open(folder / name)
        if image.mode != "RGBA" or list(image.size) != [side * told["pixels_per_unit"] for side in sizes[name]]:
            faults.append(f"{name} is {image.mode} {image.size}, and {INDEX} says {sizes[name]} units")
        elif image.getchannel("A").getbbox() is None:
            faults.append(f"{name} is empty")
        if image.info:
            faults.append(f"{name} carries metadata: {', '.join(image.info)}")
    return faults


def screen(told: dict, parts: dict, scene: Image.Image, state: dict = EXAMPLE) -> Image.Image:
    """One screen at the arena's window size, put together by hud.json as the game does: cropped fills, player 2 mirrored."""
    unit = told["pixels_per_unit"]
    view = scene.convert("RGBA").resize((WIDTH * WINDOW, HEIGHT * WINDOW), Image.Resampling.BOX)

    def put(name: str, player: int = 0, dx: float = 0, share: tuple[float, float] = (0, 1)) -> None:
        (x, y, w, h), image = parts[name]
        left, right = 0, image.width
        if share != (0, 1):  # part of a bar, cut to whole pixels of the window
            start, end = told[name.split("_")[0]]["span"]
            left, right = (round((start + (end - start) * s - x) * WINDOW) * unit // WINDOW for s in share)
        if right <= left:
            return
        piece = image.crop((left, 0, right, image.height))
        at = x + dx + left / unit
        if player == 1:
            piece, at = piece.transpose(Image.Transpose.FLIP_LEFT_RIGHT), WIDTH - at - piece.width / unit
        # half the size with linear filtering is the mean of each four pixels
        small = piece.resize((piece.width * WINDOW // unit, piece.height * WINDOW // unit), Image.Resampling.BOX)
        view.alpha_composite(small, (round(at * WINDOW), y * WINDOW))

    def write(words: str, player: int) -> None:
        name = told["name"]
        font = ImageFont.truetype(str(HOME / name["font"]), name["font_size"] * WINDOW)
        if font.getlength(words) > name["width"] * WINDOW:
            font = font.font_variant(size=font.size * name["width"] * WINDOW / font.getlength(words))
        x, y = name["at"]
        ImageDraw.Draw(view).text(((WIDTH - x if player else x) * WINDOW, y * WINDOW), words, font=font, fill=name["color"], anchor="rs" if player else "ls",
                                  stroke_width=round(name["outline"] * WINDOW), stroke_fill=name["outline_color"])

    for player in (0, 1):
        life, before = state["life"][player], state["before"][player]
        put("life_frame", player)
        put("life_lost", player, share=(1 - before, 1 - life))  # not under the life: it would show at its edges
        put("life_fill", player, share=(1 - life, 1))
        put("power_frame", player)
        put("power_fill", player, share=(0, state["power"][player]))
        for n in range(2):
            put("round_won" if n < state["won"][player] else "round_open", player, dx=n * told["round"]["step"])
        write(state["names"][player], player)
    for n, digit in enumerate(f"{state['time']:02}"):
        put(f"digit_{digit}", dx=n * told["timer"]["step"])
    if state["word"]:
        put(f"word_{state['word']}")
    return view.convert("RGB")
