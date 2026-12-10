# compiler/fixtures: the clean-room fixtures' sprite and sound writer

Writes the sprite and sound files of vibugen's clean-room fixture characters (`tests/synthetic-fixtures/vg*`) from
pixels and samples drawn in code here (`art.go`): nothing is taken from an existing sprite or sound file.

| File | What |
|---|---|
| `sff.go` | SFF v2.00: palettes beside 8-bit sprites, the pixels as RLE8 |
| `snd.go` | SND v4.00: each sound a WAV, 16-bit PCM, mono |
| `art.go` | The shared art: two palettes, a standing and an attacking body, a projectile, a helper, three tones |
| `cmd/vgart` | Writes the art as `clean.sff` and `clean.snd` into each fixture folder given |

```bash
go run ./fixtures/cmd/vgart ../tests/synthetic-fixtures/vghelper ...
```

**Checks.** `compiler/cns`'s `TestFixtureWriter` reads what it writes back with IKEMEN GO's own readers in the cut:
every sprite's size, axis, palette and pixels, every palette's colours, every sound's format and samples.
`TestCommittedArt` requires every fixture's committed `clean.sff` and `clean.snd` to be exactly what `art.go` writes.
Stock IKEMEN GO loading them is probe 16.

**What it does not write.** No SFF v1 (WinMUGEN's PCX-based format) and no SFF v2.01 formats (PNG): the fixtures
declare `mugenversion = 1.0`. The frontend's reading of SFF v1 is covered by the benchmark characters that use it, not
by a fixture.
