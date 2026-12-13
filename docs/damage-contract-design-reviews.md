# The damage contract proposal: record of the reviews

This file is the history of `docs/damage-contract-design.md`: what each round of reviews said, what is taken, what
isn't, and why. It is not needed to carry out the document. Section names refer to the document.

The review files are kept outside the repository and are not committed.

---

## 1. Round one (2026-12-11)

**State: taken on 2026-12-11**, with round two, as section 3 records.

Six reviews of the document at `a6bc169`, a short round (eight findings and about 150 lines each):

| Review | From | Note |
|---|---|---|
| `claude-opus-5.5-review.md` | Agent tool | Read the hit code; 54 tool uses |
| `claude-fable-5.2-review.md` | Agent tool | Read the 900 lines the document left as "located"; 67 tool uses |
| `gpt-6.2-sol-review.md` | Hermes, OpenRouter | Quotes nothing from the document, cites source by line throughout |
| `deepseek-flash-review.md` | Hermes, OpenRouter | |
| `gemini-4-hydrogen-review.md` | Hermes, OpenRouter | 72 lines |
| `gemini-4-neon-review.md` | Hermes, OpenRouter | |

No reviewer could check the census: all were told not to open the benchmark characters, so the document's counts
rest on this session's script alone. None named another review. The four external reviews cost $3.34.

**Status** below: **C** checked in source by this session on 2026-12-11; **R(n)** read in source by n reviewers,
not rechecked; **V** to verify, by the step or spike named.

### 1.1 Facts the document had wrong, or didn't know

| The document said | What was found | From | Status |
|---|---|---|---|
| The seam for step 1c is four methods on the victim | The box checks return false for a victim with no animation or current frame before `getClsn` is asked (char.go 10419, 10459, 10295). The hit check reads the victim's own constants (lie-down time 11193, KO velocities 11395 on) and writes about thirty get-hit fields, its state and move type, bind, sprite priority and PalFX. The victim's reaction is chosen in its own `tick` (12561 to 12625) | All six | C for the three gates and the two constant reads; R(4) for the rest |
| Life is compared inside the hit check, so the stand-in's life must change at once | Backwards. The hit check adds to `ghv.damage` against an unchanged life; life changes on the victim's own turn, and only if its move type is H or `keepstate` is set, otherwise the damage is dropped (12056 to 12060) | Opus, Fable, Sol, Hydrogen, Neon | C |
| | So a body that does not flinch would take no damage at all under the document's design | Hydrogen, Fable | C, follows from the line above |
| A stand-in's `computeDamage` applies no defence; the game applies resistances after | Defence is applied before the cap for a hit that may not kill, before the KO decisions and guard survival (8673 to 8676, 10874, 11382 to 11423). A resistance applied afterwards is too late for all of them. The document also lists `DefenceMulSet` as applied, which contradicts it | Opus, Fable, Hydrogen, Sol | C for 8673; R(3) |
| A body that cannot be held is throw-immune through `NotHitBy` | Refuses nothing in the common case. Bola's `Demi` is `attr = S, SP` with `p2stateno = 3021`: not a throw attribute. `TargetState` and `TargetBind` check no attribute | All six | C for `Demi` (hiper.sts 390, 403); R(3) for the target controllers |
| `SelfState` is the release | `Demi` leaves by `SelfState 5000` with `ctrl = 0`, in the air: the victim is expected to fall and lie down in its own common states. Release is when control returns | Fable, Opus, Hydrogen, Neon | C |
| "Attacker hit mid-throw" and "body freed while held": to read | A bound target whose binder is missing or was hit goes to its own state 5050 and the bind is cleared (12498 to 12505). A destroyed helper's targets are released in `destroy` (6772 to 6793) | Hydrogen, Sol, Fable, Opus | C for 12498; R(4) |
| (not said) | An entity that is not in move type H leaves its attacker's target list on its next update (12404 to 12406). A stand-in that does not flinch stops being a `target` at once | Hydrogen | C |
| A stand-in is "an ordinary entity" | `enemy`, `enemynear` and `p2` only see player-type entities, and `enemynear` only roots (14282 to 14293). So a stand-in has to be a root player, which brings round flow, KO, win type and life sharing with it, and makes `NumEnemy` count every slime | Opus, Deepseek, Hydrogen, Sol | C for the filter; R(2) for the consequences |
| `p2getp1state` 0: "not counted reliably" | It is true whenever `p2stateno` is written (bytecode.go 7664 to 7666), and 0 only where the author writes 0. A missing state gives an empty state, not an ordinary hit | Opus, Sol | C for the default |
| `ChangeAnim2` and `ChangeAnim`: "the animation's time still runs" | With no animation table of its own, `ChangeAnim` returns early, `AnimTime` reads 0 and `AnimElemTime` is undefined: custom states that wait on them never end | Hydrogen, Neon | R(2) |
| The stand-in's position and velocity are pushed | The stand-in's values are in pixels a tick in the state owner's coordinate space, rescaled on the state change (6574 to 6614); the game's are in its own units and its own physics. Two integrators on one body | Hydrogen, Sol, Neon, Deepseek | R(2) for the rescale |
| Boxes "from the body's collision shape, as boxes" | Plan D4 already says a hit on a foreign body is decided by a shape query; axis-aligned boxes cannot hold a circle or a rotated shape | Sol, Hydrogen, Neon | C (the plan's D4) |
| The citation "`clsnCheck` (10484, 10485)" | Those lines are in `clsnCheckSingle` | Opus, Sol | R(2) |

### 1.2 Recommended: take

| Change | From |
|---|---|
| **The stand-in is a whole character**: an entity with its own synthetic character data (constants, a few timed animations, a size), running vibugen's own common states for get-hit, fall and lie-down. That passes the animation gates, answers the constant reads, gives `ChangeAnim` something to change to, and makes its in-world behaviour checkable against the oracle like any character | Opus, Fable, Deepseek, Hydrogen |
| **Two calls, not one.** A query at the hit check: the game can refuse the hit, guard it, or give its resistance, and the answer feeds defence, the kill cap and the KO decision. Then a commit when life changes. No side effects in the query; no call back into the tick from either | Fable, Sol, Hydrogen, Neon, Deepseek |
| **Life operations carry what they are**: an ordinary hit, fall damage, a signed add, an absolute set (`Demi`'s). The game may treat a set differently from a hit | Sol, Fable, Deepseek, Opus, Hydrogen |
| **Refusing a hold** is done where the hold is made: a body that does not grant it never enters the attacker's states (`p2stateno`, `TargetState` and `TargetBind` do nothing to it) and takes the hit as an ordinary one. The throw-attribute `NotHitBy` goes | All six |
| **Release is when control returns**, not `SelfState`. A hold is a lease the game can see: acquired, running, released once, whatever ends it | Sol, Fable, Hydrogen |
| **Capabilities are finer and can change during play**: knockback and hitstun apart, so armour is expressible; invulnerable, guarding and attacking pulled each tick | Hydrogen, Opus, Sol, Deepseek |
| **"No script on the enemy changes" is true for damage only.** Knockback and holds need the enemy to yield its movement; the page says so and offers a signal or a pause of the node's processing | Hydrogen, Fable, Deepseek |
| **The hit record gains**: a hit id and move identity, the contact point, the source (helper or projectile) apart from the instigator, and velocities in the game's units as well as MUGEN's | Sol, Hydrogen, Fable, Opus, Neon |
| **`apply_external_hit` gets its own request**, not the outgoing record reversed: guard flags and hit flags with defaults that can be guarded and can hit a lying character, a way to announce an attack before it lands so the character can guard, an answer the caller can match to its request, and a hazard with no attacker | Opus, Fable, Sol, Neon, Hydrogen |
| **What step 1c is asked**: the victim is one whole entity and the hit code never reaches a concrete character behind it; the animation gate, the constants and the life operations' source are named in the ask | All six |
| **A synthetic throw fixture** for the spike: nothing from `kfm` can be committed, and `Demi` is a special hit, not a throw | Fable |
| The edges the source settles (binder hit or missing, helper destroyed) replace the "to read" lines; the watchdog stays for a state with no way out | Hydrogen, Sol, Fable |

### 1.3 Recommended: take in part

| Suggestion | From | What to take |
|---|---|---|
| A lighter "target record" for bodies that only take damage, with the full stand-in only under a hold | Sol | One mechanism, the whole-character stand-in, but a damage-only body never leaves its idle state and costs little. Two kinds of record would double what has to be tested |
| The game's resistance becomes the stand-in's defence | Opus | Yes as what the query returns for the hit in hand; not a number the game must keep in step |
| The stand-in's integer life is the authority, re-synced only when the game changes its health | Opus | The game's health stays the authority (the owner's question was about games with their own systems); the stand-in carries the remainder so small hits are not lost to rounding (Fable, Sol) |

### 1.4 Recommended: not take

| Suggestion | From | Why not |
|---|---|---|
| Decide in this page that hurt boxes default to an `Area2D`, or that held bodies move by `move_and_collide` | Opus | Both are the platformer spike's questions (plan D4); the page lists them as inputs to it |
| Suppress `exitTarget` for targets that do not flinch | Hydrogen | It changes the path between two characters. With the whole-character stand-in and hitstun apart from knockback, a hit body is in move type H without being moved |

### 1.5 Reviewer claims that did not hold

None found among those checked. Not checked: Fable's statement that `Demi` uses no `TargetBind` or `TargetState`.

### 1.6 Disagreements a test decides

| Question | Positions | Decided by |
|---|---|---|
| Where a foreign body's hurt geometry enters | Through `getClsn` as boxes (the document; Fable: that already answers D4's question) against a shape query that feeds the hit check (Sol, Hydrogen, Neon: D4 says so) | The platformer spike, with a circle and a rotated shape among its bodies |
| Stand-ins as root players, or a list of their own | Root players are what the redirects see (Opus, Deepseek); a separate, bounded list keeps `NumEnemy` and `enemynear` sane with many enemies and keeps them out of round flow (Hydrogen, Sol) | The spike, with several enemies near one character; settled before 1b ports round flow if it touches it (Opus) |
| Who moves a held or knocked-back body | The stand-in's integrator, pushed (the document) against the game's own physics given a velocity or a target pose (Hydrogen, Sol, Neon, Fable) | The spike: a throw against a wall and off a ledge |

### 1.7 Decisions for the owner

| # | Question | For | This session's recommendation |
|---|---|---|---|
| 1 | **The default health mapping.** The document: each body declares a reference life, default 1,000, so every body dies to about a fighter's worth of damage unless tuned. Against: one factor for the whole game (MUGEN damage to game damage) as the default, so the game's own health differences survive untouched, with reference life as a per-body override | The world factor: Hydrogen, Neon, Fable, Deepseek. Reference life kept as the knob: all | **Change to the world factor as default**, reference life as the override. The document's default would erase a game's own balance |
| 2 | **Finding enemies with no vibugen node.** The document: also wrap bodies in a group by guessing method and property names at run time. Against: guessing can call the wrong method or skip a shield; offer it only as a tool that adds a visible, editable `VibugenVictim` node | No guessing at run time: Sol, Opus. Damage-only guessing kept: Hydrogen, Neon, Fable, Deepseek | **No guessing at run time**; the agent or an editor action adds the node, which a person can see and correct |
| 3 | **A hit that would capture, on a body that cannot be held.** It lands as an ordinary hit with its own damage and loses what the capture would have done (`Demi` does its HitDef damage and no halving); or it misses outright | Ordinary hit: Hydrogen, Fable. Miss, by IKEMEN GO's own HitOverride rule: Opus. Decide per hit at admission: Sol | **Ordinary hit**, and a miss only for a HitDef with a throw attribute, which is how a throw-immune opponent already behaves |

The document's decisions 1, 4 and 5 stand with every reviewer's yes, in the changed form of 1.2: the stand-in as a
whole character, `apply_external_hit` with its own request, and step 1c's ask widened.

---

## 2. Round two (2026-12-11): the same proposal against real characters

**State: taken on 2026-12-11**, as section 3 records.

Round one's reviewers were kept from the benchmark characters; the owner pointed out that keeping the reviews out
of the public repository would have been the better protection. This round let five reviewers read the characters
and write outside the repository. Their files name characters and quote them, and are not here; this section
names none but Bola and `kfm`.

| Review | From | Note |
|---|---|---|
| Opus | Agent tool | Counted with a text parser of its own over 51 character folders |
| Fable | Agent tool | The same, its own parser, 51 characters; read most examples as its parser's print of a controller |
| Sol | Hermes, OpenRouter | Reconstructed the 47 and recounted |
| Hydrogen | Hermes, OpenRouter | Counted over 50 by search |
| Deepseek | Hermes, OpenRouter | Counted over 49 by search |

The three external reviews cost $3.03. Nothing in the characters' folders or IKEMEN GO's source changed.

### 2.1 Facts the document had wrong, or didn't know

| The document said | What was found | From | Status |
|---|---|---|---|
| A census of 47 characters | **`kfm` is not in it.** The census took the first `.def` of each folder, and `kfm`'s first is a storyboard with no states. So the spike's named test case was never counted. Two characters IKEMEN GO refuses are also out, and Bola is in twice (two versions) | Opus, Fable, Sol | C for `kfm` (its folder's first `.def` is `ending.def`); R(2) for the rest |
| The counts | They reproduce on the same set to within one or two a row | Opus, Fable, Sol, Hydrogen | R(4). Deepseek finds the `enemynear` row too high (38 characters mention `enemynear` at all, against 41); the other three reproduce it |
| (not said) | The 47 are not 47 independent designs: 31 of the 51 come from two authors' templates, about 16 lineages in all | Fable | R(1) |
| `p2getp1state` 0: not counted reliably | No character writes 0 | Opus, Fable | R(2) |
| "Custom states the victim runs" as one kind of thing | Three kinds: holds that bind the victim; custom reactions that bind nothing (a launch, a special fall); and rewrites from the attacker's always-run states keyed on the victim's own state number. The census also missed captures made by helpers, through a ReversalDef, through computed state numbers, and `TargetState` issued from always-run states with no hit announcing it | Opus, Fable, Sol, Hydrogen | R(4) |
| `Demi` "does its HitDef damage and no halving" as an ordinary hit (1.7, decision 3) | `Demi`'s HitDef has no damage at all, and it is thrown by a helper that destroys itself long before the victim's 100 ticks end. As an ordinary hit `Demi` does nothing; and a watchdog keyed on "no attacker holds it as a target" would cut it short | Opus, Fable, Deepseek | C (hiper.sts 319 to 403: a helper, no `damage` line) |
| A capture can land as an ordinary hit (1.7, decision 3) | A throw's HitDef usually has no damage, no velocity and no hit time, and its `p1stateno` fires on contact anyway (char.go 11652): the attacker plays its throw against a body that is not there, and its own safety (`!NumTarget`) stays quiet because the body is in its target list | All five | C for 11652; R(3) for the counts (221 of 242 throw HitDefs with no damage: Fable; 171 of 175 with no ground velocity: Deepseek) |
| Missing every capture is safe | It throws away the damage of the many `p2stateno` hits that are strikes or projectiles with a custom reaction attached (about 100 HitDefs) | Fable, Hydrogen, Sol | R(3) |
| `kfm`'s throw as the spike's case | Whether `kfm` attempts the throw at all is decided in its `.cmd` by `P2BodyDist`, `P2StateType` and `P2MoveType`: `p2` has to resolve to the stand-in or the throw never comes out | Opus | R(1) |
| Bola as the committable case | Bola has no `TargetState`, `TargetBind`, `TargetLifeAdd` or `TargetFacing`: nothing committable runs those controllers | Fable (and 1.5's open point: confirmed) | R(2) |

### 2.2 Recommended: take

| Change | From |
|---|---|
| The census is rerun with `kfm` in, one Bola, the set and its lineages stated, and the three kinds of custom state told apart | Opus, Fable, Sol |
| **Three levels, not "held or not"**: a body that only takes damage; one that can be pushed, on which custom reactions that bind nothing run; one that can be held, on which binds run too. `TargetBind` and `BindToTarget` are what "be held" gates | Opus, Sol, Hydrogen |
| What each target controller does to a body that refuses (`TargetLifeAdd`, `TargetFacing`, `TargetPowerAdd`, `TargetVelSet`, `BindToTarget`) is written down; `TargetLifeAdd` is in 40 or more characters | Fable, Opus, Hydrogen |
| A hold's watchdog does not key on the attacker's target list (`Demi`'s helper is gone by then); a custom state's own timer is a normal exit | Fable, Deepseek |
| The stand-in needs the stage's frame: custom states treat `Pos Y = 0` as the floor (48 characters) and the screen edges as walls, and set absolute positions | Opus, Fable, Sol |
| `Pause` and `SuperPause` issued in a hold stop the stand-in and not the game's body: the page says what the game is told | Opus, Fable, Sol |
| `snap`, `p2facing` and the target-facing controllers write position and facing on ordinary hits; facing joins what is pushed | Opus |
| A ReversalDef (35 characters) can never answer `apply_external_hit` unless the foreign attack exists as a HitDef on the attacker's stand-in: the page says so, and which it chooses | Opus, Fable, Hydrogen |
| The character killing the body mid-hold is an edge of its own | Fable |
| **The spike's fixture is more than one throw**: a paired throw in `kfm`'s shape (an attempt HitDef with a throw attribute, `hitflag = M-`, `p1stateno` and `p2stateno`; a bind and `TargetLifeAdd` state with its `!NumTarget` safety; victim states ending in a fall); a strike with a custom reaction and its own damage; a zero-damage capture on a timer with an absolute life set, as `Demi`; a `TargetState` after contact. Run holdable and not, with the attacker hit mid-bind, and with the victim landing lower than the attacker. It needs vibugen's common states first | All five |

### 2.3 Reviewer claims that did not hold

| Claim | From | What was found |
|---|---|---|
| The `enemynear` row cannot be right | Deepseek | Three other recounts reproduce it. Not rechecked by this session: left as disputed, to be settled by the rerun census |

### 2.4 Disagreements a test decides

| Question | Positions | Decided by |
|---|---|---|
| The exact rule for when a capture misses | By the engine's own rule, on `p1stateno` or `p2stateno` (Deepseek, Opus); only paired captures, `p1stateno` with `p2stateno` (Sol); by what the HitDef carries: no damage and a throw attribute or no hit time (Fable) | The spike's fixture, on each of the four shapes in 2.2 |

### 2.5 Decision for the owner, replacing decision 3 of 1.7

This session's recommendation in 1.7 (land as an ordinary hit, miss only on a throw attribute) is withdrawn: every
reviewer shows it wrong, and so is "miss everything".

| # | Question | For | This session's recommendation |
|---|---|---|---|
| 3 | **A capture on a body that cannot be held.** (a) It **misses at the moment of contact**, by IKEMEN GO's own rule for a refused capture, so the attacker's own recovery plays, as against a throw-immune opponent; a strike that only attaches a custom reaction still lands with its damage. (b) Everything lands as an ordinary hit. (c) Everything with a custom state misses | (a), in one form or another: all five. (b) and (c): none | **(a)**, with the three levels of 2.2: reactions that bind nothing run on any body that can be pushed; a paired capture needs a body that can be held, and otherwise misses. The exact test for "paired capture" is 2.4's, for the spike |

Decisions 1 and 2 of 1.7 are untouched by this round.

---

## 3. The owner's answers, and where it went (2026-12-11)

### 3.1 The owner's answers

Asked the three decisions as they stood after round two (1.7's 1 and 2, and 2.5's 3), each with this session's
recommendation, the owner answered: "Alright I approve the 3 decisions with your recommendations then". So: the
default health mapping is one factor for the whole game, with reference life as a per-body override; there is no
guessing of an enemy's damage method at run time; a capture on a body that cannot be held misses at contact.

Before answering, the owner asked: "But those things in the contract be easily configurable, right? For example
maybe we have a node that you add to your enemies where you configure it it can be thrown". That is the
`VibugenVictim` node, and the document now puts its switches first.

On round one's ban on reading the characters, the owner: "Keeping reviews out of public repos would have been
smarter than telling reviewers to not look at code." Round two was run that way.

### 3.2 Where it went in the document

| What | Now in |
|---|---|
| The census: `kfm` in, one Bola, 48 characters, the lineages, the three kinds of custom state (1.1, 2.1) | "What the characters actually do" |
| The stand-in is a whole character with synthetic data and vibugen's common states (1.1, 1.2) | "The design: a stand-in character for every foreign body" |
| Three levels; knockback and hitstun apart; switches changeable in play (1.2, 2.2) | "Three levels of what a body allows" |
| Decision 3: a capture misses at contact; what the target controllers do to a body that refuses (2.2, 2.5) | The same section |
| Two calls, the query and the commit; life operations say what they are; the hit record's new fields (1.1, 1.2) | "What crosses outward" |
| Decision 1: one factor for the game, reference life as the override, the carried remainder (1.3, 1.7) | "Life" |
| A hold is a lease; release when control returns; the watchdog not keyed on the target list; the settled edges; pauses (1.1, 1.2, 2.2) | "A hold is a lease" |
| `ChangeAnim` on a stand-in; the stage's frame; facing pushed (1.1, 2.2) | "What a stand-in answers" and "Each world tick" |
| `apply_external_hit` as its own request; the announce call; ReversalDef (1.2, 2.2) | "The other direction" |
| Decision 2: no guessing at run time; "no script changes" true for damage only (1.2, 1.7) | "What the game's author does" |
| The wider ask of step 1c, with the corrected citation (1.1, 1.2) | "What step 1c is asked" |
| The four-move fixture; the questions a test decides (1.6, 2.2, 2.4) | "What the platformer spike settles" |
| How a stand-in finds its world (Hydrogen, round one) | "Out of scope here, named" |

Settled by this session while folding, covered by no review and no answer, and so proposals:

- `TargetLifeAdd` still damages a body that refuses a hold. Fable and Opus asked for a rule; this one follows
  "takes damage is required".
- The watchdog applies only to custom states with no bind.
- The stock `VibugenVictim` node answers the query with "accept, no resistance".

Not done, and listed in the document's "Still owed": the census split into the three kinds, with the disputed
`enemynear` row; the plan's own text (7.1, 7.5, D4).

---

## 4. A finding after the rounds (2026-12-13)

Not a review round. A separate investigation on stock IKEMEN GO, run locally on a commercial game's character
against `kfm` (nothing of it is in the repository), found a capture that neither round's patterns cover as a rule:
the opening HitDef has no `p1stateno` and no `p2stateno`, and the attacker reaches its capture states by its own
triggers before issuing `TargetState` and `TargetBind`. This session recomputed the figures from the investigation's
three traces: with the target controllers disabled the target is lost at tick 146, the victim is idle at 160 and
the attacker only at 814; with the hit disabled the attacker is idle at 81; unchanged, the hold runs to the
victim's knockout.

Round two's 2.2 had "a `TargetState` after contact" among the fixture's moves, and 2.4 left the test for a capture
to the spike. What is new is the evidence that "the target controllers do nothing" leaves the attacker alone in
its capture for hundreds of ticks, and that neither the miss at contact nor a dropped target reaches this shape.

Where it went in the document: "What the platformer spike settles" has a fifth move and three candidate rules for
it. The owner's decision 3 (a capture on a body that cannot be held misses at contact) is unchanged; this is the
case where what counts as a capture cannot be read from the HitDef.
