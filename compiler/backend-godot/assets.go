package godot

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"path"
)

// uidDigits are the digits of Godot's uid text, base 34, most significant first (ResourceUID.id_to_text, measured on
// Godot 4.7.2; TestUIDText checks it against Godot's own on every run). Godot reads characters outside them without
// an error but to other ids, so the text has to be exact.
const uidDigits = "abcdefghijklmnopqrstuvwxy012345678"

// uidText is Godot's text for a uid.
func uidText(id int64) string {
	var b []byte
	for {
		b = append(b, uidDigits[id%34])
		id /= 34
		if id == 0 {
			break
		}
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return "uid://" + string(b)
}

// resUID is the uid vibugen gives the file at a res:// path: 63 bits of the path's SHA-256, so a compile gives a file
// the same uid every time and an import keeps the .import file as written. It hashes the path, not the content: the
// fixtures' sprite files hold the same art, and two characters in one project must not share a uid.
func resUID(res string) int64 {
	h := sha256.Sum256([]byte("vibugen uid " + res))
	return int64(binary.BigEndian.Uint64(h[:8]) & (1<<63 - 1))
}

// textureImport is the .import file for a PNG at a res:// path, as Godot 4.7.2 writes it with vibugen's settings, so an
// import leaves it as it is: lossless storage (compress/mode=0), no mipmaps, no colour written into transparent
// texels (fix_alpha_border, which changes a palette entry whose alpha is 0), no premultiplying, no size limit, and no
// switch to a GPU format when a 3D scene uses the texture (detect_3d). An index texture filtered or compressed would
// corrupt every colour (plan 6.1). Sampling is nearest in the shader; Godot keeps no filter in the import.
func textureImport(res string) []byte {
	dest := fmt.Sprintf("res://.godot/imported/%s-%x.ctex", path.Base(res), md5.Sum([]byte(res)))
	return []byte(fmt.Sprintf(`[remap]

importer="texture"
type="CompressedTexture2D"
uid="%s"
path="%s"
metadata={
"vram_texture": false
}

[deps]

source_file="%s"
dest_files=["%s"]

[params]

compress/mode=0
compress/high_quality=false
compress/lossy_quality=0.7
compress/uastc_level=0
compress/rdo_quality_loss=0.0
compress/hdr_compression=1
compress/normal_map=0
compress/channel_pack=0
mipmaps/generate=false
mipmaps/limit=-1
roughness/mode=0
roughness/src_normal=""
process/channel_remap/red=0
process/channel_remap/green=1
process/channel_remap/blue=2
process/channel_remap/alpha=3
process/fix_alpha_border=false
process/premult_alpha=false
process/normal_map_invert_y=false
process/hdr_as_srgb=false
process/hdr_clamp_exposure=false
process/size_limit=0
detect_3d/compress_to=0
`, uidText(resUID(res)), dest, res, dest))
}

// indexPNG encodes palette indices as an 8-bit greyscale PNG, which Godot loads as an L8 texture: the red channel is
// the index over 255. A paletted PNG would not do: Godot's loader turns one into colours.
func indexPNG(w, h int, pix []byte) []byte {
	im := &image.Gray{Pix: pix, Stride: w, Rect: image.Rect(0, 0, w, h)}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		panic(err) // an in-memory image of a valid size does not fail to encode
	}
	return b.Bytes()
}

// paletteBankPNG encodes palettes one per row, 256 columns, each colour IKEMEN GO's 32-bit word (red in the low byte,
// alpha in the high, as its palette textures take it: Pal32ToBytes) and a short palette padded with transparent black,
// as IKEMEN GO pads one for its 256-wide palette texture (image.go, Pal32ToBytes).
func paletteBankPNG(pals [][]uint32) []byte {
	im := image.NewNRGBA(image.Rect(0, 0, 256, len(pals)))
	for y, p := range pals {
		for x := 0; x < 256 && x < len(p); x++ {
			c := p[x]
			copy(im.Pix[y*im.Stride+4*x:], []byte{byte(c), byte(c >> 8), byte(c >> 16), byte(c >> 24)})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		panic(err)
	}
	return b.Bytes()
}
