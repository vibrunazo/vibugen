package main

import (
	_ "embed" // Support for go:embed resources
)

// Motif parsing flow:
// 1. A Motif struct is created, all maps are initialized and `default` struct tags
//    are applied via applyDefaultsToValue, so every field has a well-defined base.
// 2. Two INI files are loaded: resources/defaultMotif.ini (defaults) and the
//    user motif .def. defaultOnlyIni holds only the embedded defaults, userIniFile
//    holds only user values, and iniFile is a merged view used for saving/lookup.
// 3. Values from defaultOnlyIni are assigned first, then values from userIniFile
//    overwrite them. INI section/key names are mapped to struct fields using `ini`
//    tags (including maps, pattern maps and flattening). Map fields can also opt
//    into "key-first" access using `keyfirst:"true"`, allowing "<key>.<field>"
//    to be treated as "<field>.<key>". After that, additional passes (custom
//    defaults, inheritance, localcoord fixes, font resolution, PopulateDataPointers,
//    etc.) adjust the final runtime data.

type Motif struct {
	Def string `ini:"def"`
}

// applyMenuUseLocalcoord forces menu-related localcoord keys to inherit motif localcoord
// when menu.uselocalcoord is enabled in a section.
