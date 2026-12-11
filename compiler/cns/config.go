package cns

import (
	_ "embed" // Support for go:embed resources
)

// Motif represents the top-level config structure.
type Config struct {
	Common struct {
		Cmd    map[string][]string `ini:"map:^(?i)Cmd[0-9]*$" lua:"Cmd" sync:"host"`
		States map[string][]string `ini:"map:^(?i)States[0-9]*$" lua:"States" sync:"host"`
	} `ini:"Common"`
	Config struct {
		PaletteMax int `ini:"PaletteMax" sync:"host"`
	} `ini:"Config"`
	Debug struct {
		ConsoleRows int `ini:"ConsoleRows"`
	} `ini:"Debug"`
}
