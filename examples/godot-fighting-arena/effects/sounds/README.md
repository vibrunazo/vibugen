# Common sounds

The sounds a character borrows from the shared sound file instead of bringing its own. They are original, and keep
MUGEN's group and number, so a character that asks for `F5,3` finds its sound.

The five hits are one thump that gets lower and louder. The two heaviest have a second layer: the same thump,
lower and a moment later. In `hit_slam` that layer also echoes twice as it fades. The guard is a short, dull knock. The
three landings are a body falling to the ground: the hits' thump again, much lower and longer, with lower copies behind
it. `land_hard` echoes twice as it fades, and is louder than any hit. The super is a rush of energy that starts at once
and holds.

| Sound | Group, number | For | Length |
|---|---|---|---|
| `hit_light` | 5,0 | a hit, weight 1 of 5 | 300 ms |
| `hit_medium` | 5,1 | weight 2 | 255 ms |
| `hit_hard` | 5,2 | weight 3 | 245 ms |
| `hit_heavy` | 5,3 | weight 4 | 460 ms |
| `hit_slam` | 5,4 | weight 5 | 720 ms |
| `guard` | 6,0 | a blocked hit | 170 ms |
| `land_light` | 7,0 | a body hitting the ground from a slow fall | 460 ms |
| `land_medium` | 7,1 | from a faster fall | 820 ms |
| `land_hard` | 7,2 | from the fastest falls | 1100 ms |
| `super` | 20,0 | the charge before a super | 863 ms |

## Using them

- `sounds.json` maps each group and number to its file. All are mono, 16-bit, 44.1 kHz WAV.
- Each sound starts within 3 ms of the start of its file, so play it on the tick it belongs to.
- The levels are part of the design: the heavier hits and landings are louder. Don't normalise the files.
- The peaks reach -1 dB, so two heavy sounds that overlap can go over full scale. Leave headroom or a limiter on the bus.

## Where they come from

Each started as one clip made by an AI model from a text prompt, and was then trimmed, shaped and layered with ordinary
audio processing. No part of them comes from MUGEN's or IKEMEN GO's sound files.

| Sounds | Model | Prompt | Seed |
|---|---|---|---|
| the five hits and the three landings | Stable Audio Open 1.0 | one heavy boxing glove hit on a leather punching bag, single dry thump, close microphone, foley | 4102 |
| `guard` | Stable Audio Open 1.0 | a single dull muffled block, forearm blocking a punch, short soft low knock, dry, close microphone, foley | 4102 |
| `super` | MOSS-SoundEffect v2.0 | A magical energy flash igniting with a sharp whoosh and a low rumble, anime power-up sound effect. | 700 |

Stable Audio Open is under the Stability AI Community License, which leaves the outputs with the person who made them.
MOSS-SoundEffect is under Apache 2.0. Neither model is part of this repository.

## Licence

The sounds are dedicated to the public domain under [CC0 1.0](../../../../LICENSE-CC0.md).
