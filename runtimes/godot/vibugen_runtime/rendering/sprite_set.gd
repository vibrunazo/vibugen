# A character's sprites and the palettes a match draws them with, as the baker writes them
# (chars/<name>/data/sprites.tres, from IKEMEN GO's own decode: compiler/assets, compiler/backend-godot/assets.go).
# Written for vibugen.
class_name VibugenSpriteSet
extends Resource

const KIND_INDEXED := 0 # palette indices in an atlas
const KIND_EMPTY := 1 # no pixels: nothing to draw
const KIND_TRUE_COLOUR := 2 # not baked yet: drawing one is a stop by name
const KIND_OWN_PALETTE := 3 # indices with a palette of the sprite's own, not the list's: not baked, a stop by name

## The atlases: 8-bit greyscale, a texel's red its palette index over 255, each sprite inside a 1-texel gutter that
## repeats its edge.
@export var atlases: Array[Texture2D] = []
## The palettes, one a row, 256 texels wide, RGBA; a row past its palette's length is transparent black.
@export var palette_bank: Texture2D

## Each sprite, in group, then number, order: its group and number, kind, atlas, rectangle in it (x, y, width, height,
## inside the gutter), axis (x, y) and palette (a row of the bank, through palette_map).
@export var groups := PackedInt32Array()
@export var numbers := PackedInt32Array()
@export var kinds := PackedByteArray()
@export var atlas_of := PackedInt32Array()
@export var rects := PackedInt32Array()
@export var axes := PackedInt32Array()
@export var palettes := PackedInt32Array()

## Each palette's length in colours.
@export var palette_lengths := PackedInt32Array()
## The group and number each palette is known by (group, number, row), as RemapPal and the palette number name them.
@export var palette_table := PackedInt32Array()
## The row each row is drawn as, as loading leaves it.
@export var palette_map := PackedInt32Array()
## SFF v2: a row and the rows that hold the same palette, which RemapPal remaps with it.
@export var duplicates := {}
## Palette number n+1: 1 when the character has it.
@export var palette_exists := PackedByteArray()
## The SFF's version: at a match's start, a version 1 character's palette 1,1 is remapped to the chosen one, with the
## palettes of sprites 0,0 and 9000,0.
@export var sff_version := 0
