package cns

// The character's constants, loaded as IKEMEN GO's Char.load loads them, and their place in the IR.
//
// vgLoadConstants is ported from IKEMEN GO v1.0.0's char.go (Char.load: the localcoord of [Info], the common constant
// files and the [Data], [Size], [Velocity], [Movement] and [Constants] sections of the cns file; it calls the engine's
// own Char.initConstants), under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt).

import (
	"strings"

	"vibugen/compiler/ir"
)

// vgLoadConstants loads the character's constants into c as Char.load does and returns its constants table, the one
// the compiler is given: the .def's localcoord ([Info]); the engine's defaults, scaled to it (Char.initConstants); the
// configuration's common constant files; then the first [Data], [Size], [Velocity] and [Movement] of the cns file, and
// its first [Constants].
func vgLoadConstants(def string, c *Char, e *vgEngine) (map[string]float32, error) {
	gi := c.gi()
	gi.localcoord = [2]int32{320, 240}
	gi.constants = make(map[string]float32)
	if str, err := LoadText(def); err == nil {
		lines, i := SplitAndTrim(str, "\n"), 0
		for i < len(lines) {
			if is, name, _ := ReadIniSection(lines, &i); name == "info" {
				is.ReadI32("localcoord", &gi.localcoord[0], &gi.localcoord[1])
				break
			}
		}
	}

	// Set constants to defaults
	c.initConstants()

	// Load common constants
	for _, v := range e.Const {
		v := v
		if err := LoadFile(&v, []string{def, sys.motif.Def, sys.fightScreen.def, "", "data/"}, "", func(filename string) error {
			str, err := LoadText(filename)
			if err != nil {
				return err
			}
			lines, i := SplitAndTrim(str, "\n"), 0
			is, _, _ := ReadIniSection(lines, &i)
			for key, value := range is {
				gi.constants[key] = float32(Atof(value))
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}

	vgConstFile, vgConstSecs = "", nil
	data, size, velocity, movement, constants := true, true, true, true, true
	cns := decodeShiftJIS(vgFiles(def)["cns"])
	if len(cns) == 0 {
		return gi.constants, nil
	}
	err := LoadFile(&cns, []string{def, "", "data/"}, "", func(filename string) error {
		str, err := LoadText(filename)
		if err != nil {
			return err
		}
		vgConstFile = filename
		lines, lnidx := SplitAndTrim(str, "\n"), 0
		langPrefix := e.Language + "."
		for lnidx < len(lines) {
			from := lnidx
			is, name, _ := ReadIniSection(lines, &lnidx)
			// a section's language prefix is dropped, as Char.load drops it
			baseName := name
			if strings.HasPrefix(name, langPrefix) {
				baseName = name[len(langPrefix):]
			}
			// the sections applied, recorded for the scope check
			switch first := map[string]bool{"data": data, "size": size, "velocity": velocity, "movement": movement,
				"constants": constants}; {
			case first[baseName]:
				read := map[string]bool{}
				for k := range vgConstKeys[baseName] {
					read[k] = true
				}
				h, keys := vgSectionLines(lines, from, lnidx, read)
				if baseName == "constants" {
					for i := range keys {
						keys[i].read = keys[i].kept
					}
				}
				vgConstSecs = append(vgConstSecs, vgConstSec{baseName, h + 1, keys})
			}
			switch baseName {
			case "data":
				if data {
					data = false
					is.ReadI32("life", &gi.data.life)
					c.lifeMax = gi.data.life
					is.ReadI32("power", &gi.data.power)
					c.powerMax = gi.data.power
					gi.data.dizzypoints = c.lifeMax
					is.ReadI32("dizzypoints", &gi.data.dizzypoints)
					c.dizzyPointsMax = gi.data.dizzypoints
					gi.data.guardpoints = c.lifeMax
					is.ReadI32("guardpoints", &gi.data.guardpoints)
					c.guardPointsMax = gi.data.guardpoints
					is.ReadI32("attack", &gi.data.attack)
					gi.attackBase = gi.data.attack
					is.ReadI32("defence", &gi.data.defence)
					gi.defenceBase = gi.data.defence
					is.ReadI32("fall.defence_up", &gi.data.fall.defence_up)
					gi.data.fall.defence_mul = (float32(gi.data.fall.defence_up) + 100) / 100
					is.ReadI32("liedown.time", &gi.data.liedown.time)
					is.ReadI32("airjuggle", &gi.data.airjuggle)
					is.ReadI32("sparkno", &gi.data.sparkno)
					is.ReadI32("guard.sparkno", &gi.data.guard.sparkno)
					is.ReadI32("hitsound.channel", &gi.data.hitsound_channel)
					is.ReadI32("guardsound.channel", &gi.data.guardsound_channel)
					is.ReadI32("ko.echo", &gi.data.ko.echo)
					var i32 int32
					if is.ReadI32("volume", &i32) {
						gi.data.volume = i32/2 + 256
					}
					if is.ReadI32("volumescale", &i32) {
						gi.data.volume = i32 * 64 / 25
					}
					if _, ok := is["intpersistindex"]; ok {
						gi.data.intpersistindex = 0
						is.ReadI32("intpersistindex", &gi.data.intpersistindex)
					}
					if _, ok := is["floatpersistindex"]; ok {
						gi.data.floatpersistindex = 0
						is.ReadI32("floatpersistindex", &gi.data.floatpersistindex)
					}
				}
			case "size":
				if size {
					size = false
					is.ReadF32("xscale", &c.size.xscale)
					is.ReadF32("yscale", &c.size.yscale)
					is.ReadF32("ground.front", &c.size.standbox[2])
					if is.ReadF32("ground.back", &c.size.standbox[0]) {
						c.size.standbox[0] *= -1
					}
					is.ReadF32("air.front", &c.size.airbox[2])
					if is.ReadF32("air.back", &c.size.airbox[0]) {
						c.size.airbox[0] *= -1
					}
					if is.ReadF32("height", &c.size.standbox[1]) {
						c.size.standbox[1] *= -1
					}
					c.size.standbox = [4]float32{c.size.standbox[0], c.size.standbox[1], c.size.standbox[2], c.size.standbox[3]}
					c.size.crouchbox = c.size.standbox
					c.size.airbox = [4]float32{c.size.airbox[0], c.size.standbox[1], c.size.airbox[2], c.size.standbox[3]}
					c.size.downbox = c.size.standbox
					is.ReadF32("stand.sizebox", &c.size.standbox[0], &c.size.standbox[1], &c.size.standbox[2], &c.size.standbox[3])
					is.ReadF32("crouch.sizebox", &c.size.crouchbox[0], &c.size.crouchbox[1], &c.size.crouchbox[2], &c.size.crouchbox[3])
					is.ReadF32("air.sizebox", &c.size.airbox[0], &c.size.airbox[1], &c.size.airbox[2], &c.size.airbox[3])
					is.ReadF32("down.sizebox", &c.size.downbox[0], &c.size.downbox[1], &c.size.downbox[2], &c.size.downbox[3])
					is.ReadF32("attack.dist", &c.size.attack.dist.width[0])
					is.ReadF32("attack.dist.width", &c.size.attack.dist.width[0], &c.size.attack.dist.width[1])
					is.ReadF32("attack.dist.height", &c.size.attack.dist.height[0], &c.size.attack.dist.height[1])
					is.ReadF32("attack.dist.depth", &c.size.attack.dist.depth[0], &c.size.attack.dist.depth[1])
					is.ReadF32("proj.attack.dist", &c.size.proj.attack.dist.width[0])
					is.ReadF32("proj.attack.dist.width", &c.size.proj.attack.dist.width[0], &c.size.proj.attack.dist.width[1])
					is.ReadF32("proj.attack.dist.height", &c.size.proj.attack.dist.height[0], &c.size.proj.attack.dist.height[1])
					is.ReadF32("proj.attack.dist.depth", &c.size.proj.attack.dist.depth[0], &c.size.proj.attack.dist.depth[1])
					is.ReadI32("proj.doscale", &c.size.proj.doscale)
					is.ReadF32("head.pos", &c.size.head.pos[0], &c.size.head.pos[1])
					is.ReadF32("mid.pos", &c.size.mid.pos[0], &c.size.mid.pos[1])
					is.ReadF32("shadowoffset", &c.size.shadowoffset)
					is.ReadF32("draw.offset", &c.size.draw.offset[0], &c.size.draw.offset[1])
					is.ReadF32("depth", &c.size.depth[0], &c.size.depth[1])
					is.ReadF32("attack.depth", &c.size.attack.depth[0], &c.size.attack.depth[1])
					is.ReadI32("weight", &c.size.weight)
					is.ReadF32("pushfactor", &c.size.pushfactor)
				}
			case "velocity":
				if velocity {
					velocity = false
					is.ReadF32("walk.fwd", &gi.velocity.walk.fwd)
					is.ReadF32("walk.back", &gi.velocity.walk.back)
					is.ReadF32("run.fwd", &gi.velocity.run.fwd[0], &gi.velocity.run.fwd[1])
					is.ReadF32("run.back", &gi.velocity.run.back[0], &gi.velocity.run.back[1])
					is.ReadF32("jump.neu", &gi.velocity.jump.neu[0], &gi.velocity.jump.neu[1])
					is.ReadF32("jump.back", &gi.velocity.jump.back)
					is.ReadF32("jump.fwd", &gi.velocity.jump.fwd)
					// Running and air jumps default to regular jump velocities
					gi.velocity.runjump.back[0] = gi.velocity.jump.back
					gi.velocity.runjump.back[1] = gi.velocity.jump.neu[1]
					gi.velocity.runjump.fwd[0] = gi.velocity.jump.fwd
					gi.velocity.runjump.fwd[1] = gi.velocity.jump.neu[1]
					gi.velocity.airjump.neu = gi.velocity.jump.neu
					gi.velocity.airjump.back = gi.velocity.jump.back
					gi.velocity.airjump.fwd = gi.velocity.jump.fwd
					is.ReadF32("runjump.back", &gi.velocity.runjump.back[0], &gi.velocity.runjump.back[1])
					is.ReadF32("runjump.fwd", &gi.velocity.runjump.fwd[0], &gi.velocity.runjump.fwd[1])
					is.ReadF32("airjump.neu", &gi.velocity.airjump.neu[0], &gi.velocity.airjump.neu[1])
					is.ReadF32("airjump.back", &gi.velocity.airjump.back)
					is.ReadF32("airjump.fwd", &gi.velocity.airjump.fwd)
					is.ReadF32("air.gethit.groundrecover", &gi.velocity.air.gethit.groundrecover[0], &gi.velocity.air.gethit.groundrecover[1])
					is.ReadF32("air.gethit.airrecover.mul", &gi.velocity.air.gethit.airrecover.mul[0], &gi.velocity.air.gethit.airrecover.mul[1])
					is.ReadF32("air.gethit.airrecover.add", &gi.velocity.air.gethit.airrecover.add[0], &gi.velocity.air.gethit.airrecover.add[1])
					is.ReadF32("air.gethit.airrecover.back", &gi.velocity.air.gethit.airrecover.back)
					is.ReadF32("air.gethit.airrecover.fwd", &gi.velocity.air.gethit.airrecover.fwd)
					is.ReadF32("air.gethit.airrecover.up", &gi.velocity.air.gethit.airrecover.up)
					is.ReadF32("air.gethit.airrecover.down", &gi.velocity.air.gethit.airrecover.down)
					is.ReadF32("air.gethit.ko.add", &gi.velocity.air.gethit.ko.add[0], &gi.velocity.air.gethit.ko.add[1])
					is.ReadF32("air.gethit.ko.ymin", &gi.velocity.air.gethit.ko.ymin)
					is.ReadF32("ground.gethit.ko.xmul", &gi.velocity.ground.gethit.ko.xmul)
					is.ReadF32("ground.gethit.ko.add", &gi.velocity.ground.gethit.ko.add[0], &gi.velocity.ground.gethit.ko.add[1])
					is.ReadF32("ground.gethit.ko.ymin", &gi.velocity.ground.gethit.ko.ymin)
					// Mugen accepts these but they are not documented; IKEMEN GO reads 3 values each, for the 3 axes
					is.ReadF32("walk.up", &gi.velocity.walk.up[0], &gi.velocity.walk.up[1], &gi.velocity.walk.up[2])
					is.ReadF32("walk.down", &gi.velocity.walk.down[0], &gi.velocity.walk.down[1], &gi.velocity.walk.down[2])
					is.ReadF32("run.up", &gi.velocity.run.up[0], &gi.velocity.run.up[1], &gi.velocity.run.up[2])
					is.ReadF32("run.down", &gi.velocity.run.down[0], &gi.velocity.run.down[1], &gi.velocity.run.down[2])
					is.ReadF32("jump.up", &gi.velocity.jump.up[0], &gi.velocity.jump.up[1], &gi.velocity.jump.up[2])
					is.ReadF32("jump.down", &gi.velocity.jump.down[0], &gi.velocity.jump.down[1], &gi.velocity.jump.down[2])
					is.ReadF32("runjump.up", &gi.velocity.runjump.up[0], &gi.velocity.runjump.up[1], &gi.velocity.runjump.up[2])
					is.ReadF32("runjump.down", &gi.velocity.runjump.down[0], &gi.velocity.runjump.down[1], &gi.velocity.runjump.down[2])
					is.ReadF32("airjump.up", &gi.velocity.airjump.up[0], &gi.velocity.airjump.up[1], &gi.velocity.airjump.up[2])
					is.ReadF32("airjump.down", &gi.velocity.airjump.down[0], &gi.velocity.airjump.down[1], &gi.velocity.airjump.down[2])
				}
			case "movement":
				if movement {
					movement = false
					is.ReadI32("airjump.num", &gi.movement.airjump.num)
					is.ReadF32("airjump.height", &gi.movement.airjump.height)
					is.ReadF32("yaccel", &gi.movement.yaccel)
					is.ReadF32("stand.friction", &gi.movement.stand.friction)
					is.ReadF32("stand.friction.threshold", &gi.movement.stand.friction_threshold)
					is.ReadF32("crouch.friction", &gi.movement.crouch.friction)
					is.ReadF32("crouch.friction.threshold", &gi.movement.crouch.friction_threshold)
					is.ReadF32("air.gethit.groundlevel", &gi.movement.air.gethit.groundlevel)
					is.ReadF32("air.gethit.groundrecover.ground.threshold", &gi.movement.air.gethit.groundrecover.ground.threshold)
					is.ReadF32("air.gethit.groundrecover.groundlevel", &gi.movement.air.gethit.groundrecover.groundlevel)
					is.ReadF32("air.gethit.airrecover.threshold", &gi.movement.air.gethit.airrecover.threshold)
					is.ReadF32("air.gethit.airrecover.yaccel", &gi.movement.air.gethit.airrecover.yaccel)
					is.ReadF32("air.gethit.trip.groundlevel", &gi.movement.air.gethit.trip.groundlevel)
					is.ReadF32("down.bounce.offset", &gi.movement.down.bounce.offset[0], &gi.movement.down.bounce.offset[1])
					is.ReadF32("down.bounce.yaccel", &gi.movement.down.bounce.yaccel)
					is.ReadF32("down.bounce.groundlevel", &gi.movement.down.bounce.groundlevel)
					is.ReadF32("down.friction.threshold", &gi.movement.down.friction_threshold)
					is.ReadF32("down.gethit.offset", &gi.movement.down.gethit.offset[0], &gi.movement.down.gethit.offset[1])
				}
			case "constants":
				if constants {
					constants = false
					for key, value := range is {
						gi.constants[key] = float32(Atof(value))
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return gi.constants, nil
}

// The sections vgLoadConstants applied, and the file they came from.
type vgConstSec struct {
	name string
	line int
	keys []vgKeyLine
}

var (
	vgConstFile string
	vgConstSecs []vgConstSec
)

// vgIRConstants gives the IR a loaded character's constants: each const() value by the run code's table
// (vgCharConsts), and the constants table the compiler was given.
func vgIRConstants(c *Char, table map[string]float32) *ir.Constants {
	out := &ir.Constants{Localcoord: c.gi().localcoord, Table: map[string]ir.F32{}}
	for _, cc := range vgCharConsts {
		v := cc.get(c)
		k := ir.Constant{Name: cc.name, Scaled: cc.scaled}
		if cc.kind == "int" {
			i := int32(v)
			k.Int = &i
		} else {
			f := ir.F32(v)
			k.Float = &f
		}
		out.Values = append(out.Values, k)
	}
	for k, v := range table {
		out.Table[k] = ir.F32(v)
	}
	out.File = vgConstFile
	for _, s := range vgConstSecs {
		cs := ir.ConstantSection{Name: s.name, Line: s.line}
		for _, k := range s.keys {
			cs.Source = append(cs.Source, ir.SourceLine{Key: k.name, Line: k.line, Text: ir.Text(k.text), Kept: k.kept, Read: k.read})
		}
		out.Sections = append(out.Sections, cs)
	}
	return out
}
