# The benchmark of plan 7.2 (docs/benchmark.md), written for vibugen, on the editor build: TraceLib.bench's run of a
# character's players from a seed in an oracle trace, its one line printed (BENCH ticks=... usec=... traced=...
# warm=... hash=..., or BENCH void: <why>), and exit 0, or 1 when the run is void. The export bench's main scene
# (harness/bench_main.gd) runs the same in an exported build.
#
#   python runtimes/godot/addons/godot_kit/kit.py scratch harness/bench.gd --project <project> \
#     --config runtimes/godot/godot_kit.toml --no-import --strict --fps 0 \
#     -- <oracle trace> <character> <seed tick> <last tick> <out> <warm ticks> <timed ticks> <stage.json> [vm]
extends SceneTree

const TraceLib = preload("res://harness/trace_lib.gd")


func _initialize() -> void:
	var a := OS.get_cmdline_user_args()
	var line := TraceLib.bench(a[0], a[1], int(a[2]), int(a[3]), a[4], int(a[5]), int(a[6]), a[7], "vm" in a.slice(8))
	print(line)
	quit(0 if line.begins_with("BENCH ticks=") else 1)
