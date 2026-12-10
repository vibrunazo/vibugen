# vibugen

vibugen turns [M.U.G.E.N](https://en.wikipedia.org/wiki/Mugen_(game_engine)) fighting-game characters into native
Godot 4 projects: scenes, resources, shaders and GDScript that you can read and edit. It runs once, at development
time, so the finished game carries no MUGEN engine.

A compiled character is meant to behave in a fighting game exactly as it does in
[IKEMEN GO](https://github.com/ikemen-engine/Ikemen-GO), and to be adaptable to other genres such as platformers
and beat 'em ups. Unreal Engine output is planned for later.

## Status: planning

There is no compiler yet. What is here:

| Path | What |
|---|---|
| [docs/vibugen-initial-plan.md](docs/vibugen-initial-plan.md) | The architecture and implementation plan |
| [docs/vibugen-initial-plan-reviews.md](docs/vibugen-initial-plan-reviews.md) | The record of the plan's reviews by several AI models; the reviews themselves are in the git history |
| [spikes/s0](spikes/s0/README.md) | An experiment showing that IKEMEN GO's own character compiler can run on its own, with no window or GPU |
| [chars/bola-v1.1](chars/bola-v1.1) | A MUGEN character by this project's author, used as a test case |

## Licence

Code is under [MIT No Attribution](LICENSE). The documents in `docs/` and the characters in `chars/` are dedicated
to the public domain under [CC0 1.0](LICENSE-CC0.md).

No third-party character is in this repository. Code built from IKEMEN GO's source keeps IKEMEN GO's MIT licence
and notice. vibugen is not affiliated with Elecbyte or with the IKEMEN GO team.
