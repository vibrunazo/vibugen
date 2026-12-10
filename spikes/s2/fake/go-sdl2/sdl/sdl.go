// Package sdl stands in for go-sdl2 in spike S2's headless IKEMEN GO, which has no window and no input device.
// It declares only the names the cut still uses; the key values are SDL2's, so they stay distinct.
package sdl

type Keycode int32

type Keymod uint16

type GameControllerButton int

type Window struct{}

const (
	K_UNKNOWN    Keycode = 0
	K_RETURN     Keycode = 13
	K_ESCAPE     Keycode = 27
	K_F5         Keycode = 0x4000003e
	K_F12        Keycode = 0x40000045
	K_SCROLLLOCK Keycode = 0x40000047
	K_PAUSE      Keycode = 0x40000048
	K_INSERT     Keycode = 0x40000049
)
