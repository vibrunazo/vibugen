package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/gopxl/beep/v2"

	"github.com/gopxl/beep/v2/wav"
)

// ------------------------------------------------------------------
// Normalizer

// ------------------------------------------------------------------
// Loop Streamer

// ------------------------------------------------------------------
// Bgm

// ------------------------------------------------------------------
// Sound

type Sound struct {
	wavData []byte
	format  beep.Format
	length  int
}

func readSound(f io.ReadSeekCloser, size uint32) (*Sound, error) {
	if size < 128 {
		return nil, fmt.Errorf("wav size is too small")
	}
	wavData := make([]byte, size)
	if _, err := f.Read(wavData); err != nil {
		return nil, err
	}
	// Decode the sound at least once, so that we know the format is OK
	s, wavfmt, err := wav.Decode(bytes.NewReader(wavData))
	if err != nil {
		return nil, err
	}
	// Check if the file can be fully played
	// Run a decode test and catch any panics.
	var recovered interface{}
	func() {
		defer func() {
			// Catch any panic that occurs inside this anonymous function.
			if r := recover(); r != nil {
				recovered = r
			}
		}()

		// Try streaming until the end of the file.
		var samples [512][2]float64
		for {
			n, ok := s.Stream(samples[:])
			if n == 0 || !ok {
				// When the end is reached normally.
				if s.Err() == nil && s.Position() >= s.Len() {
					break
				}
				// Other errors.
				if s.Err() != nil {
					// Errors not caught by recover() are stored here.
					recovered = s.Err()
				}
				break
			}
		}
	}()
	// If a panic was caught.
	if recovered != nil {
		return nil, nil // If sound wasn't able to be fully played, we disable it to avoid engine freezing
	}
	return &Sound{wavData, wavfmt, s.Len()}, nil
}

// ------------------------------------------------------------------
// Snd

type Snd struct {
	table     map[[2]int32]*Sound
	ver, ver2 uint16
	filename  string
}

func newSnd() *Snd {
	return &Snd{table: make(map[[2]int32]*Sound)}
}

// Try to reuse a sound file if it's already loaded somewhere else
// This doesn't impact loading times as much as SFF, but it saves memory without any work
func findActiveSnd(filename string) *Snd {
	// Check characters
	for i := range sys.cgi {
		if sys.cgi[i].snd != nil && sys.cgi[i].snd.filename == filename {
			return sys.cgi[i].snd
		}
	}

	// Check common FX
	for _, ffx := range sys.ffx {
		if ffx != nil && ffx.snd != nil && ffx.snd.filename == filename {
			return ffx.snd
		}
	}

	return nil
}

func LoadSnd(filename string) (*Snd, error) {
	if s := findActiveSnd(filename); s != nil {
		return s, nil
	}

	s, err := LoadSndFiltered(filename, func(gn [2]int32) bool { return gn[0] >= 0 && gn[1] >= 0 }, 0)
	if err != nil {
		return nil, Error(fmt.Sprintf("LoadSnd failed: %v\n%v", filename, err))
	}

	s.filename = filename
	return s, nil
}

// Parse a .snd file and return an Snd structure with its contents
// The "keepItem" function allows to filter out unwanted waves.
// If max > 0, the function returns immediately when a matching entry is found. It also gives up after "max" non-matching entries.
func LoadSndFiltered(filename string, keepItem func([2]int32) bool, max uint32) (*Snd, error) {
	s := newSnd()
	f, err := OpenFile(filename)
	if err != nil {
		return nil, err
	}
	defer func() { chk(f.Close()) }()
	buf := make([]byte, 12)
	var n int
	if n, err = f.Read(buf); err != nil {
		return nil, err
	}
	if string(buf[:n]) != "ElecbyteSnd\x00" {
		return nil, Error("Unrecognized SND file, invalid header")
	}
	read := func(x interface{}) error {
		return binary.Read(f, binary.LittleEndian, x)
	}
	if err := read(&s.ver); err != nil {
		return nil, err
	}
	if err := read(&s.ver2); err != nil {
		return nil, err
	}
	var numberOfSounds uint32
	if err := read(&numberOfSounds); err != nil {
		return nil, err
	}
	var subHeaderOffset uint32
	if err := read(&subHeaderOffset); err != nil {
		return nil, err
	}
	loops := numberOfSounds
	if max > 0 && max < numberOfSounds {
		loops = max
	}
	for i := uint32(0); i < loops; i++ {
		f.Seek(int64(subHeaderOffset), 0)
		var nextSubHeaderOffset uint32
		if err := read(&nextSubHeaderOffset); err != nil {
			return nil, err
		}
		var subFileLength uint32
		if err := read(&subFileLength); err != nil {
			return nil, err
		}
		var num [2]int32
		if err := read(&num); err != nil {
			return nil, err
		}
		if keepItem(num) {
			_, exists := s.table[num]
			if exists {
				LogMessage("WARNING: Duplicate sound key in %v: %v,%v (index %v ignored)", filename, num[0], num[1], i)
			} else {
				tmp, err := readSound(f, subFileLength)
				if err != nil {
					LogMessage("Sound %v,%v in %v can't be read: %v", num[0], num[1], filename, err)
					if max > 0 {
						return nil, err
					}
				} else {
					// Sound is corrupted and can't be played, so we export a warning message to the console
					if tmp == nil {
						sys.appendToConsole(fmt.Sprintf("WARNING: %v sound %v,%v is corrupted and can't be played, so it was disabled", filename, num[0], num[1]))
					}
					s.table[num] = tmp
					if max > 0 {
						break
					}
				}
			}
		}
		subHeaderOffset = nextSubHeaderOffset
	}
	return s, nil
}

// ------------------------------------------------------------------
// SoundEffect (handles volume and panning)

// ------------------------------------------------------------------
// SoundChannel

// ------------------------------------------------------------------
// SoundChannels (collection of prioritised sound channels)

/*
func newSoundChannels(size int32) *SoundChannels {
	s := &SoundChannels{}
	s.SetSize(size)
	return s
}
*/

/*
// This is just a simplified Request(), so we will call that one instead
func (s *SoundChannels) reserveChannel() *SoundChannel {
	for i := range s.channels {
		if !s.channels[i].IsPlaying() {
			return &s.channels[i]
		}
	}
	return nil
}
*/
