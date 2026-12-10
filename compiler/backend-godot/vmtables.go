package godot

import (
	"fmt"
	"sort"
	"strings"

	"vibugen/compiler/cns"
)

// vmControllers are the controllers the interpreter runs, by IKEMEN GO's Go type: their parameter ids go into the
// table.
var vmControllers = []string{"stateDef", "varSet", "velSet", "changeState"}

// VMTables writes runtimes/godot/vibugen_runtime/vm/opcodes.gd: IKEMEN GO's opcode values and the parameter ids of the
// controllers the interpreter runs, from the cut compiler's own tables (cns.Opcodes, cns.ParamIDs).
func VMTables() []byte {
	var b strings.Builder
	b.WriteString("# IKEMEN GO's opcode values and the parameter ids of the controllers the interpreter runs, written by\n")
	b.WriteString("# compiler/backend-godot (VMTables) from the cut compiler's tables. Do not edit: TestVMTables checks it. The\n")
	b.WriteString("# names and values are IKEMEN GO's (bytecode.go), under its MIT licence (LICENCE-IKEMEN-GO.txt, at the top of\n")
	b.WriteString("# vibugen_runtime).\n")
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
		prefix := "OC_"
		if f != "" {
			prefix = "OC_" + strings.ToUpper(f) + "_"
			fmt.Fprintf(&b, "\n# The %s family: the byte after OC_%s_.\n", f, strings.ToUpper(f))
		} else {
			b.WriteString("\n# The top level.\n")
		}
		for _, v := range vals {
			name := strings.ToUpper(ops[f][byte(v)])
			if f != "" {
				name = strings.TrimPrefix(name, strings.ToUpper(f)+"_")
			}
			fmt.Fprintf(&b, "const %s%s := %d\n", prefix, name, v)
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
			fmt.Fprintf(&b, "const %s_%s := %d\n", strings.ToUpper(t), strings.ToUpper(n), ids[n])
		}
	}
	return []byte(b.String())
}
