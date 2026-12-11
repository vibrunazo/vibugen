"""The edits made to IKEMEN GO's source before it is cut down. Each must match exactly once.

  patch.py <work>/src
"""
import io, os, re, sys

src = sys.argv[1]


def edit(name, fn):
    p = os.path.join(src, name)
    s = io.open(p, encoding='utf-8', newline='').read()
    t = fn(s)
    assert t != s, name
    io.open(p, 'w', encoding='utf-8', newline='').write(t)


def once(s, old, new):
    assert s.count(old) == 1, (old[:60], s.count(old))
    return s.replace(old, new)


def first(s, old, new):
    assert old in s, old[:60]
    return s.replace(old, new, 1)


def body(s, signature, new_body):
    """Replace the body of the function whose first line starts with `signature`."""
    a = s.index('\n' + signature) + 1
    b = s.index('\n}', a)
    head_end = s.index('{', a) + 1
    return s[:head_end] + '\n' + new_body + s[b:]


# 1. Every controller remembers the file and line of its [State ...] header.
# 3. ... and every key line of its section, and the key each stored parameter was read from (vg_source.go); a state
#    does the same for its [Statedef] section, and remembers the file and line of that header.
def bytecode_source(s):
    s = once(s, 'type StateBlock struct {\n',
             'type StateBlock struct {\n\tvgFile   string\n\tvgLine   int\n\tvgHeader string\n\tvgKeys   []vgKeyLine\n\tvgParams []vgParamSrc\n')
    s = once(s, 'type StateBytecode struct {\n',
             'type StateBytecode struct {\n\tvgFile      string\n\tvgLine      int\n\tvgHeader    string\n\tvgDefKeys   []vgKeyLine\n'
             '\tvgDefParams []vgParamSrc\n')
    s = once(s, 'func (scb *StateControllerBase) add(paramID byte, exp []BytecodeExp) {\n',
             'func (scb *StateControllerBase) add(paramID byte, exp []BytecodeExp) {\n\tvgRecordParam(paramID)\n')
    return s


def compiler_source(s):
    s = first(s, 'c.block = newStateBlock()\n',
              'c.block = newStateBlock()\n\t\t\tc.block.vgFile, c.block.vgLine = c.currentFile, c.i\n'
              '\t\t\tc.block.vgHeader = c.lines[c.i-1]\n'
              '\t\t\tvgSink(&c.block.vgKeys, &c.block.vgParams)\n')
    s = once(s, '\t\t// Parse the statedef properties\n\t\tis, err := c.parseSection(nil)\n',
             '\t\t// Parse the statedef properties\n\t\tvgDefLine := c.i\n\t\tvar vgDK []vgKeyLine\n'
             '\t\tvar vgDP []vgParamSrc\n\t\tvgSink(&vgDK, &vgDP)\n\t\tis, err := c.parseSection(nil)\n')
    s = once(s, '\t\tif err := c.stateDef(is, sbc); err != nil {\n\t\t\treturn errmes(err)\n\t\t}\n',
             '\t\tif err := c.stateDef(is, sbc); err != nil {\n\t\t\treturn errmes(err)\n\t\t}\n'
             '\t\tsbc.vgDefKeys, sbc.vgDefParams = vgDK, vgDP\n\t\tsbc.vgFile, sbc.vgLine = c.currentFile, vgDefLine\n'
             '\t\tsbc.vgHeader = c.lines[vgDefLine-1]\n'
             '\t\tvgSink(nil, nil)\n')
    s = once(s, '\t\t_, _, isTrigger := parseTriggerNumber(name)\n',
             '\t\t_, _, isTrigger := parseTriggerNumber(name)\n\t\tvgRecordKey(is, name, data, c.i+1, isTrigger)\n')
    s = once(s, '\tdata, ok := is[name]\n\tif ok {\n\t\tif err := f(data); err != nil {\n',
             '\tdata, ok := is[name]\n\tif ok {\n\t\tvgOld := vgReadKey(name)\n\t\terr := f(data)\n'
             '\t\tvgCurKey = vgOld\n\t\tif err != nil {\n')
    return s


# VarSet's var(n) = value syntax reads its key straight from the section, not through stateParam
def varset_source(s):
    s = once(s, '\t\tdata := is[name]\n\n\t\tsc.add(varSet_index, sc.beToExp(index))\n',
             '\t\tdata := is[name]\n\t\tvgOldKey := vgReadKey(name)\n\n\t\tsc.add(varSet_index, sc.beToExp(index))\n')
    s = once(s, '\t\tdelete(is, name)\n\t\thandled = true\n',
             '\t\tvgCurKey = vgOldKey\n\t\tdelete(is, name)\n\t\thandled = true\n')
    return s


# 4. A ZSS state file goes to vgZSS (vg_driver.go): refused, naming it, since the frontend takes CNS only, or, for a
#    character's stcommon, the CNS stand-in the run's overlay names. vgTakeZSS keeps the ZSS reader reachable, so it
#    stays in the cut.
def zss_refusal(s):
    return once(s, '\tif isZss {\n\t\treturn c.stateCompileZSS(states, filename, filetext, constants)\n\t}\n',
                '\tif isZss {\n\t\tif !vgTakeZSS {\n\t\t\treturn vgZSS(c, states, filename, negoverride, constants)\n\t\t}\n'
                '\t\treturn c.stateCompileZSS(states, filename, filetext, constants)\n\t}\n')


# 5. The compile of a character's stcommon file is marked, for vgZSS.
def stcommon_mark(s):
    return once(s, """	if len(stcommon) > 0 {
		if err := c.stateCompile(states, stcommon, []string{def, "", sys.motif.Def, "data/"},
			sys.cgi[pn].ikemenver[0] == 0 && sys.cgi[pn].ikemenver[1] == 0, constants); err != nil {
			return nil, err
		}
	}
""", """	if len(stcommon) > 0 {
		vgInStcommon = true
		err := c.stateCompile(states, stcommon, []string{def, "", sys.motif.Def, "data/"},
			sys.cgi[pn].ikemenver[0] == 0 && sys.cgi[pn].ikemenver[1] == 0, constants)
		vgInStcommon = false
		if err != nil {
			return nil, err
		}
	}
""")


# 6. Every command remembers its file, the line of its [Command] header and its key lines (vg_source.go). The compiler
#    joins the character's command file and the configuration's into one text before it reads the sections, so each
#    file's first line in that text is recorded, each section's place in it, and which section each command added to
#    the list came from. Each [Defaults] and [Remap] section is recorded the same way, with whether it is the one
#    applied (the first of each), for the scope check.
def command_source(s):
    s = once(s, '\t\t\tstr, err = LoadText(filename)\n', '\t\t\tstr, err = LoadText(filename)\n\t\t\tvgCmdText(filename, 0)\n')
    s = once(s, '\t\t\t\tstr += "\\n" + txt\n',
             '\t\t\t\tvgCmdText(filename, strings.Count(str, "\\n")+1)\n\t\t\t\tstr += "\\n" + txt\n')
    s = once(s, '\t\t// Read ini sections of command file\n\t\tis, name, _ := ReadIniSection(lines, &lnidx)\n',
             '\t\t// Read ini sections of command file\n\t\tvgFrom := lnidx\n\t\tis, name, _ := ReadIniSection(lines, &lnidx)\n')
    s = once(s, 'cmds = append(cmds, is)\n', 'cmds = append(cmds, is)\n\t\t\t\tvgCmdSection(lines, vgFrom, lnidx)\n')
    s = once(s, '\t\tcase "remap":\n\t\t\t// Read button remapping\n',
             '\t\tcase "remap":\n\t\t\tvgCmdSetting(lines, vgFrom, lnidx, "remap", remap)\n\t\t\t// Read button remapping\n')
    s = once(s, '\t\tcase "defaults":\n\t\t\t// Read default command parameters\n',
             '\t\tcase "defaults":\n\t\t\tvgCmdSetting(lines, vgFrom, lnidx, "defaults", defaults)\n\t\t\t// Read default command parameters\n')
    s = once(s, 'for _, is := range cmds {\n', 'for vgI, is := range cmds {\n')
    s = once(s, '\t\tc.cmdl.Add(*cm)\n', '\t\tc.cmdl.Add(*cm)\n\t\tvgCmdAdded(c.cmdl, cm.name, vgI)\n')
    return s


edit('bytecode.go', bytecode_source)
edit('compiler.go', compiler_source)
edit('compiler.go', zss_refusal)
edit('compiler.go', stcommon_mark)
edit('compiler.go', command_source)
edit('compiler_functions.go', varset_source)


# 2. Decoded sprite pixels stay on the sprite instead of going to a GPU texture.
def sprites(s):
    s = once(s, 'type Sprite struct {\n', 'type Sprite struct {\n\tvgPix   []byte\n\tvgDepth int32\n')
    s = body(s, 'func (s *Sprite) SetPxl(px []byte) {', '\ts.vgPix, s.vgDepth = px, 8')
    s = body(s, 'func (s *Sprite) SetRaw(data []byte, sprWidth int32, sprHeight int32, sprDepth int32) {',
             '\ts.vgPix, s.vgDepth = data, sprDepth')
    # a linked sprite shares the pixels of the sprite it points at
    s = once(s, '\tsys.mainThreadTask <- func() {\n\t\ts.Tex = src.Tex\n\t}\n',
             '\ts.vgPix, s.vgDepth = src.vgPix, src.vgDepth\n')
    # a palette stays data: Char.loadPalettes makes a GPU texture of each palette it loads
    s = body(s, 'func NewTextureFromPalette(pal []uint32) Texture {', '\treturn nil')
    return s


edit('image.go', sprites)
print('patched: StateBlock file and line, source lines, Sprite pixels, palette textures')
