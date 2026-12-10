// vgrng predicts the values IKEMEN GO's random number generator gives a seed, and finds where in a run's
// stream of draws each traced value came from, so a run with another seed can be predicted before it is run.
//
//	vgrng -seed S -fit <values>                      which draw gave each value (first run)
//	vgrng -seed S -draws <draw list> -max N           the values those draws give another seed (prediction)
//
// A values file holds one integer per line; -fit prints, for each, the 1-based index of the first later draw
// whose RandI(0, max) equals it. The generator is ported from IKEMEN GO v1.0.0's common.go (Random, Rand),
// under IKEMEN GO's MIT licence: see compiler/cns/LICENCE-IKEMEN-GO.txt.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const iMax = int32(^uint32(0) >> 1)

type gen struct{ seed int32 }

// next is IKEMEN GO's Random: the minimal standard generator, by Schrage's method.
func (g *gen) next() int32 {
	w := g.seed / 127773
	g.seed = (g.seed-w*127773)*16807 - w*2836
	if g.seed <= 0 {
		b := int32(0)
		if g.seed == 0 {
			b = 1
		}
		g.seed += iMax - b
	}
	return g.seed
}

// randRange is IKEMEN GO's Rand(min, max) for min <= max, which RandI uses when the range fits.
func randRange(r, min, max int32) int32 {
	return min + r/(iMax/(max-min+1)+1)
}

func readInts(path string) ([]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []int
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		v, err := strconv.Atoi(strings.Fields(s)[0])
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

func main() {
	seed := flag.Int("seed", 0, "the seed the replay gives")
	max := flag.Int("max", 100, "the values are RandI(0, max)")
	fit := flag.String("fit", "", "values observed in a run: print the draw each came from")
	draws := flag.String("draws", "", "draw indices: print the value each gives this seed")
	flag.Parse()
	g := &gen{seed: int32(*seed)}
	switch {
	case *fit != "":
		vals, err := readInts(*fit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		i := 0
		for _, v := range vals {
			for {
				i++
				if i > 1000000 {
					fmt.Fprintln(os.Stderr, "no draw found for", v)
					os.Exit(1)
				}
				if int(randRange(g.next(), 0, int32(*max))) == v {
					break
				}
			}
			fmt.Println(i)
		}
	case *draws != "":
		idx, err := readInts(*draws)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		i, r := 0, int32(0)
		for _, want := range idx {
			for i < want {
				r = g.next()
				i++
			}
			fmt.Println(randRange(r, 0, int32(*max)))
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: vgrng -seed S (-fit values | -draws indices) [-max N]")
		os.Exit(2)
	}
}
