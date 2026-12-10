// What a trace cannot get through stock Lua, read straight from the headless engine (spike S2). vgObserve is
// registered as a Lua function; the tracer calls it once per tick when it exists, so stock traces are unchanged.

package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// Events since the last vgObserve call, in the order they happened. Filled by the two hooks patch.py adds.
var vgEvents []string

// vgSoundEvent is called first thing in Char.playSound.
func vgSoundEvent(c *Char, p *PlaySndParams) {
	vgEvents = append(vgEvents, fmt.Sprintf("snd %d %s%d,%d ch %d", c.id, p.ffx, p.group, p.number, p.channel))
}

// vgHitEvent is deferred at the top of Char.hitResultCheck: c's attack against getter, and its result.
func vgHitEvent(c, getter *Char, proj *Projectile, result int32) {
	if result == 0 {
		return
	}
	what, pid := "char", int32(-1)
	if proj != nil {
		what, pid = "proj", proj.id
	}
	vgEvents = append(vgEvents, fmt.Sprintf("hit %d %d %s %d result %d", c.id, getter.id, what, pid, result))
}

func vgF(v float32) string { return strconv.FormatFloat(float64(v), 'g', 9, 32) }

func vgMapI(m map[int32]int32) string {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%d=%d", k, m[int32(k)])
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func vgMapF(m map[int32]float32) string {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%d=%s", k, vgF(m[int32(k)]))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func vgPal(name string, p *PalFX) string {
	if p == nil {
		return name + " none"
	}
	return fmt.Sprintf("%s enable %v time %d color %s add %v mul %v", name, p.enable, p.time, vgF(p.color), p.add, p.mul)
}

// vgObserveLua writes, per tick:
//
//	G <generator state>
//	W <id> x <world x> y <world y> vars {...} fvars {...} sysvars {...} sysfvars {...}   per player and helper
//	J <playerno> <id> <owner id>                                                         per live projectile
//	X <playerno> <id> <owner id> anim <n>                                                per live explod
//	F all ... | F bg ...                                                                 global palette effects
//	Z <event>                                                                            sounds and hits this tick
func vgObserveLua(l *lua.LState) int {
	var sb strings.Builder
	fmt.Fprintf(&sb, "G %d\n", sys.randseed)
	for _, c := range sys.charList.creationOrder {
		if c == nil || c.csf(CSF_destroy) {
			continue
		}
		fmt.Fprintf(&sb, "W %d x %s y %s vars %s fvars %s sysvars %s sysfvars %s\n", c.id, vgF(c.pos[0]), vgF(c.pos[1]),
			vgMapI(c.cnsvar), vgMapF(c.cnsfvar), vgMapI(c.cnssysvar), vgMapF(c.cnssysfvar))
	}
	for pn := range sys.projs {
		for _, p := range sys.projs[pn] {
			fmt.Fprintf(&sb, "J %d %d %d\n", pn, p.id, p.ownerId)
		}
	}
	for pn := range sys.explods {
		for _, e := range sys.explods[pn] {
			fmt.Fprintf(&sb, "X %d %d %d anim %d\n", pn, e.id, e.ownerId, e.animNo)
		}
	}
	fmt.Fprintf(&sb, "F %s | %s\n", vgPal("all", sys.allPalFX), vgPal("bg", sys.bgPalFX))
	for _, e := range vgEvents {
		sb.WriteString("Z " + e + "\n")
	}
	vgEvents = vgEvents[:0]
	l.Push(lua.LString(sb.String()))
	return 1
}
