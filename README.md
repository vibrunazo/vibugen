# vibugen

vibugen turns [M.U.G.E.N](https://en.wikipedia.org/wiki/Mugen_(game_engine)) fighting-game characters into native
Godot 4 projects: scenes, resources, shaders and GDScript that you can read and edit. It runs once, at development
time, so the finished game carries no MUGEN engine.

A compiled character is meant to behave in a fighting game exactly as it does in
[IKEMEN GO](https://github.com/ikemen-engine/Ikemen-GO), and to be adaptable to other genres such as platformers
and beat 'em ups. Unreal Engine output is planned for later.

## Status: a first real character fights in Godot

Two copies of Bola, a MUGEN character by this project's author, fight in the
[example arena](examples/godot-fighting-arena/README.md): they move, attack, guard, get hit, fall, and win or lose
rounds, throws and supers included. In the [platformer level](spikes/platformer/README.md) one of them walks,
falls and fights plain Godot bodies. What is ported matches IKEMEN GO tick for tick
([what has run](docs/coverage.md)). All of Bola's special moves work, his projectiles and helpers
included. Of 51 characters tried, 47 compile, and 24 of those use nothing that is not ported
([what keeps the others](docs/benchmark-count.md)). What is here:

| Path | What |
|---|---|
| [docs/vibugen-initial-plan.md](docs/vibugen-initial-plan.md) | The architecture and implementation plan, with the first milestone's results |
| [compiler](compiler/cns/README.md) | The frontend: IKEMEN GO's own character compiler, cut out of the engine, and a decoder that turns what it compiles into vibugen's intermediate form |
| [runtimes/godot](runtimes/godot/README.md) | The start of the Godot runtime, with the checks that compare it against IKEMEN GO's own code |
| [examples/godot-fighting-arena](examples/godot-fighting-arena/README.md) | Two Bolas in a playable fight, with the project's own sparks, sounds and on-screen display |
| [oracle](oracle/README.md) | How IKEMEN GO is run from scripted inputs to record, tick by tick, what a character does |
| [docs/ir-spec.md](docs/ir-spec.md), [docs/tick-spec.md](docs/tick-spec.md) | The intermediate form, and the order in which IKEMEN GO does things each tick |
| [docs/coverage.md](docs/coverage.md) | Which of MUGEN's controllers and triggers have run in a comparison with IKEMEN GO |
| [tests/synthetic-fixtures](tests/synthetic-fixtures) | Small test characters made for this project |
| [tests/clean-clone.sh](tests/clean-clone.sh) | The checks anyone can run on a clone, with Go, Python and Godot 4.8 (`tests/get-godot.sh` downloads it). GitHub runs it on each push to `master` ([the workflow](.github/workflows/clean-clone.yml)) |
| [spikes](spikes) | Experiments: the compiler cut (s0), porting IKEMEN GO's code to GDScript (s1), IKEMEN GO with no window (s2) |
| [chars/bola-v1.1](chars/bola-v1.1) | A MUGEN character by this project's author, used as a test case |
| [docs/vibugen-initial-plan-reviews.md](docs/vibugen-initial-plan-reviews.md) | The record of the plan's reviews by several AI models |

## Licence

vibugen's own code is under [MIT No Attribution](LICENSE). The documents in `docs/`, the characters in `chars/`, and
the sparks, the sounds and the on-screen display of `examples/godot-fighting-arena` (`effects/` and `hud/`) are
dedicated to the public domain under [CC0 1.0](LICENSE-CC0.md). The font in `hud/` is Protest Riot, under the SIL Open
Font License.

Code copied or ported from another project keeps that project's licence and notice beside it: IKEMEN GO's (MIT) in
the compiler, and Go's (BSD) and beep's (MIT) where their code is used. The Godot runtime that compiled characters
will need is ported from IKEMEN GO's source, so a game built with vibugen has to carry IKEMEN GO's MIT notice.

No third-party character is in this repository. vibugen is not affiliated with Elecbyte or with the IKEMEN GO team.
