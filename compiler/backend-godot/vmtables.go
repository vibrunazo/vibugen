//go:build go1.22

package godot

import (
	"fmt"
	"sort"
	"strings"

	"vibugen/compiler/cns"
)

// vmControllers name the parameter ids of the controllers the interpreter runs by the Go type that declares them:
// velSet is IKEMEN GO's "type velSet posSet", and reads posSet's, as posAdd, velAdd and velMul do; selfState reads
// changeState's, and changeAnim2 changeAnim's.
var vmControllers = []string{"stateDef", "varSet", "posSet", "changeState", "changeAnim", "ctrlSet", "turn", "gravity",
	"powerAdd", "powerSet", "posFreeze", "offset", "stateTypeSet", "assertSpecial", "varRandom", "playSnd", "screenBound",
	"playerPush", "sprPriority", "width", "varRangeSet", "lifeAdd", "lifeSet", "hitDef", "reversalDef", "hitBy", "hitOverride",
	"hitVelSet", "defenceMulSet", "hitFallVel", "hitFallDamage", "hitFallSet", "targetDrop",
	"targetBind", "targetState", "targetFacing", "targetLifeAdd", "targetPowerAdd", "pause", "superPause", "hitAdd",
	"explod", "projectile", "removeExplod", "makeDust", "palFX", "afterImage", "afterImageTime", "envShake",
	"helper", "destroySelf", "bindToParent", "attackMulSet", "displayToClipboard", "clearClipboard",
	"stopSnd", "sndPan", "forceFeedback", "moveHitReset", "attackDist", "gameMakeAnim", "targetVelSet", "bindToTarget",
	"modifyExplod", "angleSet", "angleAdd", "angleDraw", "trans", "envColor"}

// VMTables writes runtimes/godot/vibugen_runtime/vm/opcodes.gd: IKEMEN GO's opcode values and the parameter ids of the
// controllers the interpreter runs, from the cut compiler's own tables (cns.Opcodes, cns.ParamIDs).
func VMTables() []byte {
	var b strings.Builder
	b.WriteString("# IKEMEN GO's opcode values and the parameter ids of the controllers the interpreter runs, written by\n")
	b.WriteString("# compiler/backend-godot (VMTables) from the cut compiler's tables. Do not edit: TestVMTables checks it. The\n")
	b.WriteString("# names and values are IKEMEN GO's (bytecode.go), spelt as IKEMEN GO spells them, case included (inputtime_B\n")
	b.WriteString("# and inputtime_b differ), under its MIT licence (LICENCE-IKEMEN-GO.txt, at the top of vibugen_runtime).\n")
	ops := cns.Opcodes()
	var fams []string
	for f := range ops {
		fams = append(fams, f)
	}
	sort.Strings(fams)
	for _, f := range fams {
		var vals []int
		for v := range ops[f] {
			vals = append(vals, int(v))
		}
		sort.Ints(vals)
		if f != "" {
			fmt.Fprintf(&b, "\n# The %s family: the byte after OC_%s_.\n", f, f)
		} else {
			b.WriteString("\n# The top level.\n")
		}
		for _, v := range vals {
			fmt.Fprintf(&b, "const OC_%s := %d\n", ops[f][byte(v)], v)
		}
	}
	for _, t := range vmControllers {
		ids := cns.ParamIDs(t)
		var names []string
		for n := range ids {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintf(&b, "\n# %s's parameters.\n", t)
		for _, n := range names {
			fmt.Fprintf(&b, "const %s_%s := %d\n", t, n, ids[n])
		}
	}
	return []byte(b.String())
}
