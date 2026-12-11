//go:build go1.22

package godot

// unportedStop is one of the runtime's kind-1 stops, as unported_table.go lists them.
type unportedStop struct {
	id, file, fn, what string
	arms               []string
}
