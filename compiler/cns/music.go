// ----------------------------------------------------------------------------
// Music system – overview
// ----------------------------------------------------------------------------
//
// Goal
// -----
// Normalize configured BGM sources from screenpack/motif, stage, storyboard,
// select.def, and Lua launch parameters into one runtime type. Lua playBgm
// may also play an explicitly supplied file directly.
//
// Core type
// ---------
// Music is a map[string][]*bgMusic keyed by a *prefix* (e.g. "", "title",
// "round1", "life", "victory", "final", ...). Each key holds a list
// of candidate tracks with playback options. Read() randomly picks one entry
// for the prefix and returns the resolved file and options. Play() delegates
// to Read() and opens the BGM.
// Automatic in-match playback uses rollbacked matchSelection state instead.
//
// Where values come from (all normalized into Music struct)
// --------------------------------------------------
// • Motif / Screenpack (system.def [Music])
//   Parsed by iniutils.parseMusicSection() during loadMotif().
//   Stored in sys.motif.Music.
//
// • Stage (stage.def [Music])
//   Parsed by parseMusicSection() into the stage definition.
//   Stored in sys.stage.music.
//
// • Storyboard (per-scene bgm, declared under [Scene X])
//   Each scene section is parsed into its own Scene[X].Music map.
//   The ordinary scene BGM uses the empty prefix "".
//   Stored in sys.storyboard.Scene[X].Music
//
// • select.def – character parameters (Lua addChar)
//   script.go passes raw "k=v" params via AppendParams(...).
//   Stored in the sys.sel.charlist[X].music
//
//
// • select.def – stage parameters (Lua addStage):
//   script.go passes raw "k=v" params via AppendParams(...).
//   Stored in the sys.sel.stagelist[X].music
//
// • launchFight (Lua loadStart):
//   script.go passes raw "k=v" params via AppendParams(...).
//   Stored in sys.sel.music
//
// Multiple candidates
// -------------------
// • In motif and stage [Music] and storyboard [Scene X] sections: multiple
//   candidates for the same prefix are declared as comma-separated lists on a
//   single key, e.g.:
//       title.bgm        = a.mp3, b.mp3, c.mp3
//       title.bgm.volume = 100,100,90
//   parseMusicSection() splits by comma and pairs values by index into
//   Music["title"].
//
// • In select.def / Lua params (AppendParams): each "<prefix>.bgmusic=" or
//   "<prefix>.music=" starts a new candidate for that prefix; subsequent
//   "<prefix>.bgm*" fields update the most recently created candidate.
//
// NOTE: select_params.go additionally supports "music=path vol loopstart loopend"
// by expanding it into the above "<prefix>.bgm*" keys before calling AppendParams.
//
// Accepted naming
// ---------------
// parseMusicSection accepts bgm/bgmusic and both dotted and compact option
// names, such as bgm.loop/bgmloop and bgm.volume/bgmvolume.
// AppendParams accepts bgmusic/music and compact bgm* option names.
//
// Prefix handling
// ---------------
// The last recognized ".bgmusic", ".music", or ".bgm" anchor separates the
// prefix from the field, allowing dots inside prefixes. Prefix dots are
// flattened to underscores. When no prefix is present the empty key "" is used.
//
// Resolution order (per character)
// --------------------------------------------
// The final playable list is computed and stored per character slot so that
// stage parameters add candidates to the stage definition. Character and
// launch parameters can replace corresponding candidates by index.

// During resetRound(), updateMusicMaps() does the following for each non-empty
// character slot:
// • 1. Clear
//   sys.cgi[i].music = make(Music)
// • 2. Base: stage.def [Music]
//   sys.cgi[i].music.Append(sys.stage.music)
// • 3. select.def stage params (addStage)
//   sys.cgi[i].music.Append(sys.stage.si().music)
// • 4. select.def character params (addChar)
//   Override all prefixes when CharParamMusic is enabled;
//   otherwise apply only the character's "victory" prefix.
//   sys.cgi[i].music.Override(p[0].si().music)
// • 5. launchFight params (loadStart) – last word
//   sys.cgi[i].music.Override(sys.sel.music)
//
// Runtime selection
// -----------------
// During a match, Music.act() reacts to state and tries to play a suitable
// prefix in this order:
// • round start: "final", then optionally "round<sys.match>", then
//   "round<sys.round>", then the empty prefix
// • low life (team leader): "life"
// • victory (decisive, winner alive): "victory"
// tryPlay() checks if a prefix has a defined track, reuses or chooses its
// rollbacked match candidate, resolves the path, and opens it when needed.
// Generic Play() callers choose a candidate through Read().
//
// ----------------------------------------------------------------------------

package main

type MusicSource int32

const (
	MS_Match        MusicSource = iota // final, per-character, merged list (sys.cgi[i].music)
	MS_StageDef                        // stage.def [Music]
	MS_CharParams                      // select.def character params (Lua addChar)
	MS_StageParams                     // select.def stage params (Lua addStage)
	MS_LaunchParams                    // launchFight params (Lua loadStart)
	MS_Motif                           // system.def [Music] in the motif/screenpack
)
