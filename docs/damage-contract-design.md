# Hits on bodies that are not vibugen characters: a design proposal

**State: proposal, 2026-12-11.** Written by the orchestrator at the owner's request, before Milestone 1c ports hit
resolution. Nothing here is built and nothing here has run. It does not change the plan: sections 7.1, 7.5 and D4
stay as they are until the owner answers the decisions at the end. Every statement about IKEMEN GO's hit code is
**read**, from the source at v1.0.0, with the line where it was read.

## The question

A compiled character is dropped into a game that already has enemies, a health system and perhaps an ability
system, none of them written with MUGEN in mind. The character punches a slime. What happens, and what does the
slime's author have to write? And the other way: the slime's attack touches the character.

The plan answers in outline (7.5): between two vibugen characters the world's own hit check is the only authority;
against anything else "a written damage contract" applies, and a throw on such a body is done either by a proxy or
by a capability contract, to be chosen in Milestone 3. This page proposes that contract and that choice, early,
because it decides one thing about how step 1c is ported.

## What the characters actually do (counts only)

A census of the 49 local benchmark characters' own states (`vibugen -ir`; the characters are not in the
repository and are not named). It was made for this page and can be rerun.

**The attacker reads the victim back, all the time.**

| Read of the victim | Characters of 49 that make it |
|---|---|
| Through `p2` | StateType 44, MoveType 41, StateNo 37, Life 25 |
| Through `enemynear` | Const 41, StateNo 37, StateType 37, HitDefAttr 35, Ctrl 33, MoveType 27, Vel 24, Pos 22 |
| Through `enemy` | MoveType 38, Life 36, Name 32, StateNo 27 |
| Through `target` | StateNo 38, GetHitVar 37, Time 35, Command 34, StateType 33, Alive 32, Pos 32, Vel 27 |

And every character asks whether its own attack connected: `MoveContact` in 44 and `MoveHit` in 43 of the 44
characters counted in an earlier census.

**A special hit almost always moves the victim into states the attacker owns.**

| | Characters of 49 |
|---|---|
| A HitDef or Projectile with `p2stateno` | 40 (5 compute the number) |
| `TargetState` | 42 |
| Custom states the victim runs, per character | median 14, most 55, none in 4 |
| `TargetVelSet` (which the plan's fallback list leans on) | 2 of the 44 counted earlier |

**What those custom states do to the victim** (controllers, characters of 49): ChangeAnim2 45, SelfState 45,
VelAdd 45, VelSet 43, ScreenBound 43, PosSet 42, HitFallSet 41, NotHitBy 40, Turn 37, EnvShake 36, PlayerPush 36,
PlaySnd 28, HitVelSet 26, PosFreeze 21, PalFX 13, AngleDraw 11, DefenceMulSet 11, LifeAdd 10. **And what they read
of the victim:** Pos, Time, Vel 45 each, Anim 42, SelfAnimExist 36, Alive 35, GetHitVar 34, Command 27, CanRecover
24.

Bola's `Demi` is the case in the repository (`chars/bola-v1.1/PROG/hiper.sts`, state 3021): the victim rises at a
fixed velocity, shows the attacker's animation 3023, cannot be hit for 60 ticks, has its life set to
`ceil(life*.5)` on tick 100, and then returns to its own state 5000.

**Three consequences.**

1. **A hit is not a message, it is a conversation.** The attacker asks on the same tick whether it connected, and
   on later ticks where the victim is, what state it is in and how much life it has. A signal such as
   `hit_landed` cannot carry that. Something inside the world has to answer for the foreign body.
2. **The plan's fallback list does not match the characters.** Throws are not made of `TargetVelSet` and
   `TargetLifeAdd` calls on a passive body. They are made of the attacker's own states, run by the victim. A contract
   that only passes "damage, knockback, hitstun" outward loses most throws and many ordinary special hits.
3. **Damage is sometimes an expression over the victim's life** (`Demi` halves it). So the victim's life has to
   exist inside the world, on MUGEN's scale, and be kept in step with the game's own number.

## The proposal: a stand-in entity for every foreign body

Each foreign body that a character can hit, or that can hit a character, gets a **stand-in**: an ordinary entity in
`VibugenWorld`, created when the body enters the game's hostile group and removed when the body leaves the tree.
To the hit code, the redirects and the target controllers it is a character like any other. It differs in three
places only, each a property of the entity and not a branch in the hit code.

| | A compiled character | A stand-in |
|---|---|---|
| **Where its hurt boxes come from** | The current animation frame's Clsn2 | The body's collision shape, as boxes |
| **Where its life lives** | The entity | The game's own health value, mirrored (below) |
| **What states it runs** | Its own, the common states, an attacker's custom states | The attacker's custom states when put in them; otherwise a small built-in get-hit stand-in; otherwise nothing: the game drives the body |

**The path between two compiled characters is untouched**, so the differential harness and the traces keep
applying to it. A fighting-game match has no stand-ins at all.

### Each world tick

1. **Pull**, before the tick: the stand-in takes the body's position, facing, whether it is on the ground, whether
   it is alive, and its health, from the game. The game is the authority on these whenever the stand-in is not
   holding the body (below).
2. **The tick runs.** Hit detection, the attacker's reads and the target controllers treat the stand-in as an
   entity. If the stand-in is in an attacker's custom states, those states run on it: `VelSet`, `PosSet`,
   `HitFallSet`, `LifeAdd` and the rest change the stand-in's own values, as they would a character's.
3. **Push**, after the tick, only what the body has granted (the capabilities below): damage, a new position or
   velocity, that it was put in hitstun or released from it, and a pose hint.

### What crosses outward on a hit

One **synchronous** call, made inside the tick at the point where IKEMEN GO changes the victim's life, with a
result the world reads at once:

- **Given to the game:** the damage on MUGEN's scale **after the attacker's own multipliers and before any defence**
  (the game applies its own resistances); the HitDef's `attr` (standing, crouching or aerial; normal, special or
  hyper; attack, throw or projectile); `animtype` (light, medium, hard, back, up, diagonal-up); the hit and pause
  times in ticks; the ground or air velocity; whether it knocks down (`fall`); whether it may kill (`kill`); the
  attacker node; whether it was guarded.
- **Returned by the game:** the damage it applied, on its own scale, and whether the body died. The stand-in's life
  follows from the next pull.

The existing signals (`hit_landed`, `damage_taken`) stay, as notifications after the fact. The contract is the call.

### Life: one number per body, "what this body is worth"

MUGEN characters are balanced for an opponent with about 1,000 life. A slime with 3 hit points and a boss with
50,000 both have to make sense to a punch that does 30.

Proposed: each body declares its **reference life**, the MUGEN life its full health is worth. The stand-in's life
is `health / max_health × reference life`, and a hit of `d` removes `d / reference life` of the body's full health.
A boss worth 3,000 takes three fighters' worth of punishment; a slime worth 30 dies to one medium punch. The
default is 1,000. It is one number a designer can reason about, proportional reads such as `Demi`'s halving work
unchanged, and the game's own resistances, armour and damage types stay the game's: it receives the hit's data
and decides.

A game with its own ability system does not have to use that arithmetic. The call hands it the whole hit; it may
turn the hit into its own damage event, tags and all, and return what it applied.

### Capabilities: what a body lets a character do to it

A body grants any of these; damage is the only one required.

| Capability | Granted | Not granted |
|---|---|---|
| **Take damage** | Required | Then it is not a target at all |
| **Be pushed** (knockback, hitstun) | The stand-in's velocity and hitstun are pushed to the body; the body should not act until released | The hit still lands and damages; the stand-in snaps back to the body's position on the next pull |
| **Be held** (bind, throws, custom states that place the victim) | The stand-in holds the body: its position is pushed every tick until release | **The body is throw-immune**: the stand-in carries a `NotHitBy` for throw attributes, so the throw whiffs through the engine's own rule and the attacker's `MoveContact` is false, as against any throw-immune opponent |
| **Show a pose** | The body receives a hint (hit high, hit low, falling, lying, held) to pick its own animation | Nothing is shown |

Refusing a capability therefore never needs a special case in a character: the character sees an opponent that
cannot be thrown, or one that does not flinch, both of which MUGEN characters already meet.

### What has no meaning on a foreign body, and what the stand-in does

| In the attacker's custom states | On a stand-in |
|---|---|
| `ChangeAnim2`, `ChangeAnim` | The attacker's animation would show the victim's own required sprites, which a foreign body does not have. Nothing is drawn; the pose hint is sent. The animation's time still runs, so `AnimTime` and `AnimElemTime` answer |
| `SelfState` (back to the victim's own states) | **Release.** The stand-in leaves the attacker's states; the body is told it is free, with what it was left as (standing, falling, lying) |
| `VelSet`, `VelAdd`, `PosSet`, `PosAdd`, `ScreenBound`, `PosFreeze`, `Turn`, `PlayerPush` | Applied to the stand-in, pushed while held or pushed |
| `LifeAdd`, `LifeSet`, `HitFallDamage` | Through the same damage call |
| `NotHitBy`, `HitBy`, `HitFallSet`, `HitVelSet`, `StateTypeSet`, `DefenceMulSet` | Applied to the stand-in; they only affect later hits by vibugen entities |
| `PlaySnd`, `EnvShake`, `PalFX`, `AngleDraw`, explods | Sounds and shake play as the world's; `PalFX` and angle are offered to the body as hints and otherwise dropped |

| Read of the victim | A stand-in answers |
|---|---|
| `Pos`, `Vel`, `Facing`, `Alive`, `Life`, `Time`, `ID` | Its own values |
| `StateType` | Standing, air or lying from the pulled ground flag and its hitstun; crouching never |
| `MoveType` | Being hit when in hitstun or held; attacking when the game says the body is attacking (an optional hint); otherwise idle |
| `StateNo`, `PrevStateNo` | The custom state it is in; otherwise 0, or 5000-range numbers while in the built-in get-hit stand-in |
| `GetHitVar`, `HitFall`, `HitShakeOver`, `HitOver`, `CanRecover` | From the hit it took, as for a character; it never recovers by command |
| `Command` (throw escapes read the victim's input) | False |
| `Ctrl` | True when free |
| `Const` (size, life, velocities) | A default table, with the size taken from the body's shape and life from the reference life |
| `Name`, `AuthorName` | The body's node name; empty |
| `SelfAnimExist`, `Anim` | False; the attacker's animation number while in custom states |

### The other direction: a foreign hit on the character

The plan's `apply_external_damage(amount, knockback, hitstun_ticks)` bypasses the character: it cannot be blocked,
ignores the character's own invincibility frames, and leaves `GetHitVar` with nothing sensible. Proposed instead:
`apply_external_hit(hit)`, where the hit is the same record as above with defaults (a standing normal attack,
medium, no knockdown). It is queued to the next world tick and goes through the character's own rules with the
foreign attacker's stand-in as the attacker: `NotHitBy` and `HitOverride` apply, the character can guard it, the
get-hit states and `GetHitVar` are the real ones. The result (hit, guarded, missed because invulnerable) comes back
by signal on that tick. Two flags cover what games want: `unblockable`, and `ignore_invulnerability` for hazards
such as lava. `apply_external_damage` remains as the blunt tool for those.

### An enemy that implements nothing

Three ways for a body to become hittable, in the order of preference:

1. **A `VibugenVictim` node added as a child** (recommended). No script on the enemy changes. In the Inspector it
   names the health property or the method to call for damage, the max health, the reference life, the shape to
   take boxes from (found automatically when there is one), and the capability checkboxes. An agent or a person
   fills it in once per enemy type.
2. **Duck typing by group.** The world is given a group name; a body in it with a recognisable method or property
   (`take_damage`, `damage`, `hit`; `health`, `hp`) is wrapped automatically with damage only, no push, no hold. The
   compile or first run reports exactly what it matched. Convenient for a first try; too implicit to be the
   supported path.
3. **Implementing the contract in the enemy's own script**, for a game that wants full control, including its own
   ability system.

## What step 1c needs from this now

Only this: when hit resolution is ported, the victim is reached through the entity, never through character data
directly, in three places.

| | IKEMEN GO (read) | Ask |
|---|---|---|
| The victim's hurt boxes | `clsnCheck` (char.go 10417), called from `hitResultCheck` (10792) | Boxes come from an entity method |
| The victim's life changing | `computeDamage` (8667), `lifeAdd` (8698), `lifeSet` (8738), `targetLifeAdd` (8429) | Life changes go through one entity method |
| The victim's states | `targetState` (8516), the `p2stateno` path in `hitResultCheck` | Which states an entity runs is the entity's |

`hittableByChar` (10706), `attrCheck` (10599), `hitDetectionPlayer` (13432) and `collisionDetection` (14158) need
nothing: a stand-in is an entity in the lists they already walk. None of this adds a line to the path between two
characters, and none of it is a new interface to design in 1c: it is a way of writing the port.

The stand-in itself, the `VibugenVictim` node and the pull and push are built where the plan already puts the
first test: the platformer spike at the end of Milestone 1, on `kfm`'s throw and Bola's `Demi`.

## Edges of a hold, to be settled in the spike

- **The attacker is hit mid-throw.** What IKEMEN GO does with a victim left in the attacker's states is to be read
  in 1d and followed. On top of it, a stand-in in custom states that no attacker holds as a target is released
  after a fixed number of ticks, so a foreign body can never be stuck.
- **The body is freed while held.** The stand-in is removed and the attacker's target list drops it, as when a
  target helper is destroyed [to read].
- **The game kills the body while held.** The stand-in reads not alive from the next pull; the hold goes on to its
  release unless the game frees the body. A game that wants the death to wait listens for the release.
- **The throw ends.** `SelfState` is the release. A custom state with no way out is the watchdog's case.

## Out of scope here, named

- **How the hit is detected** against a foreign shape inside the tick (the shape query): the spike's question
  (plan D4).
- **Parity.** It is promised for the fighting profile only. A stand-in is new behaviour with no IKEMEN GO to
  compare against; it gets its own tests and a place in `docs/profile-tables.md`.
- **Power.** `getpower`, `givepower` and `TargetPowerAdd` act on the character's own meter; a foreign body has none
  and the game is told the amount.
- **A game not at 60 ticks a second.** Pull and push happen at the world's tick; what the body does between them is
  the game's.
- **Teams and friendly fire.** Who is hostile to whom comes from the game's groups; `affectteam` is read against
  that.

## Decisions for the owner

1. **Stand-in entities that run the attacker's custom states** (this page), against a thin contract that passes
   damage, knockback and hitstun and drops what does not fit. Recommended: the stand-in. The census says the thin
   contract loses throws and special hit reactions in at least 40 of 49 characters, and cannot answer the reads all
   of them make.
2. **Life by reference life** (one number per body, default 1,000), against a fixed scale factor for the whole
   game. Recommended: reference life.
3. **The `VibugenVictim` child node as the supported path**, with duck typing by group as a convenience that
   reports what it matched. Recommended: both, the node first.
4. **`apply_external_hit` through the character's own rules** (it can be guarded or avoided), keeping
   `apply_external_damage` as the blunt tool. Recommended: yes.
5. **When.** Port 1c with the three entity methods now, and build the stand-in in the platformer spike as the plan
   has it. Recommended: yes; it costs 1c nothing and avoids reopening the hit code later.
