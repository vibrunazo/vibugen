// What the copied explod code (ikemen_explod.go) reaches outside itself, as small as it can be, written for vibugen, and IKEMEN
// GO's types of those names with the fields it touches. A stub that only IKEMEN GO's own parameters reach panics.

package main

const vgExplodMax = 512 // Config.ExplodMax, as defaultConfig.ini sets it

// AnimFrame (anim.go 12-31): its ticks and its boxes, which only a projectile's animation has. An animation's sprite is not kept, so
// isBlank says no
type AnimFrame struct {
	Time         int32
	Clsn1, Clsn2 [][4]float32
}

type Rotation struct{ angle, xangle, yangle float32 }

type CustomShader struct{ name string }

// SpriteData (anim.go 1276-1303)
type SpriteData struct {
	anim                 *Animation
	pfx                  *PalFX
	pos, scl             [2]float32
	trans                TransType
	alpha                [2]int32
	layerno, priority    int32
	rot                  Rotation
	screen, undarken     bool
	facing               float32
	projection           int32
	fLength, xshear      float32
	window               [4]float32
	syncId, syncLayer    int32
	syncGroup, sortindex int
	under                bool
	vgOf                 *Explod
}

func newSpriteData() *SpriteData { return &SpriteData{} }

func (sd *SpriteData) isBlank() bool { return sd.scl[0] == 0 || sd.scl[1] == 0 || sd.anim == nil }

// Sprite: an animation has none here
type Sprite struct{}

// MaxAimgLength (char.go 12)
const MaxAimgLength = 60

// vgDrawn: what DrawList.draw last sorted, as places in the list
var vgDrawn []int

// vgAction is an action a case gives a character or the common ones, by its elements' ticks, with each one's Clsn1 and Clsn2 where the case
// is a projectile's
type vgAction struct {
	Times []int32
	Loop  int32
	Boxes [][2][][4]string `json:",omitempty"`
}

// getAnimSprite: the character's own action for no prefix or s, else a common one, new, with the scale animSpriteSetup (char.go
// 7395-7417) gives it; nil where there is none
func (c *Char) getAnimSprite(no int32, pn, _ int, ffx string, _ bool) *Animation {
	of := sys.vgCommon
	if ffx == "" || ffx == "s" {
		of = sys.vgActions[pn]
	}
	x, ok := of[no]
	if !ok {
		return nil
	}
	a := &Animation{newframe: true, loopstart: x.Loop, vgCommonFX: ffx != "" && ffx != "s"}
	for i, t := range x.Times {
		f := AnimFrame{Time: t}
		if x.Boxes != nil {
			f.Clsn1, f.Clsn2 = f32s4(x.Boxes[i][0]), f32s4(x.Boxes[i][1])
		}
		a.frames = append(a.frames, f)
	}
	a.vgTotals()
	a.start_scale = [2]float32{1, 1}
	if a.vgCommonFX {
		coordRatio := float32(int32(c.localcoord)) / 320
		a.start_scale = [2]float32{coordRatio, coordRatio}
	}
	return a
}

func (a *Animation) isCommonFX() bool { return a.vgCommonFX }

// getPalfx (char.go 9255-9270): a player has its own
func (c *Char) getPalfx() *PalFX {
	if c.palfx == nil {
		c.palfx = newPalFX()
	}
	return c.palfx
}

func (c *Char) forceRemapPal(*PalFX, [2]int32) {} // RemapPal is not ported, and an Explod's remappal is IKEMEN GO's own

func (s *System) shouldHideWithBars() bool { return false }

func (s *System) drawposXYfromZ([2]float32, float32, float32, float32) [2]float32 {
	panic("outside the cases' domain: z")
}

// vgPushed is the stack a trigger's copied line pushes its value on
type vgPushed struct{ i int32 }

func (p *vgPushed) PushI(i int32) { p.i = i }

// vgNoExplods: none, and the actions a case with no explods of its own has: each character's 0, and the common ones it names
func vgNoExplods(n int) {
	sys.explods, sys.cfg.Config.ExplodMax = make([][]*Explod, n), vgExplodMax
	sys.vgCommon = map[int32]vgAction{0: {Times: []int32{5}}, 2: {Times: []int32{5}}, 100: {Times: []int32{5}}}
	sys.vgActions = nil
	for i := 0; i < n; i++ {
		sys.vgActions = append(sys.vgActions, map[int32]vgAction{0: {Times: []int32{-1}}})
	}
}
