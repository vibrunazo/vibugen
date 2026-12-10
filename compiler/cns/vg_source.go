package main

// The source lines of a controller or a statedef. cut/patch.py (edit 3) makes IKEMEN GO's compiler call these: each
// key line of a [State] or [Statedef] section is recorded, and each parameter IKEMEN GO stores is recorded with the
// key whose reader stored it. A value the compiler stores itself, outside any reader, has no key.

type vgKeyLine struct {
	name, text string
	line       int
	kept       bool // false for a repeated key: IKEMEN GO keeps the first
	read       bool // a reader looked the key up (stateParam)
}

type vgParamSrc struct {
	id  byte
	key string
}

var (
	vgCurKey    string
	vgKeySink   *[]vgKeyLine
	vgParamSink *[]vgParamSrc
)

// vgSink names where the next section's key lines and stored parameters are recorded.
func vgSink(keys *[]vgKeyLine, params *[]vgParamSrc) {
	vgKeySink, vgParamSink = keys, params
}

// vgRecordKey is called by parseSection for each key line, before the section map takes it.
func vgRecordKey(is IniSection, name, data string, line int, isTrigger bool) {
	if vgKeySink == nil {
		return
	}
	_, dup := is[name]
	*vgKeySink = append(*vgKeySink, vgKeyLine{name: name, text: data, line: line, kept: isTrigger || !dup})
}

// vgReadKey is called by stateParam when it finds the key: the reader that follows stores under that key. It returns
// the key it replaces, for a reader inside another reader.
func vgReadKey(name string) string {
	if vgKeySink != nil {
		for i := range *vgKeySink {
			if k := &(*vgKeySink)[i]; k.name == name && k.kept {
				k.read = true
			}
		}
	}
	old := vgCurKey
	vgCurKey = name
	return old
}

// vgRecordParam is called by StateControllerBase.add for each parameter stored.
func vgRecordParam(id byte) {
	if vgParamSink != nil {
		*vgParamSink = append(*vgParamSink, vgParamSrc{id: id, key: vgCurKey})
	}
}
