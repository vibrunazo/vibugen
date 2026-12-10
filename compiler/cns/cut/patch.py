"""The three edits made to IKEMEN GO's source before it is cut down. Each must match exactly once.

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
edit('bytecode.go', lambda s: once(s, 'type StateBlock struct {\n',
                                   'type StateBlock struct {\n\tvgFile string\n\tvgLine int\n'))
edit('compiler.go', lambda s: first(s, 'c.block = newStateBlock()\n',
                                    'c.block = newStateBlock()\n\t\t\tc.block.vgFile, c.block.vgLine = c.currentFile, c.i\n'))


# 2. Decoded sprite pixels stay on the sprite instead of going to a GPU texture.
def sprites(s):
    s = once(s, 'type Sprite struct {\n', 'type Sprite struct {\n\tvgPix   []byte\n\tvgDepth int32\n')
    s = body(s, 'func (s *Sprite) SetPxl(px []byte) {', '\ts.vgPix, s.vgDepth = px, 8')
    s = body(s, 'func (s *Sprite) SetRaw(data []byte, sprWidth int32, sprHeight int32, sprDepth int32) {',
             '\ts.vgPix, s.vgDepth = data, sprDepth')
    # a linked sprite shares the pixels of the sprite it points at
    s = once(s, '\tsys.mainThreadTask <- func() {\n\t\ts.Tex = src.Tex\n\t}\n',
             '\ts.vgPix, s.vgDepth = src.vgPix, src.vgDepth\n')
    return s


edit('image.go', sprites)
print('patched: StateBlock file and line, Sprite pixels')
