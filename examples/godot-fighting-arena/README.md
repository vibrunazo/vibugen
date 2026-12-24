# The fighting arena

Two Bolas (`chars/bola-v1.1`) on a plain floor in the vibugen runtime. Player 1 is on the keyboard, through the real
command buffer. Player 2 stands still, or guards.

- **Build:** `bash examples/godot-fighting-arena/build.sh` from the repository's root, from PowerShell or Git Bash
  (needs Go on PATH). It compiles Bola with vibugen's common states into `chars/`, copies
  the runtime into `vibugen_runtime/` and writes `arena/stage.json`, `arena/notes.json` and `arena/left_out.txt`
  (what this build leaves out, and which states stop on entry). These files are **built, not committed**: rerun the
  build after the runtime or the compiler changes.
- **Open:** open `examples/godot-fighting-arena/project.godot` in Godot 4.8 and press F5 (the editor imports
  the textures on first open).
- **On screen:** the pictures of `hud/`, placed by `hud/hud.json` and drawn by `arena/display.gd`: each side's life, with the
  life just lost in brown until it shrinks away, power, name and won rounds; the timer; and the words ROUND 1, ROUND 2,
  FINAL ROUND, FIGHT and K.O. Everything is read from the world. TIME OVER, DRAW and a third round that is not the final
  one have no picture and are written in the names' font. A KO's slow motion shows, and a new match begins when one is
  over.
- **Keys:** arrows move; Z X C are the kicks a b c; A S D are the punches x y z; G steps player 2 through standing
  still, guarding standing and guarding crouching (the line above the keys says which); F1 shows the debug overlay
  (states, positions, Clsn1 red, Clsn2 blue); F5 restarts the round.
- Where the runtime stops by name (an unported branch, or a state this build left out), the reason is shown and
  printed, and the round starts again two seconds later. A state that runs with a unit left out, with no stop, says so
  in yellow.
- The fight is drawn by `arena/view.gd`, in the order and at the places the runtime gives: the stage, the characters, their
  afterimages and the explods. The stage is one plain colour, which stands for its pictures: BGPalFX and AllPalFX show on it, and a super's pause darkens it.
  Shadows are not drawn yet.
- A hit shows a spark, from `effects/`. `arena/sparks.gd` gives the world its common sparks and the scene their pictures:
  a game with art of its own changes that file. A common number with no art shows a magenta
  square; a number that is no common one shows nothing, as in IKEMEN GO.
- Sound: `arena/sounds.gd` plays what the characters ask for, common sounds from `effects/sounds/` and Bola's own, which
  the build takes out of his `.snd` into `chars/bola/sounds/`: a game with sounds of its own changes those folders. A
  sound no list has is silent, and is said once in the output (Bola has none for a KO). The Fight bus is 6 dB down and
  Master ends in a limiter (`default_bus_layout.tres`), for two loud sounds at once pass full scale.
- Smoke test: `smoke/smoke.sh` with `GODOT_BIN` naming Godot 4.8. It also measures the display against the world, and
  throws each of Bola's attacks a key can reach at a player 2 that stands still, guards standing and guards crouching,
  and prints what came of it: the hit or the guard, its spark and its sound. It makes Bola's throw too (walk into player 2
  with forward held), and what he can do while he holds: x or a hits and holds on, y and b throw down. The hold's supers
  (x and y, or a and b, with 1000 power, and down with x and y in the first) show their effects, which `smoke/effects.gd` measures:
  the afterimages, the flashes of the whole screen, the screen's shake and Bola hidden, and that a super's start (100) and the dust
  (120) show their own pictures, and so do the three falls (60 to 62). The throw's spark (11) has no art yet: a magenta
  square.
  Screenshots of a scripted run:
  `smoke/capture.sh <folder>`, of the display: `smoke/capture.sh <folder> display`, of
  a spark on each side: `smoke/capture.sh <folder> sparks`, and of both guards: `smoke/capture.sh <folder> guard`.
