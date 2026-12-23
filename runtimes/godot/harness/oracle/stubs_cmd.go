package main

// What the copied command code (ikemen_cmd.go) reaches outside itself, written for vibugen. Each stub and why it
// cannot change an output the harness compares is listed in runtimes/godot/README.md ("Stubs").

import "errors"

// Error: IKEMEN GO's error value. ReadCommandSymbols returns it for a malformed definition; the cases compile only
// well-formed ones and fail on any error.
func Error(s string) error { return errors.New(s) }

// LogMessage: where ApplyBackwardCompatibility logs its warnings (it prints them through appendToConsole too, which
// stubs_char.go has); nothing compared reads them.
func LogMessage(string, ...any) {}
