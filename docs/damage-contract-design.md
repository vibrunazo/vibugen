# Hits on bodies that are not vibugen characters: the design

**State: design, 2026-12-11, after two review rounds and the owner's decisions** (the record is
`docs/damage-contract-design-reviews.md`). Nothing here is built and nothing here has run. The plan's sections
7.1, 7.5 and D4 were brought in line with it on 2026-12-16. Statements about IKEMEN GO's hit code are
from its source at v1.0.0: **read** means this session read the lines named; **read by reviewers** means reviewers
read them and this session did not recheck. Step 1c reads the hit code in full.

## The question

A compiled character is dropped into a game that already has enemies, a health system and perhaps an ability
system, none of them written with MUGEN in mind. The character punches a slime, or grabs it. What happens, and
what does the slime's author have to do? And the other way: the slime's attack touches the character.

## What the characters actually do (counts only)

A census of the local benchmark characters' own states (`vibugen -ir`): every character folder beside the
repository, the `.def` with the most states in each, one Bola, less two characters IKEMEN GO itself refuses: **48
characters**. They are not in the repository and are not named. About 30 of them come from two authors' templates,
so the 48 are perhaps 16 independent designs. Four reviewers recounted the first census independently and agreed
to within one or two a row; one row (`enemynear`) is disputed by a fifth.

**The attacker reads the victim back.** `MoveContact` in 48 of 48 and `MoveHit` in 47.

| Read of the victim | Characters of 48 |
|---|---|
| Through `p2` | StateType 45, MoveType 42, StateNo 36, Life 24 |
| Through `enemynear` | Const 40, StateNo 37, StateType 37, HitDefAttr 35, Ctrl 32, MoveType 27, Vel 23, Pos 21 |
| Through `enemy` | MoveType 37, Life 35, Name 32, StateNo 27 |
| Through `target` | StateNo 37, GetHitVar 36, Time 34, Command 33, StateType 33, Alive 32, Pos 31, Vel 27 |

**A special hit usually moves the victim into states the attacker wrote.** A HitDef or Projectile with
`p2stateno`: 41 characters. `TargetState` 44, `TargetBind` 44, `TargetLifeAdd` 42. `TargetVelSet`, which the plan's
old fallback list leaned on: 2. The victim runs a median of 15 such states per character, counted through literal
state numbers only. No character writes `p2getp1state = 0`.

**Those states are three different things** [read by reviewers, not yet counted apart by this session]:

1. **Holds**: the victim is bound to the attacker (`TargetBind`, `BindToTarget`) while the attacker's states place
   it, damage it (`TargetLifeAdd`) and finally throw it.
2. **Custom reactions that bind nothing**: a launch, a special fall, a spin. The hit carries its own damage; the
   state only moves and poses the victim.
3. **Rewrites from the attacker's always-run states**, keyed on the victim's own state number.

Captures are also made by helpers, through a ReversalDef, through computed state numbers, and by a `TargetState`
long after the hit. A throw's own HitDef usually has **no damage, no velocity and no hit time** (about 220 of 240
throw-attribute HitDefs): everything it does is in the states.

**In the victim's custom states** (characters of 48): ChangeAnim2 46, SelfState 46, VelAdd 46, VelSet 44,
ScreenBound 44, ChangeAnim 42, PosSet 41, HitFallSet 41, NotHitBy 41, Turn 38, PlayerPush 35, EnvShake 35,
PlaySnd 29, HitVelSet 28. They read Pos, Time and Vel (46 each), Anim 43, AnimTime 39, SelfAnimExist 38, Alive 37,
GetHitVar 35, Command 28, CanRecover 26. They treat `Pos Y = 0` as the floor and the screen edges as walls.

Bola's `Demi` is the case in the repository (`chars/bola-v1.1/PROG/hiper.sts`, 319 to 481): a helper's HitDef
with `attr = S, SP`, **no damage** and `p2stateno = 3021`. The victim rises at a fixed velocity, shows the
attacker's animation, cannot be hit for 60 ticks, has its life set to `ceil(life*.5)` on tick 100, is paused, and
leaves by `SelfState 5000` with no control, in the air. The helper is gone long before. Bola has no
`TargetState`, `TargetBind` or `TargetLifeAdd`.

**Consequences.**

1. A hit is a conversation, not a message: something inside the world has to answer for the foreign body, on the
   tick of the hit and on later ticks.
2. Passing "damage, knockback, hitstun" outward loses throws and most special hits: their content is in states the
   victim must run.
3. Damage is sometimes an expression over the victim's life, so that life has to exist inside the world.

## The design: a stand-in character for every foreign body

Each foreign body that a character can hit, or that can hit a character, gets a **stand-in** in `VibugenWorld`:
a whole entity with **its own synthetic character data**: a constants table (size from the body's shape), a few
timed animations, and vibugen's own common states for being hit, falling and lying down. It has to be a whole
character because IKEMEN GO's hit code treats the victim as one: the box checks refuse a victim with no animation
or current frame (char.go 10419, 10459, 10295) [read]; the hit check reads the victim's own constants (11193,
11395 on) [read] and writes its get-hit variables, state, bind and more; and the victim's reaction is chosen in
its own turn [read by reviewers]. A stand-in made this way is also checkable against IKEMEN GO like any character.

**The path between two compiled characters is untouched.** A fighting-game match has no stand-ins.

### Three levels of what a body allows

Set on the body's `VibugenVictim` node, and changeable during play (a boss phase, temporary armour).

| Level | What works on it | What does not |
|---|---|---|
| **Takes damage** (required) | Ordinary hits, with their damage. Its stand-in is in hitstun for the attacker's reads, but the body is not moved | Custom reactions are dropped; captures miss |
| **Can be pushed** (knockback and hitstun, each its own switch, so armour is expressible) | Also knockback, and custom reactions that bind nothing: the launch, the special fall | Captures miss |
| **Can be held** | Also holds: binds, throws, `TargetState` | |

**A capture on a body that cannot be held misses at the moment of contact** (the owner's decision), by IKEMEN GO's
own rule for a refused capture (char.go 10930 to 10935) [read by reviewers]: the attacker's `p1stateno` does not
fire, its own whiff recovery plays, and `MoveContact` is false, as against a throw-immune opponent. A strike that
only attaches a custom reaction still lands with its damage. The exact test for "this HitDef is a capture"
(by `p1stateno` and `p2stateno`, or by what the HitDef carries) is the spike's to settle on its fixture. The
target controllers on a body that refuses (`TargetState`, `TargetBind`, `BindToTarget`, `TargetVelSet`,
`TargetFacing`) do nothing to it; `TargetLifeAdd` still damages it.

Also pulled from the body each tick, when the game provides them: invulnerable, guarding, attacking.

### Each world tick

1. **Pull**: position, facing, on the ground or not, alive, health, and the switches above.
2. **The tick runs.** The stand-in is hit, read and targeted as a character. In an attacker's custom states, those
   states run on it.
3. **Push**, only what the level allows: a velocity or a target pose and facing, hitstun begun or ended, a hold
   acquired or released, a pose hint (hit high, hit low, falling, lying, held).

Whether the stand-in's own integrator moves the body or the game's physics does, given a velocity or a pose, is
the spike's question: a throw against a wall and off a ledge decides it. The stand-in works in pixels a tick in
the attacker's coordinate space; the game is given its own units as well.

### What crosses outward: asked at the hit, told at the change

IKEMEN GO decides everything about a hit in the hit check (guard, the cap for a hit that may not kill, knockout)
and applies the life change later, on the victim's own turn, and only if the victim is in the being-hit move type
(char.go 12056 to 12060) [read]. So there are two calls, both synchronous, neither allowed to call back into the
tick.

1. **The query, at the hit check.** The game is given the hit: damage on MUGEN's scale after the attacker's own
   multipliers, `attr`, `animtype`, hit and pause times, velocities, `fall`, `kill`, a hit id and the move's
   identity, the contact point, the attacker node and the actual source (a helper or projectile). It answers:
   refuse it (a dodge, an invulnerable phase), guard it, or accept it with a resistance for this hit. The
   resistance becomes the stand-in's defence for this hit, so the cap and the knockout decision are right.
   No side effects.
2. **The commit, when life changes.** Each operation says what it is: **an ordinary hit, fall damage, a signed add,
   or an absolute set** (`Demi`'s halving). The game applies it and returns its health. A set is not a hit: the
   game may protect against it, but vibugen does not turn it into resisted damage.

The stock `VibugenVictim` node answers both with defaults (accept, no resistance, subtract), so a game that wants
none of this writes nothing. The signals `hit_landed` and `damage_taken` remain, as notifications.

### Life: one factor for the game, an override per body

**The default is one factor for the whole game** (the owner's decision): MUGEN damage times the factor is game
damage, so the game's own differences in health survive untouched. The stand-in's life on MUGEN's scale is the
body's health divided by the factor, and the stand-in carries the remainder so small hits are not lost to
rounding on integer health. **Per body, a reference life** overrides it: "this body's full health is worth this
much MUGEN life", for a boss that should take three fighters' worth or a slime that should die to one punch. The
game's health is always the authority.

### A hold is a lease

Acquired when the capture lands, running while the stand-in is in the attacker's states or bound, **released when
control returns** to the stand-in: not at `SelfState`, since `Demi` and most throws hand the victim back in the
air to fall and lie down in its own states. The game sees acquire and release once each, whatever ends the hold.

- **The attacker is hit, or gone**: IKEMEN GO sends a bound victim to its own state 5050 and clears the bind
  (char.go 12498 to 12505) [read]; a destroyed helper releases its targets [read by reviewers]. Followed as is.
- **A state with no way out**: a watchdog releases after a fixed time in custom states with no bind. It does not
  key on the attacker's target list: `Demi`'s helper is gone by tick 30 of 100.
- **The body is freed, pooled or disabled while held**: the stand-in is removed and every hold on it released.
- **The game, or the character, kills the body mid-hold**: the hold runs to its release unless the game frees the
  body; a game that wants the death to wait listens for the release.
- **`Pause` and `SuperPause` issued in a hold** stop the stand-in; the game is told, and decides whether its body
  stops.

### What a stand-in answers, and what has no meaning

| | On a stand-in |
|---|---|
| `ChangeAnim2`, `ChangeAnim` | Its synthetic animations give the timing, so `AnimTime` and `AnimElemTime` answer and states that wait on them end. Nothing of the attacker's is drawn on the body; the pose hint is sent |
| `VelSet`, `PosSet`, `ScreenBound`, `Turn`, `PlayerPush` and the like | Applied to the stand-in; pushed as the level allows. `Pos Y = 0` and the screen edges need the stage's frame mapped onto the game's floor and walls: the spike's question |
| `LifeAdd`, `LifeSet`, `HitFallDamage`, `TargetLifeAdd` | The commit call, each as what it is |
| `NotHitBy`, `HitBy`, `HitFallSet`, `DefenceMulSet` | Applied to the stand-in |
| Sounds, shake, `PalFX`, angle | Sounds and shake play as the world's; the rest are offered as hints |
| `Pos`, `Vel`, `Facing`, `Life`, `Alive`, `Time`, `StateNo`, `GetHitVar`, `HitFall`, `HitShakeOver` | Its own values, as a character's |
| `StateType`, `MoveType` | From its states; attacking when the game says so |
| `Command` (throw escapes read the victim's input) | False, unless the game supplies an escape input |
| `Const` | Its synthetic table |
| `Name`, `AuthorName` | The body's node name; empty |

### The other direction: a foreign hit on the character

`apply_external_hit(request)` goes through the character's own rules: its invincibility and `HitOverride` apply,
it can guard, and the get-hit states and `GetHitVar` are the real ones. The request is its own record, not the
outgoing one reversed: damage in the game's units (the same factor), guard flags and hit flags whose defaults can
be guarded and can hit a lying character, the attacker's own pause, a contact point, and an id the answer carries
back (hit, guarded, missed). Options: `unblockable`; `ignore_invulnerability` for hazards; a hazard with no
attacker; and a way to **announce** an attack before it lands, without which the character cannot guard it.
A counter (`ReversalDef`) can answer a foreign attack only if that attack exists as a HitDef on the attacker's
stand-in while it is active: the announce call is what creates it. `apply_external_damage` remains as the blunt
tool, and the plan's 7.1 contract for it is still owed.

### What the game's author does

1. **Adds a `VibugenVictim` node as a child of the enemy and fills it in the Inspector**: the health property or
   the damage method, the level switches, the shape to take hurt geometry from, an optional reference life. This is
   the supported path. For damage alone, the enemy's script does not change.
2. **For knockback and holds, the enemy has to yield its movement.** The node can pause the enemy's processing
   while it is stunned or held, which is enough for a simple enemy; an enemy with its own state machine connects
   the node's `stunned`, `held` and `released` signals.
3. **A game with its own ability or damage system** implements the two calls itself and turns the hit into its own
   damage event.

**There is no guessing at run time** (the owner's decision). An agent or an editor action may look at an enemy,
propose a `VibugenVictim` node with what it matched, and add it; a person can then see and correct it.

## What step 1c is asked

When hit resolution is ported, **the victim is one whole entity and the hit code never reaches a concrete
character behind it**. In particular:

| | IKEMEN GO | Ask |
|---|---|---|
| Boxes | Every check ends in `getClsn` on the character, behind the animation gates (char.go 10419, 10459, 10295; 10484, 10485 in `clsnCheckSingle`; 10342) [read] | One place an entity's boxes come from, the gate included |
| Constants | Read from the victim's own character data in the hit check (11193, 11395 on) [read] | Through the entity |
| Damage | `computeDamage` on the victim (8667), defence applied before the cap and the knockout (8673) [read] | A method of the victim |
| Life | `lifeAdd` (8698) from the victim's turn (12058) [read]; `lifeSet`, `targetLifeAdd`, `HitFallDamage` and the round's own writes [read by reviewers] | Each life change goes through the entity and says what it is |
| States | `stateChange1(state, player)` in the hit check (10976) and `targetState` (8516) [read] | Whose states an entity runs stays an argument |
| Targets | An entity not being hit leaves its attacker's target list on its next update (12404) [read] | Kept as is |

This adds no line to the path between two characters. Step 1c lists anything else the hit check touches on the
victim when it reads the 900 lines.

**Step 1c.0's reading adds** (char.go 13432-13657, 10706-10790, 10792-11716, 12477-12673, read), on the victim: its
get-hit values (`ghv`, reset but for those that stack, then set from the HitDef); its HitOverride slots and the slot
chosen; its guard flag (`SCF_guard`) and `autoguard`, `noko`, `noguardko`; its state-change flags (`stchtmp`,
`acttmp`), which decide whether a `p2stateno` lands; its hitpause and `unhittabletime`; its juggle record
(`ghv.targetedBy`, read against the attacker's `airjuggle`); its target lists and the target buffer; `inguarddist`;
its state type, which `forcestand`, `forcecrouch` and `autoguard` change; its z extent (`sizeDepth`); and, for fast
recovery from lying down, its command buffer. Each is the entity's own field, read through the entity: none needs a
character behind it.

## What the platformer spike settles

The plan puts the first test at the end of Milestone 1. Its fixture is **five invented moves**, since nothing
from `kfm` can be committed and Bola has no bind: a paired throw in `kfm`'s shape (a throw-attribute attempt with
`hitflag = M-`, `p1stateno` and `p2stateno`; a bind and `TargetLifeAdd` state with its `!NumTarget` safety; victim
states ending in a fall); a strike with a custom reaction and its own damage; a zero-damage capture on a timer
with an absolute life set, as `Demi`; a `TargetState` after contact; and **a delayed capture whose opening HitDef
says nothing**: no `p1stateno`, no `p2stateno`, an ordinary attribute and its own damage, after which the attacker
changes state by its own triggers and only then issues `TargetState`, `TargetBind` and `TargetLifeAdd`, with no
`!NumTarget` way out. Each is run against a body at each of the three levels, with the attacker hit mid-bind, and
with the victim landing lower than the attacker. It needs vibugen's common states first.

**The delayed capture is the case the rule above does not reach** (found on 2026-12-12 in a commercial game's
character, run locally on stock IKEMEN GO against `kfm`; nothing of it is in the repository). Nothing in its HitDef
marks a capture, so it cannot miss at contact, and the hit rightly lands with its damage. With the later target
controllers then doing nothing, the victim walked free and the attacker played its capture alone for 654 more
ticks: it was idle at tick 814, the victim at 160, the target lost at 146. With the hit removed instead, the
attacker recovered by tick 81. Dropping the body from the target list does not help either: this attacker never
asks. So for a body that cannot be held there are three candidates, and Milestone 3 chooses among them on this
move (the spike ran Bola, who has no such move): **read the capture from the states**, at compile time (a HitDef whose own state, or the states it changes
to, issue `TargetState` or `TargetBind` on the target is a capture, and misses at contact); **say it per
attack**, in the character's manifest, with the compiler reporting each attack it could not classify; or **end the
attacker's state** when a target controller is refused, into its own recovery where it has one. A state that
merely contains a `TargetState` is not thereby a capture: a strike with an optional reaction must still land.

| Question | Positions | Settled by |
|---|---|---|
| Where a foreign body's hurt geometry enters | As boxes through `getClsn`, or a shape query that feeds the hit check, as plan D4 says | **Settled (the spike, 2026-12-26):** as boxes through `getClsn`, in rows, each as wide as the shape is at its widest there. With four rows a ball 40 across can be hit from up to 6.5 outside its edge, a square on its corner from up to 7; nothing of either is missed |
| Stand-ins as root players, or a list of their own | `enemy`, `enemynear` and `p2` only see player-type roots (char.go 14282 to 14293) [read], and `kfm`'s `.cmd` only attempts its throw when `p2` resolves to the body. But root players bring round flow, knockout and `NumEnemy` counting every slime | **Settled (the spike, 2026-12-26):** root players of the enemy's side, each with its own power (`World.power_share` off). They cost 65 to 70 us a tick each. The environment says which count as enemies, for `enemy`, `enemynear` and `p2` alike, and `NumEnemy` must ask it too when it is ported. A platformer has no round flow |
| Who moves a pushed or held body | The stand-in's integrator, or the game's physics given a velocity or pose | **Settled (the spike, 2026-12-26):** the body itself while it is free; the stand-in, by the level's rules for a character, from a hit or a hold until it has control again. Then the body gets its speed and goes on |
| The test for "this HitDef is a capture" | `p1stateno` or `p2stateno`; both together; or no damage with a throw attribute or no hit time; and for a capture made after contact, read from the states, said per attack, or the attacker's state ended on a refused target controller | The five moves |
| The stage's frame on a game's level | Where `Pos Y = 0` and the screen edges are for a custom state | The same runs |

## Out of scope here, named

- **Parity.** Promised for the fighting profile only. A stand-in's in-world half is checkable against IKEMEN GO;
  its pull and push are new behaviour with their own tests and a place in `docs/profile-tables.md`.
- **Power.** `getpower`, `givepower` and `TargetPowerAdd` act on the character's own meter; the game is told the
  amount.
- **A game not at 60 ticks a second.** Pull and push happen at the world's tick.
- **Teams and friendly fire.** Who is hostile to whom comes from the game's groups.
- **How a stand-in finds its world** when the character was dropped into a scene with no world of its own (plan
  D3): a group or metadata convention, to be written with the node.

## Still owed

- The census told apart into the three kinds of custom state, with helpers', ReversalDef's and computed captures
  counted, and the disputed `enemynear` row settled.
- The contract of `apply_external_damage` (plan 7.1).
