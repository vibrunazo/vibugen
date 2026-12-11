package main

// Written for vibugen.

import "fmt"

// keyCodes prints, for each key symbol given, the code IKEMEN GO's own parser gives a command of that one key
// (Command.ReadCommandSymbols): "<symbol> <code>" a line, or "<symbol> none". The compiler's tests compare these with
// the codes the backend writes into a character's command data (TestCommandKeyCodes).
func keyCodes(symbols []string) {
	for _, s := range symbols {
		c := newCommand()
		if err := c.ReadCommandSymbols(s, NewCommandKeyRemap()); err != nil || len(c.steps) != 1 ||
			len(c.steps[0].keys) != 1 {
			fmt.Printf("%s none\n", s)
			continue
		}
		fmt.Printf("%s %d\n", s, c.steps[0].keys[0].key)
	}
}
