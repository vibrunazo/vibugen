// What a change of state needs beside the copied code (ikemen_state.go), written for vibugen; the constant is IKEMEN
// GO's, at the line named, under IKEMEN GO's MIT licence (LICENCE-IKEMEN-GO.txt, beside this file). A state here is
// what the change itself reads: whose it is and its controllers' persistence. Its types and its Statedef are read by
// stateChange2 and init, which no case reaches: every case runs outside the states' own code (minus not 0), where a
// change waits for the character's next turn. The trace tests run those.

package main

// bytecode.go 15
const MaxLoop = 2500

// StateBytecode: the fields the copied code reads or writes (bytecode.go 15504-15513)
type StateBytecode struct {
	stateType StateType
	moveType  MoveType
	physics   StateType
	playerNo  int
	block     StateBlock
	ctrlsps   []int32
}

// StateBlock: the same (bytecode.go 4551-4569)
type StateBlock struct {
	persistent, persistentIndex, ignorehitpause int32
	ctrls                                       []StateController
}

type StateController interface{}

func (sb *StateBytecode) run(*Char) bool { panic("outside the cases' domain: a state's code") }
func (c *Char) stateChange2() bool       { panic("outside the cases' domain: a state's code") }

// roundState: every case is in the fight; changeStateEx reads it for a character that turns first, in its own code
func (s *System) roundState() int32 { return 2 }

// stateOwner: char.go 4894-4897, in the kinds whose cases say who runs whose states; in the others every character
// runs its own
func (c *Char) stateOwner() *Char {
	if sys.vgOwners {
		return sys.chars[c.ss.sb.playerNo][0]
	}
	return c
}
