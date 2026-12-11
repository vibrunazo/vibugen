// fakeengine stands in for IKEMEN GO in tests of oracle/run.sh itself (tests/run-sh-shots.sh), written for vibugen:
// it writes a one-tick trace to the file -vgtrace names, and one screenshot for each tick -vgshot lists, as IKEMEN
// GO numbers them (<title>000.png, 001, ...) in the working folder, less as many as VG_FAKE_LOSE says, to stand for
// shots IKEMEN GO lost. It runs no match.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"
)

func main() {
	var trace, shots string
	for i, a := range os.Args {
		if i+1 < len(os.Args) {
			switch a {
			case "-vgtrace":
				trace = os.Args[i+1]
			case "-vgshot":
				shots = os.Args[i+1]
			}
		}
	}
	if trace == "" {
		fmt.Fprintln(os.Stderr, "fakeengine: no -vgtrace")
		os.Exit(2)
	}
	if err := os.WriteFile(trace, []byte("# fakeengine\nT 0 2 0 1 1 -0 0\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := 0
	if shots != "" {
		n = len(strings.Split(shots, ","))
	}
	lose, _ := strconv.Atoi(os.Getenv("VG_FAKE_LOSE"))
	for k := 0; k < n-lose; k++ {
		f, err := os.Create(fmt.Sprintf("Ikemen_GO%03d.png", k))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		png.Encode(f, image.NewGray(image.Rect(0, 0, 1, 1)))
		f.Close()
	}
}
