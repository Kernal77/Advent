// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file defines the core data model of the port. The original game keeps
// its tables in FORTRAN COMMON blocks and fixed-size arrays; the Go version
// keeps the same numeric identifiers so that every rule in advent.for can be
// translated without introducing off-by-one errors.
//
// Indexing conventions preserved from the original source:
//   - Rooms and objects are 1-based.
//   - Room 0 means "nowhere".
//   - PLACE == 0 means an object is nowhere or destroyed.
//   - PLACE == -1 means an object is carried by the player.
//   - FIXED == 0 means an object is movable, FIXED == -1 means it is fixed in
//     one place, and FIXED > 0 is the second location of a two-sided object.

import (
	"bufio"
	"io"
	"math/rand/v2"
	"os"
	"time"
)

// Array sizes and gameplay limits from the DATA statement in advent.for.
const (
	// MaxRooms is LOCSIZ, the number of locations supported by the source.
	MaxRooms = 150

	// MaxMessageWords is LINSIZ, the capacity of the packed message table.
	MaxMessageWords = 9650

	// MaxObjects is the number of object slots, including unused ones.
	MaxObjects = 100

	// MaxTravel is TRVSIZ, the capacity of the decoded travel table.
	MaxTravel = 750

	// MaxVocabulary is TABSIZ, the capacity of the vocabulary table.
	MaxVocabulary = 300

	// MaxActionVerbs is VRBSIZ, the number of action verbs.
	MaxActionVerbs = 35

	// MaxRandomMessages is RTXSIZ, the number of section 6 messages.
	MaxRandomMessages = 205

	// MaxClasses is CLSMAX, the number of player classifications.
	MaxClasses = 12

	// MaxHints is HNTSIZ, the number of hint slots.
	MaxHints = 20

	// MaxMagicMessages is MAGSIZ, the number of section 12 messages.
	MaxMagicMessages = 35

	// FirstTreasure is the first object number treated as a treasure.
	FirstTreasure = 50

	// MaxTreasures is MAXTRS, the last object number treated as a treasure.
	MaxTreasures = 79

	// MaxDwarves includes the five ordinary dwarves and the pirate.
	MaxDwarves = 6

	// DwarfCount is the number of ordinary dwarves; dwarf 6 is the pirate.
	DwarfCount = 5

	// CarryLimit is the maximum number of objects the player may carry.
	CarryLimit = 7
)

// Object IDs from advent.for and section 4 of advent.dat.
//
// These values index Database.Objects as well as Game.Place, Game.Fixed, and
// Game.Prop. The companion constants ObjRod2, ObjPlant2, and ObjTroll2 are the
// second halves of two-sided objects and must remain consecutive to their
// primaries, exactly as required by the original source.
const (
	ObjKeys       = 1  // KEYS
	ObjLamp       = 2  // LAMP
	ObjGrate      = 3  // GRATE
	ObjCage       = 4  // CAGE
	ObjRod        = 5  // ROD
	ObjRod2       = 6  // ROD, the second (immovable) rod
	ObjSteps      = 7  // STEPS
	ObjBird       = 8  // BIRD
	ObjDoor       = 9  // DOOR
	ObjPillow     = 10 // PILLOW
	ObjSnake      = 11 // SNAKE
	ObjFissure    = 12 // FISSURE
	ObjTablet     = 13 // TABLET
	ObjClam       = 14 // CLAM
	ObjOyster     = 15 // OYSTER
	ObjMagazine   = 16 // MAGAZINE
	ObjDwarf      = 17 // DWARF
	ObjKnife      = 18 // KNIFE
	ObjFood       = 19 // FOOD
	ObjBottle     = 20 // BOTTLE
	ObjWater      = 21 // WATER
	ObjOil        = 22 // OIL
	ObjMirror     = 23 // MIRROR
	ObjPlant      = 24 // PLANT
	ObjPlant2     = 25 // PLANT, the second (immovable) plant
	ObjStalactite = 26 // STALACTITE
	ObjShadow     = 27 // SHADOW
	ObjAxe        = 28 // AXE
	ObjDrawing    = 29 // DRAWING
	ObjPirate     = 30 // PIRATE
	ObjDragon     = 31 // DRAGON
	ObjChasm      = 32 // CHASM
	ObjTroll      = 33 // TROLL
	ObjTroll2     = 34 // TROLL, the second (immovable) troll
	ObjBear       = 35 // BEAR
	ObjMessage    = 36 // MESSAGE
	ObjVolcano    = 37 // VOLCANO
	ObjVending    = 38 // VENDING MACHINE
	ObjBatteries  = 39 // BATTERIES
	ObjCarpet     = 40 // CARPET
	ObjNugget     = 50 // NUGGET
	ObjDiamonds   = 51 // DIAMONDS
	ObjBars       = 52 // BARS
	ObjJewelry    = 53 // JEWELRY
	ObjCoins      = 54 // COINS
	ObjChest      = 55 // CHEST
	ObjEggs       = 56 // EGGS
	ObjTrident    = 57 // TRIDENT
	ObjVase       = 58 // VASE
	ObjEmerald    = 59 // EMERALD
	ObjPyramid    = 60 // PYRAMID
	ObjPearl      = 61 // PEARL
	ObjRug        = 62 // RUG
	ObjSpices     = 63 // SPICES
	ObjChain      = 64 // CHAIN
)

// Action verb IDs from section 4 of advent.dat, ordered exactly as the
// dispatch tables at advent.for labels 4080 and 4090.
const (
	VerbTake       = 1  // TAKE / CARRY
	VerbDrop       = 2  // DROP / RELEASE / THROW AWAY
	VerbSay        = 3  // SAY / CHANT / SING
	VerbOpen       = 4  // OPEN / UNLOCK
	VerbNothing    = 5  // NOTHING
	VerbLock       = 6  // LOCK / CLOSE
	VerbLight      = 7  // LIGHT / ON
	VerbExtinguish = 8  // EXTINGUISH / OFF
	VerbWave       = 9  // WAVE / SHAKE / SWING
	VerbCalm       = 10 // CALM / PLACATE / TAME
	VerbWalk       = 11 // WALK / GO / FOLLOW
	VerbKill       = 12 // ATTACK / KILL / FIGHT
	VerbPour       = 13 // POUR
	VerbEat        = 14 // EAT / DEVOUR
	VerbDrink      = 15 // DRINK
	VerbRub        = 16 // RUB
	VerbThrow      = 17 // THROW / TOSS
	VerbQuit       = 18 // QUIT
	VerbFind       = 19 // FIND / WHERE
	VerbInventory  = 20 // INVENTORY
	VerbFeed       = 21 // FEED
	VerbFill       = 22 // FILL
	VerbBlast      = 23 // BLAST / DETONATE
	VerbScore      = 24 // SCORE
	VerbFoo        = 25 // FEE / FIE / FOE / FOO
	VerbBrief      = 26 // BRIEF
	VerbRead       = 27 // READ / PERUSE
	VerbBreak      = 28 // BREAK / SHATTER
	VerbWake       = 29 // WAKE / DISTURB
	VerbSuspend    = 30 // SUSPEND / PAUSE / SAVE
	VerbHours      = 31 // HOURS
)

// Room IDs used by the game rules. The full room text lives in advent.dat;
// only the rooms referenced directly by advent.for are named here.
const (
	LocEndOfRoad          = 1   // End of road, outside the building
	LocHill               = 2   // Hill in the forest
	LocBuilding           = 3   // Well house, the player's home base
	LocValley             = 4   // Valley beside the stream
	LocSlit               = 7   // Two-inch slit in the rock
	LocDepression         = 8   // Depression with the steel grate
	LocSmallChamber       = 9   // Chamber beneath the grate
	LocDebrisRoom         = 11  // Debris room with the XYZZY note
	LocHallOfMists        = 15  // Hall of Mists
	LocShellRoom          = 105 // Shell room, where the clam's pearl appears
	LocFissureEast        = 17  // East bank of the fissure
	LocHallOfMountainKing = 19  // Hall of the Mountain King
	LocY2                 = 33  // "Y2" room
	LocWittsEnd           = 108 // Witt's End
	LocPirateLair         = 114 // Dead end used for the pirate's chest
	LocRepositoryNE       = 115 // Northeast end of the repository
	LocRepositorySW       = 116 // Southwest end of the repository
	LocMazeDeadEnd        = 140 // Second maze dead end
)

// Message is one logical database message. The original stores messages as
// consecutive lines in LINES and prints them through SPEAK; each element here
// is one such line. Keeping lines separate preserves the source blank-line
// behavior and makes output tests straightforward.
type Message []string

// VocabClass is the high-order part of a vocabulary code (KTAB / 1000).
type VocabClass int

const (
	// VocabMotion is a motion verb whose ID selects a travel entry.
	VocabMotion VocabClass = 0

	// VocabObject is an object name.
	VocabObject VocabClass = 1

	// VocabAction is an action verb numbered like ACTSPK.
	VocabAction VocabClass = 2

	// VocabSpecial is a section 6 special-case word.
	VocabSpecial VocabClass = 3
)

// Location holds the immutable data for one room, corresponding to LTEXT,
// STEXT, COND, and KEY in advent.for. Per-game mutable data such as ABB and the
// ATLOC/LINK list lives on Game.
type Location struct {
	// Number is the original 1-based room ID.
	Number int

	// LongDescription is LTEXT, the full description, one element per line.
	LongDescription Message

	// ShortDescription is STEXT, the abbreviated description. Not every room
	// has one.
	ShortDescription Message

	// Conditions is COND: a bit mask for lighting, liquid type, pirate
	// access, and hint areas. The special value 2 marks forced motion.
	Conditions int

	// TravelStart is KEY: the 1-based index into Database.Travel of this
	// room's first exit, or 0 when the room has no exits.
	TravelStart int
}

// Object holds the immutable data for one object, corresponding to PLAC,
// FIXD, and PTEXT in advent.for. Runtime placement and state live in
// Game.Place, Game.Fixed, and Game.Prop.
type Object struct {
	// Number is the original 1-based object ID.
	Number int

	// Inventory is the section 5 inventory message (PTEXT base).
	Inventory Message

	// States contains the PSPEAK property descriptions. Index 0 is the
	// description used when Prop is 0; index n is used when Prop is n. The
	// original requires these messages to be stored consecutively.
	States []Message

	// InitialPlace is PLAC, the object's starting room, or 0 for none.
	InitialPlace int

	// InitialFixed is FIXD: 0 for a movable object, -1 for an immovable one,
	// and the second room ID for a two-sided object.
	InitialFixed int
}

// TravelEntry is one decoded entry from the TRAVEL array. The original packs
// an entry as NEWLOC*1000+keyword, where Condition is NEWLOC/1000 and
// Destination is NEWLOC%1000.
type TravelEntry struct {
	// From is the source room of the motion.
	From int

	// Verb is the motion keyword tested against the vocabulary.
	Verb int

	// Condition is the M value of the packed entry:
	//   0       unconditional
	//   1..99   attempted with that percentage probability
	//   100     unconditional, but forbidden to dwarves
	//   101..200 requires carrying Condition-100
	//   201..300 requires being at Condition-200
	//   301+    requires Prop[Condition%100] != Condition/100-3
	Condition int

	// Destination is the N value of the packed entry:
	//   <= 300      room to enter
	//   301..500    special travel routine (N-300)
	//   > 500       print random message N-500 and stay put
	Destination int
}

// VocabEntry is one word from section 4 of advent.dat. Code is the raw KTAB
// value, so Class returns the word type and ID returns the 1-based identifier
// within that class.
type VocabEntry struct {
	// Word is the vocabulary key from section 4. Lookups compare the first five
	// characters of normalized player input while the parser retains the full
	// input word for error messages.
	Word string

	// Code is KTAB: Class()*1000 + ID().
	Code int
}

// Class returns the vocabulary class encoded in Code.
func (v VocabEntry) Class() VocabClass {
	return VocabClass(v.Code / 1000)
}

// ID returns the 1-based identifier encoded in Code.
func (v VocabEntry) ID() int {
	return v.Code % 1000
}

// Hint is one entry from section 11 of advent.dat, corresponding to the static
// columns of HINTS. Per-game counters and flags live on Game.
type Hint struct {
	// Number is the hint number, which also selects the COND bit.
	Number int

	// TurnThreshold is the number of turns the player must spend in the hint
	// area before the hint is offered.
	TurnThreshold int

	// Points is the score penalty for accepting the hint.
	Points int

	// Question is the section 6 message number asking whether to reveal the
	// hint.
	Question int

	// Answer is the section 6 message number containing the hint text.
	Answer int
}

// PlayerClass is one entry from section 10 of advent.dat, corresponding to
// CTEXT and CVAL.
type PlayerClass struct {
	// Threshold is CVAL: the highest score that still belongs to this class.
	Threshold int

	// Message is CTEXT, the class description.
	Message Message
}

// Database is the immutable game data parsed from the embedded advent.dat
// file. It is built once at startup and deliberately excluded from save files,
// because the same data is always available from the embedded copy.
type Database struct {
	// Locations holds room data indexed by the original 1-based room ID.
	Locations [MaxRooms + 1]Location

	// Objects holds object data indexed by the original 1-based object ID.
	Objects [MaxObjects + 1]Object

	// Travel is the decoded section 3 travel table, ordered by source room.
	// Element 0 is a sentinel so the original 1-based KEY indices remain valid.
	Travel []TravelEntry

	// Vocabulary is the decoded section 4 word table.
	Vocabulary []VocabEntry

	// RandomMessages is RTEXT: section 6 messages indexed by message number.
	// Element 0 is a sentinel and is never printed.
	RandomMessages []Message

	// MagicMessages is MTEXT: section 12 messages indexed by message number.
	// Element 0 is a sentinel and is never printed.
	MagicMessages []Message

	// ActionDefaults is ACTSPK: the default section 6 message for each action
	// verb, indexed by action verb number.
	ActionDefaults [MaxActionVerbs + 1]int

	// Classes is the section 10 player classification table. Element 0 is a
	// sentinel so classification order remains 1-based.
	Classes []PlayerClass

	// Hints holds section 11 hint definitions indexed by hint number.
	Hints [MaxHints + 1]Hint

	// HintMax is HNTMAX, the highest hint number present in the database.
	HintMax int

	// MessageWords is LINUSE, the number of five-character words occupied by
	// all message text, including the one-word link stored before each line.
	MessageWords int

	// SectionCounts records the number of non-terminator records read from
	// each section, indexed by section number.
	SectionCounts [13]int
}

// RandomSource abstracts the RAN and PCT statement functions so that tests can
// provide deterministic sequences. IntN must return a value in [0, n).
type RandomSource interface {
	IntN(n int) int
}

// stdRandom adapts the package-level math/rand/v2 generator.
type stdRandom struct{}

// IntN returns a pseudo-random integer in [0, n).
func (stdRandom) IntN(n int) int {
	return rand.IntN(n)
}

// Game holds all mutable state for one adventure. The field comments name the
// corresponding FORTRAN variables so the rules in advent.for can be audited
// one variable at a time.
type Game struct {
	// DB is the immutable database loaded from advent.dat.
	DB *Database `json:"-"`

	// Rand supplies RAN and PCT. Tests may replace it with a deterministic
	// implementation.
	Rand RandomSource `json:"-"`

	// Now supplies the current time for DATIME replacements. Tests may replace
	// it with a fixed clock.
	Now func() time.Time `json:"-"`

	// Out is the destination for all SPEAK-family output. NewGame sets it to
	// os.Stdout; tests may replace it with a buffer.
	Out io.Writer `json:"-"`

	// In is the source of player commands. NewGame sets it to os.Stdin; tests
	// may replace it with a deterministic reader.
	In io.Reader `json:"-"`

	// input is the lazily created line scanner over In. It is deliberately
	// unexported and excluded from saved games.
	input *bufio.Scanner

	// BlankLine is BLKLIN: when true, SPEAK prints a blank line before each
	// message block. Commands that print inline messages temporarily clear it.
	BlankLine bool `json:"-"`

	// Loc is the player's current room (LOC).
	Loc int

	// OldLoc is the previous room used by BACK (OLDLOC).
	OldLoc int

	// OldLC2 is the last safe room used for reincarnation (OLDLC2).
	OldLC2 int

	// NewLoc is the pending destination (NEWLOC).
	NewLoc int

	// Place is PLACE: 0 nowhere, -1 carried, otherwise the containing room.
	Place [MaxObjects + 1]int

	// Fixed is FIXED: 0 movable, -1 immovable, otherwise the second room of a
	// two-sided object.
	Fixed [MaxObjects + 1]int

	// Prop is PROP: the object's state. Treasures start at -1 and become 0 when
	// first seen; larger values select States entries.
	Prop [MaxObjects + 1]int

	// RoomObjects replaces ATLOC and LINK. RoomObjects[room] lists the object
	// tokens displayed in that room, in order. A token greater than MaxObjects
	// denotes the fixed side (token-MaxObjects) of a two-sided object.
	RoomObjects [MaxRooms + 1][]int

	// Abbrev is ABB: how many times the room's description has been shown.
	Abbrev [MaxRooms + 1]int

	// AbbNum is ABBNUM: the modulus controlling abbreviated descriptions.
	AbbNum int

	// Holding is HOLDNG, the number of carried objects.
	Holding int

	// Tally is TALLY, the number of treasures not yet found.
	Tally int

	// Tally2 is TALLY2, the number of treasures that can no longer be found.
	Tally2 int

	// Limit is LIMIT, the remaining lamp lifetime in turns.
	Limit int

	// Clock1 is the turns remaining before the cave begins closing.
	Clock1 int

	// Clock2 is the turns remaining before the repository endgame starts.
	Clock2 int

	// Closing is CLOSNG: the cave-closing countdown has started.
	Closing bool

	// Closed is CLOSED: the repository endgame has begun.
	Closed bool

	// Panic is PANIC: the player has discovered that the cave is closing.
	Panic bool

	// GaveUp is GAVEUP: the player quit instead of finishing.
	GaveUp bool

	// Scoring is SCORNG: the score routine was invoked by the SCORE command.
	Scoring bool

	// Demo is DEMO: this is a short demonstration game.
	Demo bool

	// DFlag is DFLAG, the dwarf activation level.
	DFlag int

	// DLoc is DLOC, the current location of each dwarf; index 6 is the pirate.
	DLoc [MaxDwarves + 1]int

	// ODLoc is ODLOC, the previous location of each dwarf.
	ODLoc [MaxDwarves + 1]int

	// DSeen is DSEEN, whether each dwarf has seen the player.
	DSeen [MaxDwarves + 1]bool

	// CHLoc is the pirate's chest location inside the maze.
	CHLoc int

	// CHLoc2 is the dead end in the other maze used for the pirate message.
	CHLoc2 int

	// DKill is DKILL, the number of dwarves killed.
	DKill int

	// KnfLoc is KNFLOC: 0 when no knife is present, the room containing the
	// knife, or -1 after the "throw the knife" caveat has been shown.
	KnfLoc int

	// NumDie is NUMDIE, the number of deaths so far.
	NumDie int

	// MaxDie is MAXDIE, the number of reincarnation messages available.
	MaxDie int

	// Detail is DETAIL, the number of times LOOK has been used.
	Detail int

	// Turns is TURNS, the number of commands processed so far.
	Turns int

	// Verb is VERB, the action verb currently being analysed or executed. It is
	// reset by the turn loop after each command and lets motion feedback know
	// whether the player was searching for a remote object.
	Verb int

	// IWest is IWEST, the number of times the player typed WEST instead of W.
	IWest int

	// FooBar is FOOBAR, the progress through FEE FIE FOE FOO.
	FooBar int

	// Bonus is BONUS, the endgame outcome code used for scoring.
	Bonus int

	// WZDark is WZDARK, whether the room the player is leaving was dark.
	WZDark bool

	// LMWarn is LMWARN, whether the player has been warned that the lamp is dim.
	LMWarn bool

	// WasLit records whether the current room was lit on the previous turn.
	WasLit bool

	// HintCount is HINTLC, the number of turns spent in each hint area.
	HintCount [MaxHints + 1]int

	// HintUsed is HINTED, whether each hint has been used.
	HintUsed [MaxHints + 1]bool

	// SavedDay is SAVED: -1 for a normal game start, otherwise the day on which
	// the game was suspended. The AI uses -1 to distinguish a fresh game from a
	// restored one, exactly like the check at label 6001.
	SavedDay int

	// SavedMinute is SAVET: the minute of day at which the game was suspended.
	SavedMinute int
}

// NewGame returns a Game bound to db with the production random source and
// clock. Callers may replace Rand, Now, and Out to obtain deterministic tests.
func NewGame(db *Database) *Game {
	game := &Game{
		DB:        db,
		Rand:      stdRandom{},
		Now:       time.Now,
		Out:       os.Stdout,
		In:        os.Stdin,
		BlankLine: true,
		AbbNum:    defaultAbbNum,
		SavedDay:  -1,
	}
	game.InitDwarves()
	game.InitLamp()
	game.InitEndgame()
	return game
}
