# vibugen

vibugen turns [M.U.G.E.N](https://en.wikipedia.org/wiki/Mugen_(game_engine)) fighting-game characters into native
Godot 4 projects: scenes, resources, shaders and GDScript that you can read and edit. It runs once, at development
time, so the finished game carries no MUGEN engine.

A compiled character is meant to behave in a fighting game exactly as it does in
[IKEMEN GO](https://github.com/ikemen-engine/Ikemen-GO), and to be adaptable to other genres such as platformers
and beat 'em ups. Unreal Engine output is planned for later.

## Status: the compiler's front half works; there is no Godot output yet

The first milestone is done. What is here:

| Path | What |
|---|---|
| [docs/vibugen-initial-plan.md](docs/vibugen-initial-plan.md) | The architecture and implementation plan, with the first milestone's results |
| [compiler](compiler/cns/README.md) | The frontend: IKEMEN GO's own character compiler, cut out of the engine, and a decoder that turns what it compiles into vibugen's intermediate form |
| [oracle](oracle/README.md) | How IKEMEN GO is run from scripted inputs to record, tick by tick, what a character does |
| [docs/ir-spec.md](docs/ir-spec.md), [docs/tick-spec.md](docs/tick-spec.md) | The intermediate form, and the order in which IKEMEN GO does things each tick |
| [tests/synthetic-fixtures](tests/synthetic-fixtures) | Small test characters made for this project |
| [spikes](spikes) | Experiments: the compiler cut (s0), porting IKEMEN GO's code to GDScript (s1), IKEMEN GO with no window (s2) |
| [chars/bola-v1.1](chars/bola-v1.1) | A MUGEN character by this project's author, used as a test case |
| [docs/vibugen-initial-plan-reviews.md](docs/vibugen-initial-plan-reviews.md) | The record of the plan's reviews by several AI models |

## Licence

vibugen's own code is under [MIT No Attribution](LICENSE). The documents in `docs/` and the characters in `chars/`
are dedicated to the public domain under [CC0 1.0](LICENSE-CC0.md).

Code copied or ported from another project keeps that project's licence and notice beside it: IKEMEN GO's (MIT) in
the compiler, and Go's (BSD) and beep's (MIT) where their code is used. The Godot runtime that compiled characters
will need is ported from IKEMEN GO's source, so a game built with vibugen has to carry IKEMEN GO's MIT notice.

No third-party character is in this repository. vibugen is not affiliated with Elecbyte or with the IKEMEN GO team.
