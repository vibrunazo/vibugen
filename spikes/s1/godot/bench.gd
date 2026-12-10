# Spike S1's cost benchmark, written for vibugen: the same operator evaluations through the machine port, the machine
# port with the copy of v2 a translated caller makes (Go passes v2 by value, and the operators write v1 through a
# pointer, so the translator's rule copies it), the hand port, and the hand port with Go's float32 and int32 emulation
# taken out (plain GDScript numbers), in ns each.
#
#   godot --headless --path spikes/s1/godot -s bench.gd
extends SceneTree

const S := preload("res://support.gd")
const M := preload("res://machine/ikemen.gd")
const V := preload("res://hand/values.gd")

const N := 200000
const ROUNDS := 5
const OPS := ["add", "sub", "mul", "div", "gt", "eq", "and", "bland", "neg", "abs"]


func _init() -> void:
	# the plain port: the hand port's source with the emulation removed
	var src := FileAccess.get_file_as_string("res://hand/values.gd")
	for pair in [["S.f32(", "("], ["S.i32_of(", "int("], ["S.i32(", "("], ["S.go_cos(", "cos("], ["S.go_sin(", "sin("],
			["S.GO_NAN", "NAN"]]:
		src = src.replace(pair[0], pair[1])
	var plain := GDScript.new()
	plain.source_code = src
	if plain.reload() != OK:
		push_error("the plain port does not compile")
		quit(1)
		return
	var P = plain
	# the cases: half floats, half ints, from a fixed seed
	var rng := RandomNumberGenerator.new()
	rng.seed = 20261211
	var ta := PackedInt32Array()
	var va := PackedFloat64Array()
	var tb := PackedInt32Array()
	var vb := PackedFloat64Array()
	for i in N:
		for k in 2:
			var t := 1 if rng.randi() % 2 == 0 else 2
			var v := S.f32(rng.randf_range(-1000, 1000)) if t == 1 else float(rng.randi_range(-1000, 1000))
			if k == 0:
				ta.append(t)
				va.append(v)
			else:
				tb.append(t)
				vb.append(v if v != 0 else 1.0)
	var ports := {
		"machine": {"new": func(t, v): return M.BytecodeValue_new(t, v), "ops": {"add": M.BytecodeExp_add,
			"sub": M.BytecodeExp_sub, "mul": M.BytecodeExp_mul, "div": M.BytecodeExp_div, "gt": M.BytecodeExp_gt,
			"eq": M.BytecodeExp_eq, "and": M.BytecodeExp_and, "bland": M.BytecodeExp_bland, "neg": M.BytecodeExp_neg,
			"abs": M.BytecodeExp_abs}, "recv": true},
		"machine+copy": {"new": func(t, v): return M.BytecodeValue_new(t, v), "ops": {"add": M.BytecodeExp_add,
			"sub": M.BytecodeExp_sub, "mul": M.BytecodeExp_mul, "div": M.BytecodeExp_div, "gt": M.BytecodeExp_gt,
			"eq": M.BytecodeExp_eq, "and": M.BytecodeExp_and, "bland": M.BytecodeExp_bland, "neg": M.BytecodeExp_neg,
			"abs": M.BytecodeExp_abs}, "recv": true, "copy": true},
		"hand": {"new": func(t, v): return V.BV.new(t, v), "ops": {"add": V.add, "sub": V.sub, "mul": V.mul,
			"div": V.div, "gt": V.gt, "eq": V.eq, "and": V.bit_and, "bland": V.bland, "neg": V.neg, "abs": V.abs_},
			"recv": false},
		"plain": {"new": func(t, v): return P.BV.new(t, v), "ops": {"add": P.add, "sub": P.sub, "mul": P.mul,
			"div": P.div, "gt": P.gt, "eq": P.eq, "and": P.bit_and, "bland": P.bland, "neg": P.neg, "abs": P.abs_},
			"recv": false},
	}
	var be := M.BytecodeExp.new()
	print("op       machine  +copy     hand    plain   (ns an evaluation, best of %d rounds of %d)" % [ROUNDS, N])
	var totals := {"machine": 0.0, "machine+copy": 0.0, "hand": 0.0, "plain": 0.0}
	for op in OPS:
		var line := "%-6s" % op
		for name in ["machine", "machine+copy", "hand", "plain"]:
			var port: Dictionary = ports[name]
			var v1 = port["new"].call(1, 0.0)
			var v2 = port["new"].call(1, 0.0)
			var f: Callable = port["ops"][op]
			var unary: bool = op == "neg" or op == "abs"
			var best := INF
			for r in ROUNDS:
				var t0 := Time.get_ticks_usec()
				for i in N:
					v1.vtype = ta[i]
					v1.value = va[i]
					v2.vtype = tb[i]
					v2.value = vb[i]
					if port.get("copy", false) and not unary:
						f.call(be, v1, M.BytecodeValue_copy(v2))
					elif port["recv"]:
						if unary:
							f.call(be, v1)
						else:
							f.call(be, v1, v2)
					elif unary:
						f.call(v1)
					else:
						f.call(v1, v2)
				best = minf(best, float(Time.get_ticks_usec() - t0))
			# the loop alone, setting the values without an operator
			var base := INF
			for r in ROUNDS:
				var t0 := Time.get_ticks_usec()
				for i in N:
					v1.vtype = ta[i]
					v1.value = va[i]
					v2.vtype = tb[i]
					v2.value = vb[i]
				base = minf(base, float(Time.get_ticks_usec() - t0))
			var ns := (best - base) * 1000.0 / N
			totals[name] += ns
			line += " %8.0f" % ns
		print(line)
	print("all    %8.0f %8.0f %8.0f %8.0f" % [totals["machine"], totals["machine+copy"], totals["hand"], totals["plain"]])
	print("machine / hand %.2f, machine+copy / hand %.2f, hand / plain %.2f, machine / plain %.2f" % [
		totals["machine"] / totals["hand"], totals["machine+copy"] / totals["hand"], totals["hand"] / totals["plain"],
		totals["machine"] / totals["plain"]])
	quit()
