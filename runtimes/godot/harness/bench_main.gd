# The export bench's main scene, written for vibugen: TraceLib.bench (harness/trace_lib.gd) in an exported build, as
# harness/bench.gd runs it on the editor build (docs/benchmark.md). Its arguments are bench.gd's: after -- on a
# desktop export's command line, and on the web in the page's query, ?args=<the same, joined by commas>. It prints
# the BENCH line; on the web it also posts it to the page that framed it, and on the desktop it quits with 0, or 1
# when the run is void. With the one argument unported, it calls Unported.reached instead and prints what is left of it,
# to see what a branch not ported does in an exported build.
extends Node

const TraceLib = preload("res://harness/trace_lib.gd")
const Unported = preload("res://vibugen_runtime/core/unported.gd")


func _ready() -> void:
	var a := OS.get_cmdline_user_args()
	if OS.has_feature("web"):
		var q = JavaScriptBridge.eval("new URLSearchParams(window.location.search).get('args') || ''")
		a = PackedStringArray(str(q).split(","))
	if a.size() == 1 and a[0] == "unported":
		Unported.reached("a branch not ported, called by bench_main.gd")
		print("UNPORTED reason=%s" % Unported.reason)
		get_tree().quit(0)
		return
	var line := TraceLib.bench(a[0], a[1], int(a[2]), int(a[3]), a[4], int(a[5]), int(a[6]), "vm" in a.slice(7))
	print(line)
	if OS.has_feature("web"):
		JavaScriptBridge.eval("window.parent.postMessage(%s, '*')" % JSON.stringify(line))
	get_tree().quit(0 if line.begins_with("BENCH ticks=") else 1)
