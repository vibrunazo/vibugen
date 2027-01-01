# Probe 94: ModifyExplod, and the space of an Explod

The third part of step B (docs/benchmark-count.md), in probe 93's fixture and runs, from tick 450 on.

## Read, not run (IKEMEN GO v1.0.0, bytecode.go 6581-7155)

- It changes all explods of the character's with the `id`, or all but the engine's own without one. With none, no parameter after the id is worked out. Each parameter is worked out once, however many explods there are, in a fixed order, not the written one: `postype`, `space`, `facing`, `vfacing`, `pos`, `random`, `vel`, `accel`, `scale`, the times, the priority and the layer, `shadow`, `trans`.
- **For a MUGEN character `space`, `facing`, `vfacing`, `pos`, `random`, `vel` and `accel` count only with a `postype`**, and a `postype` puts them all back to their defaults first. An IKEMEN GO character's count always, and nothing is put back.
- **`postype` places the explod again**, from where the character is now, and turns it as he is. A MUGEN character's explod that faces left cannot be turned to the right by it, and one upside down cannot be put upright.
- `facing` and `vfacing` are taken as numbers here, so -2 is twice as wide too; an Explod's are only a side.
- `ontop = 0` takes it back to the characters' layer, and only when it was on top; its priority stays 0. `under = 0` does nothing. `anim` and `ownpal` do nothing for a MUGEN character.
- The times an IKEMEN GO character gives count from now, a MUGEN character's from the explod's beginning.
- **`space`** (MUGEN 1.1): `p1` on the screen is where the character stands, at the ground's height on the screen, and stays there; `left` and `right` on the stage are measured from the camera's place as it was, and go with its zoom (char.go 1767-1847, 2060-2068).

## Expected

In `p93-check.py`, from its line `410 and 510` on: what each explod is after each change, by the character's version and side; that `random` is the same for both explods of an id; and how many numbers each tick draws.

Added after the planted errors of this step showed what nothing held: at 28 the acceleration of an explod given a new place, a `bindtime` of 0, which is not counted from now, and an alpha past 255; at 30 an explod that is in front without `ontop` (GameMakeAnim's, whose id is 0) stays there with `ontop = 0`; at 32 one without an id leaves the engine's own, the dust's, alone; and a helper and his player with an explod of one id each change their own.

From tick 500 on the two are made in state -2, which a character runs in another's state too. The first expectation had player 2, held in a state of player 1's, changed by player 1's version; the run showed his own, and `stWgi` (char.go 3679-3685) says so: a negative state is its player's own, whoever owns the state he is in.

Least sure of: an explod of the screen given `postype = p1` by an IKEMEN GO character, which keeps its space.

## What came out (run, 2027-01-01)

All agree, 410 checks a run with probe 93's and 409 in `p93c`; what was added last agreed at its first run. Corrected before that, besides the two on probe 93's page:

- **Whose version counts in state -2**, above: what was read was wrong.
- In the same case the check had the two look the wrong way, and forgot that `const240p` goes by the width of the state's owner.
