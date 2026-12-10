package main

import (
	"fmt"
)

// Returns char status as a string for debugging
func (cs Char) String() string {
	// Save button states if char has keyctrl
	inputBufStr := "none"
	if cs.keyctrl[0] && len(cs.cmd) > 0 && cs.cmd[0].Buffer != nil {
		ib := cs.cmd[0].Buffer
		inputBufStr = fmt.Sprintf(
			"U:%d D:%d L:%d R:%d B:%d F:%d N:%d a:%d b:%d c:%d x:%d y:%d z:%d s:%d d:%d w:%d m:%d",
			ib.Ub, ib.Db, ib.Lb, ib.Rb, ib.Bb, ib.Fb, ib.Nb,
			ib.ab, ib.bb, ib.cb, ib.xb, ib.yb, ib.zb,
			ib.sb, ib.db, ib.wb, ib.mb,
		)
	}

	str := fmt.Sprintf(`Char %s
	Controller          :%d
	PlayerNo            :%d
	HelperIndex         :%d
	Life                :%d
	RedLife             :%d
	DizzyPoints         :%d
	GuardPoints         :%d
	Power               :%d
	Localcoord          :%f
	Localscl            :%f
	Pos                 :%v
	Vel                 :%v
	Facing              :%f
	Id                  :%d
	HelperId            :%d
	ParentId            :%d
	StateNo             :%d
	StateTime           :%d
	AnimNo              :%d
	Mctime              :%d
	Targets             :%v
	Preserve            :%t
	MapsActive          :%d
	CnsVar              :%v
	CnsFvar             :%v
	InputBuffer         :%s`,
		cs.name, cs.controller, cs.playerNo, cs.helperIndex,
		cs.life, cs.redLife, cs.dizzyPoints, cs.guardPoints, cs.power,
		cs.localcoord, cs.localscl,
		cs.pos, cs.vel, cs.facing,
		cs.id, cs.helperId, cs.parentId,
		cs.ss.no, cs.ss.time, cs.animNo, // Move/Statetype would require interpreting the flags so they're not worth it
		cs.mctime, cs.targets,
		cs.preserve,
		len(cs.mapArray), cs.cnsvar, cs.cnsfvar, inputBufStr) // Dumping entire map is too verbose so we'll just log how many are active

	return str
}
