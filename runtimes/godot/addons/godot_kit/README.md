# godot-agent-kit

Ground rules and tooling that keep coding agents, including small local
models, out of the mistakes they make in Godot projects. Extracted from the
godot-roguelite-starting-project, where it was built up over months of agent
work, and shared by every Godot game that vendors it.

What it gives a game:

- **Runners that never hang and never lie.** Godot idles forever on a script
  error; the kit runs it under a watchdog that kills the whole process tree,
  fails a run on any `SCRIPT ERROR` even when Godot exits 0, takes the engine
  with it when the kit itself is killed from outside, and proves all three
  with `check-runners`.
- **Fast, frame-rate-aware tests.** Frames run back to back (`--fixed-fps`),
  so game time is cheap, and `## fps_matrix: 12, 30, 60` runs a suite at
  several render rates to catch gameplay that breaks on slow devices.
- **A harness that makes the right test the easy one.** Isolated tests,
  soft checks with the failing line, script errors and leaked nodes fail the
  test, waits on conditions, input by action name, exit code set once.
- **A lint with no suppressions.** Every violation prints a one-line reason,
  so an agent gets the fix at the moment it errs. It runs before every test
  run. Dependency rules from AGENTS.md go in config and become enforced.
- **Captures that are cheap to look at.** 768 px screenshots, contact sheets
  of a motion over time, and MP4s of scenes and running suites.
- **Agent docs.** An AGENTS.md skeleton, CLAUDE.md/GEMINI.md pointers, and
  skills for writing tests, capturing media and debugging hangs, with the
  rule that tests assert mechanics, never balance.

## Layout

```
kit.py              entry point: python addons/godot_kit/kit.py <command>
cli/                the commands (Python 3.11+, standard library only)
harness/            test_suite.gd, the base of every suite
capture/            scene and test capturers, screenshot and contact-sheet helpers
runner_checks/      fixtures that prove the runners (hang, script error)
templates/          what `init` copies into a game (AGENTS.md, skills, test/ ...)
selftest/           the kit's own tests and a sample project
```

The whole folder holds a `.gdignore`: Godot never imports it, so nothing here
is exported with the game, and the kit adds no global classes. Suites extend
the harness by path, which works from ignored folders.

## Requirements

- Godot 4.5 or newer (the harness uses the `Logger` API).
- Python 3.11 or newer on PATH as `python`.
- The engine as `GODOT_BIN` (a path or a command on PATH) or `godot` on PATH.
  A Windows `.cmd` shim is unwrapped to the executable it launches, and a
  `*_console.exe` wrapper to the engine beside it.
- For `capture`: a display, a GPU renderer and `ffmpeg` on PATH.

## Adopting it in a game

The kit must live at `addons/godot_kit/` (suites and capture scenes use that
path). From the game's repository root:

```bash
git subtree add --prefix=addons/godot_kit <path-or-url-of-the-kit-repo> main --squash
python addons/godot_kit/kit.py init
```

`init` creates every missing file and never overwrites one: `AGENTS.md`,
`CLAUDE.md`, `GEMINI.md`, `.claude/skills/{write-test,capture-media,debug-test-hang}`,
`.claude/settings.json` with a hook that installs Godot in cloud sessions,
`godot_kit.toml`, the test folder (`.gdignore`, `lib/project_suite.gd`,
`lib/suite_template.gd`, `test_smoke.tscn`), `.scratch/`, and the lines the kit
needs in `.gitignore`. When the game already has an AGENTS.md, merge §1-§4 of
`templates/AGENTS.md` into it by hand.

Then:
1. Check `godot_kit.toml`: pin `[engine] version`, list `production_dirs`,
   add `physics_clock_dirs` and the dependency rules AGENTS.md states.
2. Write AGENTS.md §5 (the architecture map); the template says what works.
3. `python addons/godot_kit/kit.py lint`, then `... kit.py test`.

## Updating

```bash
git subtree pull --prefix=addons/godot_kit <path-or-url-of-the-kit-repo> main --squash
python addons/godot_kit/kit.py init
```

`init` adds templates that are new; files the game already has are listed as
kept, so compare them with `templates/` by hand. Never edit the kit inside a
game: change the kit repository and pull.

## Commands

Run from the game's project root (`--help` on any command shows every option):

| Command | What it does |
|---|---|
| `kit.py test [suite.tscn ...] [--fps N] [--verbose] [--no-import]` | lint, then each suite in its own headless Godot under a watchdog |
| `kit.py scratch script.gd [--timeout N] [--fps N] [--no-import] [--strict] [--follow-parent] [-- args]` | a throwaway `-s` script (`extends SceneTree`, work in `_initialize()`, `quit()`) |
| `kit.py lint` | the project lint, no Godot needed |
| `kit.py export PRESET OUTPUT [--mode release\|debug\|pack] [--timeout N] [--follow-parent]` | exports the project with any preset in its `export_presets.cfg`, under the watchdog, and checks the export really happened (see below) |
| `kit.py run-export game.exe [--timeout N] [--strict] [--follow-parent] [-- args]` | runs an exported game (its release or debug template, as shipped) headless under the watchdog; scratch's exit codes |
| `kit.py import [--verbose]` | a headless editor import: new assets, Godot's file/UID caches after moves outside the editor, the class cache (`test`, `scratch` and `capture` import new assets themselves) |
| `kit.py capture scene scene.tscn [--scene-camera] [--at S] [--sheet N] [--video] [--full-res] [-- args]` | screenshots, contact sheets, video; `--at S --output PATH` repeated takes several screenshots in one launch; arguments after `--` go to the scene (see below) |
| `kit.py capture test test/test_x.tscn` | an MP4 of a suite as it runs |
| `kit.py check-runners` | proves the runners time out, clean up, die with a killed kit, end with a killed caller (`--follow-parent`) and catch script errors |
| `kit.py leftovers [--needle TEXT] [--exe NAME] [--reap]` | lists headless Godot processes (and, with `--exe`, exported games of that name) still running (exit 1 if any, 3 if they could not be listed); kills them only with `--reap`, which needs a needle |
| `kit.py init [--dry-run]` | scaffolds the game files above |

Every command takes `--project` and `--config` (`leftovers` and `run-export`
need no project). Exit codes: 0 success, 1 failure, 2 configuration or engine
error, 124 timeout. `scratch` and `run-export` pass on the script's or game's
own `quit()` code instead:

| `scratch`, `run-export` exit | Means |
|---|---|
| the script's own | the script (or game) ran and called `quit(code)` |
| 2 | it never ran: no engine, a bad configuration, a script that cannot run with `-s`, a failed import, no such binary |
| 3 | `--strict`: Godot printed a script error, and the run was ended there |
| 124 | the watchdog killed the run at `--timeout` |

Keep a script's own codes clear of 2, 3 and 124.

- `--no-import` (and `[engine] auto_import = false`) skips the headless editor
  import that otherwise runs first when an asset or the class cache needs
  one: the project is used as it is, and one the editor never scanned keeps
  no `.godot` folder.
- `scratch --strict` ends the run at the first `SCRIPT ERROR`, `Parse Error`
  or `Compile Error` line. Godot only aborts the function that hit the error,
  so without it a run carries on after one, or idles until `--timeout` when
  that function was the one meant to call `quit()`. The run gets half a
  second more output (the error's `at:` location and backtrace), is killed,
  and exits 3.
- `scratch --follow-parent` ends the run and the kit as soon as the process
  that started the kit is gone, instead of at `--timeout`. Behind a Python
  launcher (`py.exe`, a venv's `python.exe`) that process is the launcher. It
  is opt-in: a kit started by a launcher that exits at once would end its own
  run.
- `export` runs `godot --export-<mode>`. A relative output path is relative
  to the project, and its folder is created. Godot can exit 0 from an export
  that failed or is broken (a broken autoload, an editor plugin that errs),
  so it fails (exit 1, reasons printed) when Godot exits non-zero, prints an
  export error or a script error, or leaves the output missing, empty or not
  rewritten (an older file from an earlier export never passes). Exit 2 means
  it never ran: no `export_presets.cfg` or no such preset (checked before
  Godot starts). `--mode pack` writes the `.pck`/`.zip` alone and needs no
  export templates.
  - An export runs the editor, which scans and imports the project itself
    (new assets, the class cache): there is no `--no-import`. Export from a
    copy when a project must stay unscanned, and export outside the project
    (or into a folder holding a `.gdignore`): an output left inside it is
    scanned and packed into the next export.
  - A parse error in a script nothing loads while exporting goes unseen: the
    export does not compile every script.
  - Godot 4.7 crashes (`0xC0000005`) as an editor run ends when the editor
    run before it on the machine was another engine version (4.7.1 after
    4.7.2, or back), after writing its output. The kit fails such an export
    ("Godot crashed"): export again. An import that crashes so is judged by
    what it left (assets imported, the class cache), and game runs (`test`,
    `scratch`) never crash so.
- `run-export` runs a binary a desktop export wrote, on its export template
  as a shipped game runs, not on the editor build: with `--headless`, the
  arguments after `--` as user arguments, in its own folder (where its
  `.pck` is; relative paths among the arguments resolve there, while the
  binary's own path is relative to the working directory), with scratch's
  protections and exit codes, and `--timeout` 60 s by default. Its first
  output line is the kit's `[run-export] <binary>`. A debug export's console
  wrapper (`game.console.exe`) is replaced by the game beside it. The game
  must quit by itself. A release template does not check GDScript at run
  time: an index out of bounds passes silently and a call on null crashes
  the process (run-export names the crash on stderr and passes its code
  on), so `--strict` sees run-time script errors only in a debug export.
- `capture --full-res` saves frames at the root viewport's own size,
  unscaled (screenshots are 768 px wide otherwise): with stretch mode
  `viewport` that is the project's base size, otherwise the window's.
- `capture scene` advances game time 1/60 s per frame. A screenshot is taken
  on frame F, the first whose game time, summed step by step, reaches its
  `--at` (never before frame 15: the scene settles first), and it shows the
  scene as F - 1 steps left it (the viewport holds the frame drawn before).
  Sums fall a hair short of round times (`--at 0.5` lands on frame 31, not
  30), so aim between frames: `--at` (F - 0.5) / 60 takes frame F, and the
  log names each screenshot's frame. Several `--at`, each with
  its own `--output` in the same order, take the same frames in one launch,
  with the same bytes as one launch per screenshot (the selftest compares
  them under Forward+ and Compatibility). The run exits 1 and names every
  screenshot that was not written.
- Every capture launch (screenshots, sheets, video) runs with
  `--disable-vsync`, so its frames never wait for the display: with V-Sync
  on, a sleeping monitor can slow Godot to a few frames a second (Godot's
  `--write-movie` does not turn V-Sync off), and captures time out. The
  selftest checks that every kind of capture runs with V-Sync off; it does
  not put the display to sleep. To see the slowdown itself, let the monitor
  sleep and time a capture launched without the flag. Only captures open a
  window: every other launch of the kit is `--headless` and has no V-Sync.

**What dies with what.** The watchdog kills the whole process tree at
`--timeout` on every platform. Beyond that:

| Killed from outside | Windows | Linux | macOS, WSL interop |
|---|---|---|---|
| the kit | the engine and everything it started (a job object closes with the kit) | the engine (`SIGKILL` when the kit dies), not processes it starts | nothing: the engine lives on |
| the kit's caller, kit still alive | with `--follow-parent`, the kit and its runs within a second; else they live until `--timeout` | the same (the kit checks its parent four times a second) | `--follow-parent` works on macOS; through WSL interop the engine may survive the kit |

`leftovers` finds what is left. The kit runs Godot with `--path .`, so the
project's path is not on its command line: tag a run with an argument after
`--` (`kit.py scratch probe.gd -- run=<id>`) and pass that tag as the needle
(`--needle=TEXT` when it starts with a dash). An export's command line holds
its output path: a needle naming the output folder finds it. An exported game
is not named Godot: `--exe game.exe` lists processes of that name too
(`kit.py leftovers --exe game.exe --needle run=<id>`, tagged after `--`). Kill only your own runs: other
sessions on the machine run headless Godot too. A listing that fails or does
not answer (PowerShell, `ps`) exits 3: what runs is then unknown, never
"none". `--reap` kills a process only while its pid still names the process
listed (the same start time; on Windows an open handle holds the pid for the
check and the kill), so a pid freed meanwhile and given to another session's
run is left alone. A Windows process reaped by the kit exits with 137.

**Without vendoring.** `scratch`, `export`, `run-export`, `import` and `leftovers` run any Godot
project from a kit kept elsewhere (`--project <dir>`, no `godot_kit.toml`
needed); `test`, `capture` and `check-runners` run the kit's own GDScript, so
they need it at `addons/godot_kit/`. A relative script path is relative to
the project, not the working directory.

**Staging scenes.** A game captures its own setups (a character playing one
animation, a scripted fight) as a scene that `capture scene` runs: arguments
after `--` are forwarded to it, after a `--scene-args` marker in
`OS.get_cmdline_user_args()` that the capturer stops reading at. The scene
reads its arguments there, builds its actors and its camera (run it with
`--scene-camera`), and leaves screenshots, sheets, video and quitting to the
capturer:

```bash
python addons/godot_kit/kit.py capture scene tools/capture/stage.tscn --scene-camera --at 0.5 -- --enemy=brute
```

## godot_kit.toml

Unknown keys and wrong types are errors.

| Key | Default | Meaning |
|---|---|---|
| `engine.version` | `""` | Pinned engine (`"4.7.1"` or `"4.7"`). With another version on PATH, the kit uses `Godot_v<version>-stable*` from the same folder, else stops. The check's `godot --version` is remembered per binary (path, size, modification time) in a per-user cache, so it launches once, not once per run. |
| `engine.auto_import` | `true` | Run a headless editor import before `test`, `scratch` and `capture` when needed; `false` never does (like `--no-import`). |
| `test.dir` | `"test"` | Suites are `<dir>/test_*.tscn`; `<dir>` should hold a `.gdignore`. |
| `test.timeout`, `test.fps` | `10`, `60` | Wall-clock seconds per run; fixed render rate. |
| `test.user_args` | `[]` | User arguments every suite run gets, e.g. `["--save-path=user://test_save.dat"]` so tests never touch the real save. |
| `scratch.timeout`, `scratch.fps` | `15`, `60` | The same for scratch scripts. |
| `export.timeout` | `300` | Seconds an export may take, its scan and import included. |
| `lint.production_dirs` | `[]` | Folders of game code (`"characters/"`); production rules only look there. |
| `lint.function_line_limit` | `40` | Longest production function. |
| `lint.test_function_line_limit` | `60` | Longest function in the test folder. |
| `lint.function_line_limits` | `{"tools/" = 80}` | Limits for other folders. |
| `lint.historical_docs` | `["docs/reviews/"]` | Docs allowed to name files that no longer exist. |
| `lint.harness_paths` | kit harness + `res://<test>/lib/project_suite.gd` | What a suite may extend. |
| `lint.assert_functions` | `["check_eq", "check_approx"]` | Assertions checked for tuned float literals. |
| `lint.allowed_load_suffixes` | `[".gdshader", ".gdshaderinc"]` | `res://` paths production code may name. |
| `lint.physics_clock_dirs` | `[]` | Gameplay folders whose timers must run on the physics clock. |
| `lint.forbidden_references` | `[]` | `[[lint.forbidden_references]]` tables: `dirs`, `names`, optional `reason`. |
| `lint.enable`, `lint.disable` | `[]` | Turn rules on or off by ID. |
| `capture.output_dir` | `"movies"` | Where captures land (git-ignored; `capture` adds a `.gdignore` so Godot never imports them). |
| `capture.hide_paths` | `[]` | Node paths hidden while capturing (`"/root/UI"`). |
| `capture.track_type` | `""` | Class `capture test` keeps in frame (`"Character"`). |
| `capture.screenshot_timeout`, `capture.video_timeout` | `25`, `90` | Watchdog budgets. |

## Lint rules

Every rule is on by default unless marked opt-in. There are no suppression
comments: fix the code, or change the configuration when the rule is wrong
for the game.

| ID | Flags |
|---|---|
| `uid-duplicate` | two files owning the same UID |
| `uid-noncanonical` | a UID Godot would never write (hand-written) |
| `uid-mismatch` | an `ext_resource` UID owned by a different file than its path |
| `hardcoded-load` | a `res://` path in production code |
| `absolute-path` | a machine-specific path in code, scenes, config or docs |
| `test-key-constant` | a `KEY_*` constant in a test (use action names) |
| `test-float-literal` | an assertion against a tuned-looking float literal |
| `test-stray-file` | a file in the test folder that is not a suite, `lib/` or `fixtures/` |
| `test-not-harness` | a suite that does not extend the harness |
| `compat-wording` | "alias", "legacy" or "backward compatible" in a production docstring |
| `missing-reference` | a Markdown doc naming a file that does not exist |
| `long-function` | a function longer than its folder's limit |
| `late-declaration` | a top-level `const` or `@export` after the first `func` |
| `export-undocumented` | an `@export` without a `##` docstring |
| `autoload-null-check` | `if Globals`, `x if Events else y`: autoloads always exist |
| `forbidden-reference` | a folder naming a class it must not depend on (configured) |
| `render-clock-timer` | `Timer.new()` without the physics callback, `create_timer()` without `process_in_physics`, a Timer node on the idle clock (in `physics_clock_dirs`) |
| `print-in-production` | `print()` in production code (opt-in) |

## Licence

MIT No Attribution ([LICENSE](LICENSE)): use, copy and ship it, in games and
tools, with or without the notice. That covers everything here: the code, the
docs, and the templates `init` copies into a game, which become the game's
own files.

## Developing the kit

```bash
python selftest/run_selftest.py            # every lint rule, then every command on a sample project
python selftest/run_selftest.py --capture  # also captures (needs a display, a GPU, ffmpeg)
```

Every check must pass before a change is done. Keep the kit generic: no game
names, classes or paths outside the templates' examples, and no
machine-specific paths. A new lint rule needs a positive and a negative case
in `selftest/run_selftest.py`, a reason in `cli/lint.py` `RULES` and a row
above; rule IDs are stable because games configure them by name. Every Godot
launch goes through `cli/godot_env.py`.
