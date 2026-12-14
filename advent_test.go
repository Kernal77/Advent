// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newAIGame returns a deterministic game with the original object layout, a
// captured output buffer, and a fixed random source.
func newAIGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 0}
	return game, buffer
}

func TestInitDwarves(t *testing.T) {
	game, _ := newAIGame(t)

	if game.CHLoc != LocPirateLair || game.CHLoc2 != LocMazeDeadEnd {
		t.Errorf("pirate locations = %d/%d, want %d/%d",
			game.CHLoc, game.CHLoc2, LocPirateLair, LocMazeDeadEnd)
	}
	if game.DFlag != 0 {
		t.Errorf("DFlag = %d, want 0", game.DFlag)
	}
	want := []int{0, 19, 27, 33, 44, 64, LocPirateLair}
	for i := 1; i <= MaxDwarves; i++ {
		if game.DLoc[i] != want[i] {
			t.Errorf("DLoc[%d] = %d, want %d", i, game.DLoc[i], want[i])
		}
		if game.ODLoc[i] != want[i] {
			t.Errorf("ODLoc[%d] = %d, want %d", i, game.ODLoc[i], want[i])
		}
		if game.DSeen[i] {
			t.Errorf("DSeen[%d] = true, want false", i)
		}
	}
	if game.SavedDay != -1 {
		t.Errorf("SavedDay = %d, want -1 for a fresh game", game.SavedDay)
	}
}

func TestDwarfActivation(t *testing.T) {
	t.Run("not before the Hall of Mists", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMists - 1

		if game.runDwarfTurn(game.Loc) {
			t.Error("runDwarfTurn reported a death below the Hall of Mists")
		}
		if game.DFlag != 0 {
			t.Errorf("DFlag = %d, want 0", game.DFlag)
		}
	})

	t.Run("Hall of Mists arms the subsystem", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMists

		game.runDwarfTurn(game.Loc)
		if game.DFlag != 1 {
			t.Errorf("DFlag = %d, want 1", game.DFlag)
		}
	})

	t.Run("first encounter drops the axe", func(t *testing.T) {
		game, buffer := newAIGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 1

		game.runDwarfTurn(game.Loc)
		if game.DFlag != 2 {
			t.Errorf("DFlag = %d, want 2", game.DFlag)
		}
		if game.Place[ObjAxe] != LocHallOfMists {
			t.Errorf("axe Place = %d, want %d", game.Place[ObjAxe], LocHallOfMists)
		}
		if !strings.Contains(buffer.String(), "JUST WALKED AROUND A CORNER") {
			t.Errorf("first encounter output = %q", buffer.String())
		}
		if game.DLoc[1] != 0 {
			t.Errorf("DLoc[1] = %d, want the first dwarf killed by the two 50%% rolls", game.DLoc[1])
		}
		for i := 1; i <= DwarfCount; i++ {
			if game.ODLoc[i] != game.DLoc[i] {
				t.Errorf("ODLoc[%d] = %d, want %d after activation",
					i, game.ODLoc[i], game.DLoc[i])
			}
		}
	})

	t.Run("saved game skips random dwarf deaths", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 1
		game.SavedDay = 0

		game.runDwarfTurn(game.Loc)
		if game.DFlag != 2 {
			t.Errorf("DFlag = %d, want 2", game.DFlag)
		}
		for i := 1; i <= DwarfCount; i++ {
			if game.DLoc[i] == 0 {
				t.Errorf("DLoc[%d] = 0, want no saved-game deaths", i)
			}
		}
	})
}

func TestDwarfBarsTheWay(t *testing.T) {
	t.Run("dwarf blocks the intended destination", func(t *testing.T) {
		game, buffer := newAIGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 3
		game.ODLoc[1] = 19
		game.DSeen[1] = true

		result := game.motion(MotionNorth)
		if result.NewLoc != LocHallOfMists || result.Moved {
			t.Errorf("blocked motion result = %+v, want stay at %d", result, LocHallOfMists)
		}
		if !strings.Contains(buffer.String(), "BLOCKS YOUR WAY") {
			t.Errorf("blocked motion output = %q", buffer.String())
		}
	})

	t.Run("dwarf that has not seen the player does not block", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 3
		game.ODLoc[1] = 19
		game.DSeen[1] = false

		result := game.motion(MotionNorth)
		if result.NewLoc != 19 || !result.Moved {
			t.Errorf("unblocked motion result = %+v, want move to 19", result)
		}
	})

	t.Run("the pirate does not bar ordinary movement", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 3
		game.ODLoc[6] = 19
		game.DSeen[6] = true

		result := game.motion(MotionNorth)
		if result.NewLoc != 19 || !result.Moved {
			t.Errorf("pirate-only motion result = %+v, want move to 19", result)
		}
	})
}

func TestDwarfMovementStaysInValidRooms(t *testing.T) {
	game, _ := newAIGame(t)
	game.Loc = LocEndOfRoad
	game.DFlag = 3

	// Outside the cave the dwarves cannot see the player, but they still move.
	for turn := 1; turn <= 200; turn++ {
		game.Rand = fixedRandom{value: turn}
		if game.runDwarfTurn(game.Loc) {
			t.Fatalf("turn %d produced an unexpected dwarf attack", turn)
		}
	}

	for i := 1; i <= MaxDwarves; i++ {
		loc := game.DLoc[i]
		if loc == 0 {
			continue
		}
		if loc < LocHallOfMists || loc > MaxRooms {
			t.Errorf("DLoc[%d] = %d, want a room at or below the Hall of Mists", i, loc)
		}
		if game.forced(loc) {
			t.Errorf("DLoc[%d] = %d, want no forced-motion room", i, loc)
		}
		if i == 6 && game.bitset(loc, 3) {
			t.Errorf("pirate DLoc = %d, want a room open to the pirate", loc)
		}
	}
}

func TestDwarfKnifeCombat(t *testing.T) {
	t.Run("first knife gets the player", func(t *testing.T) {
		game, buffer := newAIGame(t)
		game.Loc = LocHallOfMountainKing
		game.DFlag = 3
		game.DLoc[1] = game.Loc
		game.ODLoc[1] = game.Loc
		game.DSeen[1] = true
		for i := 2; i <= MaxDwarves; i++ {
			game.DLoc[i] = 0
		}

		if !game.runDwarfTurn(game.Loc) {
			t.Fatal("knife attack did not report a death")
		}
		if game.OldLC2 != game.Loc {
			t.Errorf("OldLC2 = %d, want %d", game.OldLC2, game.Loc)
		}
		for _, want := range []string{
			"THREATENING LITTLE DWARF",
			"ONE SHARP NASTY KNIFE",
			"IT GETS YOU!",
		} {
			if !strings.Contains(buffer.String(), want) {
				t.Errorf("attack output = %q, want %q", buffer.String(), want)
			}
		}
	})

	t.Run("DFLAG 2 always misses but becomes 3", func(t *testing.T) {
		game, buffer := newAIGame(t)
		game.Loc = LocHallOfMountainKing
		game.DFlag = 2
		game.DLoc[1] = game.Loc
		game.ODLoc[1] = game.Loc
		game.DSeen[1] = true
		for i := 2; i <= MaxDwarves; i++ {
			game.DLoc[i] = 0
		}

		if game.runDwarfTurn(game.Loc) {
			t.Fatal("DFLAG 2 knife attack reported a death")
		}
		if game.DFlag != 3 {
			t.Errorf("DFlag = %d, want 3 after the first thrown knife", game.DFlag)
		}
		if !strings.Contains(buffer.String(), "IT MISSES!") {
			t.Errorf("miss output = %q", buffer.String())
		}
	})

	t.Run("restored game makes the dwarves furious", func(t *testing.T) {
		game, _ := newAIGame(t)
		game.Loc = LocHallOfMountainKing
		game.DFlag = 2
		game.SavedDay = 0
		game.DLoc[1] = game.Loc
		game.ODLoc[1] = game.Loc
		game.DSeen[1] = true
		for i := 2; i <= MaxDwarves; i++ {
			game.DLoc[i] = 0
		}

		game.runDwarfTurn(game.Loc)
		if game.DFlag != 20 {
			t.Errorf("DFlag = %d, want 20 for a restored game", game.DFlag)
		}
	})
}

func TestPirateStealsTreasure(t *testing.T) {
	game, buffer := newAIGame(t)
	game.Loc = LocHallOfMountainKing
	game.DFlag = 3
	game.DSeen[6] = true
	for i := 1; i <= DwarfCount; i++ {
		game.DLoc[i] = 0
	}

	game.move(ObjNugget, game.Loc)
	game.Prop[ObjNugget] = 0
	game.carry(ObjCoins, game.Place[ObjCoins])

	if game.runDwarfTurn(game.Loc) {
		t.Fatal("pirate theft reported a player death")
	}
	if !strings.Contains(buffer.String(), "POUNCES A BEARDED PIRATE") {
		t.Errorf("pirate output = %q", buffer.String())
	}
	if game.Place[ObjNugget] != game.CHLoc {
		t.Errorf("nugget Place = %d, want %d", game.Place[ObjNugget], game.CHLoc)
	}
	if game.Place[ObjCoins] != game.CHLoc {
		t.Errorf("coins Place = %d, want %d", game.Place[ObjCoins], game.CHLoc)
	}
	if game.Place[ObjChest] != game.CHLoc {
		t.Errorf("chest Place = %d, want %d", game.Place[ObjChest], game.CHLoc)
	}
	if game.Place[ObjMessage] != game.CHLoc2 {
		t.Errorf("message Place = %d, want %d", game.Place[ObjMessage], game.CHLoc2)
	}
	if game.DLoc[6] != game.CHLoc || game.ODLoc[6] != game.CHLoc {
		t.Errorf("pirate locations = %d/%d, want %d", game.DLoc[6], game.ODLoc[6], game.CHLoc)
	}
	if game.DSeen[6] {
		t.Error("DSeen[6] = true, want false after the pirate vanishes")
	}
}

func TestPirateLeavesPyramidInPloverRoom(t *testing.T) {
	game, _ := newAIGame(t)
	game.Loc = game.DB.Objects[ObjPyramid].InitialPlace
	game.DFlag = 3
	game.DSeen[6] = true
	for i := 1; i <= DwarfCount; i++ {
		game.DLoc[i] = 0
	}

	game.carry(ObjPyramid, game.Place[ObjPyramid])
	game.carry(ObjCoins, game.Place[ObjCoins])

	game.runDwarfTurn(game.Loc)
	if !game.toting(ObjPyramid) {
		t.Error("pirate stole the pyramid from the Plover room")
	}
	if game.Place[ObjCoins] != game.CHLoc {
		t.Errorf("coins Place = %d, want %d", game.Place[ObjCoins], game.CHLoc)
	}
}

func TestPirateChestAppearance(t *testing.T) {
	game, buffer := newAIGame(t)
	game.Loc = LocHallOfMountainKing
	game.DFlag = 3
	game.DSeen[6] = true
	game.Tally = 1
	game.Tally2 = 0
	for i := 1; i <= DwarfCount; i++ {
		game.DLoc[i] = 0
	}
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Prop[ObjLamp] = 1

	game.runDwarfTurn(game.Loc)
	if !strings.Contains(buffer.String(), "SHIVER ME TIMBERS") {
		t.Errorf("chest appearance output = %q", buffer.String())
	}
	if game.Place[ObjChest] != game.CHLoc {
		t.Errorf("chest Place = %d, want %d", game.Place[ObjChest], game.CHLoc)
	}
	if game.Place[ObjMessage] != game.CHLoc2 {
		t.Errorf("message Place = %d, want %d", game.Place[ObjMessage], game.CHLoc2)
	}
	if game.DSeen[6] {
		t.Error("DSeen[6] = true, want false after the pirate vanishes")
	}
}

// fixedRandom is a deterministic RandomSource for tests.
type fixedRandom struct {
	value int
}

// IntN returns a fixed value reduced into [0, n).
func (r fixedRandom) IntN(n int) int {
	if n <= 0 {
		return 0
	}
	return r.value % n
}

// newCommandGame returns a game with initialized objects, captured output, and
// the supplied command text as standard input.
func newCommandGame(t *testing.T, input string) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	game.In = strings.NewReader(input)
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 99}
	return game, buffer
}

func TestGetInSplitsAndNormalizesWords(t *testing.T) {
	game, _ := newCommandGame(t, "  north   lantern   ignored\n")

	words, err := game.getIn()
	if err != nil {
		t.Fatalf("getIn() error = %v", err)
	}
	if got, want := words.Word1, "NORTH"; got != want {
		t.Errorf("Word1 = %q, want %q", got, want)
	}
	if got, want := words.Word1X, ""; got != want {
		t.Errorf("Word1X = %q, want %q", got, want)
	}
	if got, want := words.Word2, "LANTE"; got != want {
		t.Errorf("Word2 = %q, want %q", got, want)
	}
	if got, want := words.Word2X, "RN"; got != want {
		t.Errorf("Word2X = %q, want %q", got, want)
	}
	if got, want := words.firstFull(), "NORTH"; got != want {
		t.Errorf("firstFull() = %q, want %q", got, want)
	}
	if got, want := words.secondFull(), "LANTERN"; got != want {
		t.Errorf("secondFull() = %q, want %q", got, want)
	}
}

func TestGetInRetainsOnlyTenCharactersPerWord(t *testing.T) {
	words := splitInputWords("ABCDEFGHIJKL MNOPQRSTUVWX")
	if got, want := words.firstFull(), "ABCDEFGHIJ"; got != want {
		t.Errorf("first word = %q, want %q", got, want)
	}
	if got, want := words.secondFull(), "MNOPQRSTUV"; got != want {
		t.Errorf("second word = %q, want %q", got, want)
	}
}

func TestGetInEndOfInput(t *testing.T) {
	game, _ := newCommandGame(t, "")
	if _, err := game.getIn(); err == nil {
		t.Fatal("getIn() after end of input returned no error")
	}
}

func TestVocabFiveLetterLookup(t *testing.T) {
	game, _ := newCommandGame(t, "")

	tests := []struct {
		name string
		word string
		init int
		want int
	}{
		{"motion code", "INVENTORY", -1, 2020},
		{"action id", "INVENTORY", int(VocabAction), VerbInventory},
		{"object id", "LANTERN", int(VocabObject), ObjLamp},
		{"special class", "FEE", int(VocabSpecial), 1},
		{"missing word", "ZZZZZ", -1, -1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := game.vocab(test.word, test.init); got != test.want {
				t.Errorf("vocab(%q, %d) = %d, want %d", test.word, test.init, got, test.want)
			}
		})
	}
}

func TestYesPromptLoop(t *testing.T) {
	game, buffer := newCommandGame(t, "maybe\nYES\n")

	answer, err := game.yes(22, 54, 54)
	if err != nil {
		t.Fatalf("yes() error = %v", err)
	}
	if !answer {
		t.Error("yes() = false, want true")
	}

	output := buffer.String()
	for _, want := range []string{
		"DO YOU REALLY WANT TO QUIT NOW?",
		"Please answer the question.",
		"OK",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("yes() output does not contain %q\n%s", want, output)
		}
	}
}

func TestYesNoAnswer(t *testing.T) {
	game, _ := newCommandGame(t, "n\n")

	answer, err := game.yes(0, 0, 0)
	if err != nil {
		t.Fatalf("yes() error = %v", err)
	}
	if answer {
		t.Error("yes() = true, want false")
	}
}

func TestParseMotionCommand(t *testing.T) {
	game, _ := newCommandGame(t, "NORTH\n")

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion {
		t.Fatalf("Kind = %v, want CommandMotion", command.Kind)
	}
	if got, want := command.Motion, 45; got != want {
		t.Errorf("Motion = %d, want %d", got, want)
	}
}

func TestParseActionVerbAndObject(t *testing.T) {
	game, _ := newCommandGame(t, "TAKE LANTERN\n")
	game.Place[ObjLamp] = LocBuilding

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandAction {
		t.Fatalf("Kind = %v, want CommandAction", command.Kind)
	}
	if got, want := command.Verb, VerbTake; got != want {
		t.Errorf("Verb = %d, want %d", got, want)
	}
	if got, want := command.Object, ObjLamp; got != want {
		t.Errorf("Object = %d, want %d", got, want)
	}
}

func TestParseObjectBeforeVerb(t *testing.T) {
	game, buffer := newCommandGame(t, "LAMP\nTAKE\n")
	game.Loc = LocBuilding
	game.Place[ObjLamp] = -1

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandAction || command.Verb != VerbTake || command.Object != ObjLamp {
		t.Fatalf("command = %+v, want TAKE LAMP", command)
	}
	if !strings.Contains(buffer.String(), "What do you want to do with the LAMP?") {
		t.Errorf("missing object prompt in %q", buffer.String())
	}
}

func TestParseWaterInsideBottle(t *testing.T) {
	game, buffer := newCommandGame(t, "WATER\nTAKE\n")
	game.Loc = LocBuilding
	game.Place[ObjBottle] = -1
	game.Prop[ObjBottle] = 0 // Bottle contains water.

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbTake || command.Object != ObjWater {
		t.Fatalf("command = %+v, want TAKE WATER", command)
	}
	if !strings.Contains(buffer.String(), "What do you want to do with the WATER?") {
		t.Errorf("missing water prompt in %q", buffer.String())
	}
}

func TestParsePlantAliasWhenBeanstalkIsPresent(t *testing.T) {
	game, _ := newCommandGame(t, "PLANT\nPOUR\n")
	game.Loc = 23
	game.Place[ObjPlant2] = game.Loc
	game.Prop[ObjPlant2] = 1

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbPour || command.Object != ObjPlant2 {
		t.Fatalf("command = %+v, want POUR PLANT2", command)
	}
}

func TestParseRodAlias(t *testing.T) {
	game, _ := newCommandGame(t, "ROD\nWAVE\n")
	game.Loc = LocHallOfMists
	game.Place[ObjRod2] = game.Loc

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbWave || command.Object != ObjRod2 {
		t.Fatalf("command = %+v, want WAVE ROD2", command)
	}
}

func TestParseDwarfPresentInRoom(t *testing.T) {
	game, _ := newCommandGame(t, "DWARF\nKILL\n")
	game.Loc = LocHallOfMists
	game.DFlag = 2
	game.DLoc[1] = game.Loc

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbKill || command.Object != ObjDwarf {
		t.Fatalf("command = %+v, want KILL DWARF", command)
	}
}

func TestParseGrateAliasBecomesMotion(t *testing.T) {
	game, _ := newCommandGame(t, "GRATE\n")
	game.Loc = LocEndOfRoad

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion {
		t.Fatalf("Kind = %v, want CommandMotion", command.Kind)
	}
	want := game.vocab("DEPRE", int(VocabMotion))
	if command.Motion != want {
		t.Errorf("Motion = %d, want %d", command.Motion, want)
	}
}

func TestParseKnifeTransfersToKnfLoc(t *testing.T) {
	game, buffer := newCommandGame(t, "KNIFE\nLOOK\n")
	game.Loc = LocHallOfMists
	game.KnfLoc = game.Loc

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion || command.Motion != 57 {
		t.Fatalf("command = %+v, want LOOK", command)
	}
	if game.KnfLoc != -1 {
		t.Errorf("KnfLoc = %d, want -1", game.KnfLoc)
	}
	if !strings.Contains(buffer.String(), "THE DWARVES' KNIVES VANISH") {
		t.Errorf("missing knife message in %q", buffer.String())
	}
}

func TestParseUnknownWordKeepsReading(t *testing.T) {
	game, buffer := newCommandGame(t, "BLARGH\nTAKE\n")

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbTake {
		t.Fatalf("command = %+v, want TAKE", command)
	}
	if !strings.Contains(buffer.String(), "I DON'T KNOW THAT WORD.") {
		t.Errorf("missing unknown-word message in %q", buffer.String())
	}
}

func TestParseSpecialWordPrintsMessage(t *testing.T) {
	game, buffer := newCommandGame(t, "HELP\nLOOK\n")

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion || command.Motion != 57 {
		t.Fatalf("command = %+v, want LOOK", command)
	}
	if !strings.Contains(buffer.String(), "I KNOW OF PLACES, ACTIONS, AND THINGS.") {
		t.Errorf("missing HELP message in %q", buffer.String())
	}
}

func TestParseWestTenTimes(t *testing.T) {
	game, buffer := newCommandGame(t, strings.Repeat("WEST\n", 10))

	for i := 0; i < 9; i++ {
		command, err := game.parseCommand()
		if err != nil {
			t.Fatalf("parseCommand() #%d error = %v", i+1, err)
		}
		if command.Kind != CommandMotion || command.Motion != 44 {
			t.Fatalf("command #%d = %+v, want WEST motion", i+1, command)
		}
	}
	if got := game.IWest; got != 9 {
		t.Fatalf("IWest after nine WESTs = %d, want 9", got)
	}
	if strings.Contains(buffer.String(), "SIMPLY TYPE W") {
		t.Fatalf("WEST hint printed before the tenth WEST\n%s", buffer.String())
	}

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("tenth parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion || command.Motion != 44 {
		t.Fatalf("tenth command = %+v, want WEST motion", command)
	}
	if got := game.IWest; got != 10 {
		t.Errorf("IWest after ten WESTs = %d, want 10", got)
	}
	if !strings.Contains(buffer.String(), "SIMPLY TYPE W") {
		t.Errorf("missing tenth-WEST hint in %q", buffer.String())
	}
}

func TestParseInventoryKeepsFullWord(t *testing.T) {
	game, _ := newCommandGame(t, "INVENTORY\n")

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Verb != VerbInventory {
		t.Fatalf("Verb = %d, want %d", command.Verb, VerbInventory)
	}
	if got, want := command.FirstWord, "INVENTORY"; got != want {
		t.Errorf("FirstWord = %q, want %q", got, want)
	}
}

func TestParseEnterStream(t *testing.T) {
	game, buffer := newCommandGame(t, "ENTER STREAM\nLOOK\n")
	game.Loc = LocHallOfMists

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandMotion || command.Motion != 57 {
		t.Fatalf("command = %+v, want LOOK", command)
	}
	if !strings.Contains(buffer.String(), "WHERE?") {
		t.Errorf("missing ENTER STREAM message in %q", buffer.String())
	}
}

func TestParseSayKeepsItsText(t *testing.T) {
	game, _ := newCommandGame(t, "SAY XYZZY\n")

	command, err := game.parseCommand()
	if err != nil {
		t.Fatalf("parseCommand() error = %v", err)
	}
	if command.Kind != CommandAction || command.Verb != VerbSay {
		t.Fatalf("command = %+v, want SAY", command)
	}
	if got, want := command.SecondWord, "XYZZY"; got != want {
		t.Errorf("SecondWord = %q, want %q", got, want)
	}
}

// newEndgameGame returns a deterministic game with initialized objects and a
// captured output buffer.
func newEndgameGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 99}
	return game, buffer
}

func TestInitEndgame(t *testing.T) {
	game, _ := newEndgameGame(t)

	if got, want := game.Clock1, initialClock1; got != want {
		t.Errorf("Clock1 = %d, want %d", got, want)
	}
	if got, want := game.Clock2, initialClock2; got != want {
		t.Errorf("Clock2 = %d, want %d", got, want)
	}
	if got, want := game.MaxDie, 3; got != want {
		t.Errorf("MaxDie = %d, want %d from messages 81/83/85", got, want)
	}
	if game.Closing || game.Closed || game.Panic {
		t.Errorf("endgame flags = closing %v closed %v panic %v, want all false",
			game.Closing, game.Closed, game.Panic)
	}
	if game.NumDie != 0 || game.Bonus != 0 {
		t.Errorf("NumDie/Bonus = %d/%d, want 0/0", game.NumDie, game.Bonus)
	}
}

func TestClock1WaitsForLastTreasure(t *testing.T) {
	game, _ := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.Tally = 1

	game.tickClocks()
	if got, want := game.Clock1, initialClock1; got != want {
		t.Errorf("Clock1 with treasures left = %d, want %d", got, want)
	}

	// The clock also ignores Y2 and the surface.
	game.Tally = 0
	game.Loc = LocY2
	game.tickClocks()
	if got, want := game.Clock1, initialClock1; got != want {
		t.Errorf("Clock1 at Y2 = %d, want %d", got, want)
	}

	game.Loc = LocEndOfRoad
	game.tickClocks()
	if got, want := game.Clock1, initialClock1; got != want {
		t.Errorf("Clock1 on the surface = %d, want %d", got, want)
	}
}

func TestClock1StartsCaveClosing(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.Tally = 0
	game.DLoc[1] = LocHallOfMists
	game.DSeen[1] = true
	game.Prop[ObjBear] = 0
	game.Prop[ObjChain] = 1
	game.Prop[ObjAxe] = 1

	for turn := 1; turn < initialClock1; turn++ {
		result := game.tickClocks()
		if result.ClosingStarted {
			t.Fatalf("closing started after only %d turns", turn)
		}
	}
	if got, want := game.Clock1, 1; got != want {
		t.Fatalf("Clock1 after %d turns = %d, want %d", initialClock1-1, got, want)
	}

	result := game.tickClocks()
	if !result.ClosingStarted {
		t.Fatal("tickClocks did not start the closing sequence")
	}
	if !game.Closing {
		t.Error("Closing = false, want true")
	}
	if got, want := game.Clock1, -1; got != want {
		t.Errorf("Clock1 = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjGrate], 0; got != want {
		t.Errorf("grate Prop = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjFissure], 0; got != want {
		t.Errorf("fissure Prop = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjChain], 0; got != want {
		t.Errorf("chain Prop = %d, want %d", got, want)
	}
	if got, want := game.Fixed[ObjChain], 0; got != want {
		t.Errorf("chain Fixed = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjAxe], 0; got != want {
		t.Errorf("axe Prop = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjBear], 0; got != want {
		t.Errorf("bear Prop = %d, want %d", got, want)
	}
	if game.DLoc[1] != 0 || game.DSeen[1] {
		t.Errorf("dwarf state = DLoc %d DSeen %v, want 0/false", game.DLoc[1], game.DSeen[1])
	}
	if !strings.Contains(buffer.String(), "CAVE CLOSING") {
		t.Errorf("closing output = %q", buffer.String())
	}
}

func TestClock2StartsRepository(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.Tally = 0
	game.Clock1 = -1
	game.Clock2 = 1
	game.Closing = true

	result := game.tickClocks()
	if !result.RepositoryStarted {
		t.Fatal("tickClocks did not start the repository endgame")
	}
	if !game.Closed {
		t.Error("Closed = false, want true")
	}
	if got, want := game.Loc, repositoryNE; got != want {
		t.Errorf("Loc = %d, want %d", got, want)
	}
	if got, want := game.Clock2, 0; got != want {
		t.Errorf("Clock2 = %d, want %d", got, want)
	}
	if !strings.Contains(buffer.String(), "THE CAVE IS NOW CLOSED") {
		t.Errorf("repository output = %q", buffer.String())
	}
}

func TestClosingBlocksSurfaceExits(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.Loc = LocDepression
	game.Closing = true
	game.Clock2 = initialClock2

	result := game.motion(MotionSouth)
	if result.NewLoc != LocDepression || result.Moved {
		t.Errorf("closing motion result = %+v, want stay at %d", result, LocDepression)
	}
	if !game.Panic {
		t.Error("Panic = false after attempting to leave")
	}
	if got, want := game.Clock2, panicClock2; got != want {
		t.Errorf("Clock2 = %d, want %d", got, want)
	}
	if !strings.Contains(buffer.String(), "THIS EXIT IS CLOSED") {
		t.Errorf("closing-exit output = %q", buffer.String())
	}

	// Further attempts leave the shortened countdown alone.
	game.tickClocks()
	game.Clock2 = panicClock2
	buffer.Reset()
	game.motion(MotionSouth)
	if got, want := game.Clock2, panicClock2; got != want {
		t.Errorf("Clock2 after second panic = %d, want %d", got, want)
	}

	// Without closing the same exit works normally.
	game, _ = newEndgameGame(t)
	game.Loc = LocDepression
	game.Closing = false
	result = game.motion(MotionSouth)
	if !result.Moved || result.NewLoc != 5 {
		t.Errorf("open motion result = %+v, want move to 5", result)
	}
}

func TestClosingDoesNotBlockCaveExits(t *testing.T) {
	game, _ := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.Closing = true

	result := game.motion(MotionEast)
	if result.NewLoc != LocHallOfMists {
		// Room 15 may not have an east exit; use the check directly instead.
		result = game.checkClosingExit(MotionResult{NewLoc: 16, Moved: true})
	}
	if result.NewLoc != 16 || !result.Moved {
		t.Errorf("cave motion result = %+v, want move to 16", result)
	}
}

func TestDeathReincarnation(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.OldLC2 = LocHallOfMountainKing
	game.NumDie = 0
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Prop[ObjLamp] = 1
	game.carry(ObjNugget, game.Place[ObjNugget])
	game.Place[ObjWater] = -1
	game.Place[ObjOil] = -1
	game.In = strings.NewReader("Y\n")

	result, err := game.die()
	if err != nil {
		t.Fatalf("die() error = %v", err)
	}
	if !result.Reincarnated || result.Ended {
		t.Errorf("die() result = %+v, want reincarnation", result)
	}
	if got, want := game.NumDie, 1; got != want {
		t.Errorf("NumDie = %d, want %d", got, want)
	}
	if got, want := game.Loc, LocBuilding; got != want {
		t.Errorf("Loc = %d, want %d", got, want)
	}
	if got, want := game.OldLoc, LocBuilding; got != want {
		t.Errorf("OldLoc = %d, want %d", got, want)
	}
	if got, want := game.Place[ObjNugget], LocHallOfMountainKing; got != want {
		t.Errorf("nugget Place = %d, want %d", got, want)
	}
	if game.toting(ObjNugget) {
		t.Error("nugget is still being carried after reincarnation")
	}
	if got, want := game.Place[ObjLamp], LocEndOfRoad; got != want {
		t.Errorf("lamp Place = %d, want %d", got, want)
	}
	if got := game.Prop[ObjLamp]; got != 0 {
		t.Errorf("lamp Prop = %d, want 0", got)
	}
	if game.Place[ObjWater] != 0 || game.Place[ObjOil] != 0 {
		t.Errorf("water/oil Place = %d/%d, want 0/0", game.Place[ObjWater], game.Place[ObjOil])
	}
	if !strings.Contains(buffer.String(), "ORANGE SMOKE") {
		t.Errorf("reincarnation output = %q", buffer.String())
	}
}

func TestDeathRefusedEndsGame(t *testing.T) {
	game, _ := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.OldLC2 = LocHallOfMountainKing
	game.In = strings.NewReader("N\n")

	result, err := game.die()
	if err != nil {
		t.Fatalf("die() error = %v", err)
	}
	if !result.Ended || result.Reincarnated {
		t.Errorf("die() result = %+v, want ended without reincarnation", result)
	}
	if got, want := game.NumDie, 1; got != want {
		t.Errorf("NumDie = %d, want %d", got, want)
	}
	if got, want := game.Loc, LocHallOfMists; got != want {
		t.Errorf("Loc = %d, want %d", got, want)
	}
}

func TestDeathLastChanceEndsGame(t *testing.T) {
	game, _ := newEndgameGame(t)
	game.Loc = LocHallOfMists
	game.OldLC2 = LocHallOfMountainKing
	game.NumDie = game.MaxDie - 1
	game.In = strings.NewReader("Y\n")

	result, err := game.die()
	if err != nil {
		t.Fatalf("die() error = %v", err)
	}
	if !result.Ended || result.Reincarnated {
		t.Errorf("die() result = %+v, want ended on the final death", result)
	}
	if got, want := game.NumDie, game.MaxDie; got != want {
		t.Errorf("NumDie = %d, want %d", got, want)
	}
}

func TestDeathDuringClosingEndsGame(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.Closing = true
	game.NumDie = 0

	result, err := game.die()
	if err != nil {
		t.Fatalf("die() error = %v", err)
	}
	if !result.Ended || result.Reincarnated {
		t.Errorf("die() result = %+v, want ended during closing", result)
	}
	if got, want := game.NumDie, 1; got != want {
		t.Errorf("NumDie = %d, want %d", got, want)
	}
	if !strings.Contains(buffer.String(), "CLOSING TIME") {
		t.Errorf("closing death output = %q", buffer.String())
	}
}

func TestEnterRepository(t *testing.T) {
	game, buffer := newEndgameGame(t)
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.carry(ObjKeys, game.Place[ObjKeys])
	game.carry(ObjNugget, game.Place[ObjNugget])

	game.enterRepository()

	if !game.Closed {
		t.Error("Closed = false after enterRepository")
	}
	if got, want := game.Loc, repositoryNE; got != want {
		t.Errorf("Loc = %d, want %d", got, want)
	}
	if got, want := game.OldLoc, repositoryNE; got != want {
		t.Errorf("OldLoc = %d, want %d", got, want)
	}
	if got, want := game.NewLoc, repositoryNE; got != want {
		t.Errorf("NewLoc = %d, want %d", got, want)
	}

	tests := []struct {
		name  string
		place int
		prop  int
	}{
		{"bottle", repositoryNE, -2},
		{"plant", repositoryNE, -1},
		{"oyster", repositoryNE, -1},
		{"lamp", repositoryNE, -1},
		{"rod", repositoryNE, -1},
		{"dwarf", repositoryNE, -1},
		{"grate", repositorySW, -1},
		{"snake", repositorySW, -2},
		{"bird", repositorySW, -2},
		{"cage", repositorySW, -1},
		{"rod2", repositorySW, -1},
		{"pillow", repositorySW, -1},
		{"mirror", repositoryNE, -1},
	}
	objects := []int{
		ObjBottle, ObjPlant, ObjOyster, ObjLamp, ObjRod, ObjDwarf,
		ObjGrate, ObjSnake, ObjBird, ObjCage, ObjRod2, ObjPillow, ObjMirror,
	}
	for i, test := range tests {
		object := objects[i]
		if got := game.Place[object]; got != test.place {
			t.Errorf("%s Place = %d, want %d", test.name, got, test.place)
		}
		if got := game.Prop[object]; got != test.prop {
			t.Errorf("%s Prop = %d, want %d", test.name, got, test.prop)
		}
	}
	if got, want := game.Fixed[ObjMirror], repositorySW; got != want {
		t.Errorf("mirror Fixed = %d, want %d", got, want)
	}
	if game.Place[ObjKeys] != 0 || game.Place[ObjNugget] != 0 {
		t.Errorf("carried objects not destroyed: keys %d nugget %d",
			game.Place[ObjKeys], game.Place[ObjNugget])
	}
	if game.Holding != 0 {
		t.Errorf("Holding = %d, want 0", game.Holding)
	}
	if !strings.Contains(buffer.String(), "THE CAVE IS NOW CLOSED") {
		t.Errorf("repository output = %q", buffer.String())
	}
}

func TestBlastEndgameOutcomes(t *testing.T) {
	tests := []struct {
		name        string
		closed      bool
		rod2Prop    int
		loc         int
		rod2Place   int
		wantEnded   bool
		wantBonus   int
		wantMessage string
	}{
		{
			name:      "before the repository",
			closed:    false,
			rod2Prop:  0,
			loc:       LocHallOfMists,
			rod2Place: LocHallOfMists,
		},
		{
			name:      "rod not discovered",
			closed:    true,
			rod2Prop:  -1,
			loc:       repositoryNE,
			rod2Place: repositorySW,
		},
		{
			name:        "optimal victory",
			closed:      true,
			rod2Prop:    0,
			loc:         repositorySW,
			rod2Place:   repositoryNE,
			wantEnded:   true,
			wantBonus:   133,
			wantMessage: "CONQUERING ADVENTURER",
		},
		{
			name:        "lava",
			closed:      true,
			rod2Prop:    0,
			loc:         repositoryNE,
			rod2Place:   repositorySW,
			wantEnded:   true,
			wantBonus:   134,
			wantMessage: "MOLTEN LAVA",
		},
		{
			name:        "room explosion",
			closed:      true,
			rod2Prop:    0,
			loc:         repositorySW,
			rod2Place:   repositorySW,
			wantEnded:   true,
			wantBonus:   135,
			wantMessage: "SPLASHED ACROSS THE",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			game, buffer := newEndgameGame(t)
			game.Closed = test.closed
			game.Prop[ObjRod2] = test.rod2Prop
			game.Loc = test.loc
			game.Place[ObjRod2] = test.rod2Place
			game.Fixed[ObjRod2] = 0
			game.Bonus = 0

			result := game.performAction(VerbBlast, 0)
			if result.Ended != test.wantEnded {
				t.Errorf("Ended = %v, want %v", result.Ended, test.wantEnded)
			}
			if game.Bonus != test.wantBonus {
				t.Errorf("Bonus = %d, want %d", game.Bonus, test.wantBonus)
			}
			if test.wantMessage != "" && !strings.Contains(buffer.String(), test.wantMessage) {
				t.Errorf("blast output = %q, want %q", buffer.String(), test.wantMessage)
			}
		})
	}
}

// newInventoryGame returns a game with the original object layout initialized.
func newInventoryGame(t *testing.T) *Game {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	return game
}

func TestInitObjectsBuildsRoomLists(t *testing.T) {
	game := newInventoryGame(t)

	tests := []struct {
		room int
		want []int
	}{
		// Ref: advent.for labels 1103-1107. DROP prefixes objects while the
		// setup loop runs backwards, so the final order is ascending.
		{LocBuilding, []int{ObjKeys, ObjLamp, ObjFood, ObjBottle}},
		// The grate is two-sided: primary side in room 8, fixed side token in
		// room 9.
		{8, []int{ObjGrate}},
		{9, []int{ObjGrate + MaxObjects}},
	}
	for _, test := range tests {
		if got := game.RoomObjects[test.room]; !slices.Equal(got, test.want) {
			t.Errorf("RoomObjects[%d] = %v, want %v", test.room, got, test.want)
		}
	}

	if game.Place[ObjGrate] != 8 || game.Fixed[ObjGrate] != 9 {
		t.Errorf("grate place/fixed = %d/%d, want 8/9",
			game.Place[ObjGrate], game.Fixed[ObjGrate])
	}
	if game.Holding != 0 {
		t.Errorf("initial Holding = %d, want 0", game.Holding)
	}
	if game.Tally != expectedInitialTally {
		t.Errorf("initial Tally = %d, want %d", game.Tally, expectedInitialTally)
	}
}

func TestTotingHereAt(t *testing.T) {
	game := newInventoryGame(t)
	game.Loc = LocBuilding
	game.Place[ObjLamp] = -1

	if !game.toting(ObjLamp) {
		t.Error("toting(carried lamp) = false, want true")
	}
	if !game.here(ObjLamp) {
		t.Error("here(carried lamp) = false, want true")
	}
	if game.toting(ObjKeys) {
		t.Error("toting(keys in room) = true, want false")
	}
	if !game.here(ObjKeys) {
		t.Error("here(room object) = false, want true")
	}
	if game.here(ObjBird) {
		t.Error("here(object elsewhere) = true, want false")
	}

	game.Loc = 8
	if !game.at(ObjGrate) {
		t.Error("at(grate primary side) = false, want true")
	}
	game.Loc = 9
	if !game.at(ObjGrate) {
		t.Error("at(grate fixed side) = false, want true")
	}
	if game.here(ObjGrate) {
		t.Error("here(grate fixed side) = true, want false")
	}
}

func TestBitsetAndForced(t *testing.T) {
	game := newInventoryGame(t)

	if !game.bitset(LocEndOfRoad, 0) {
		t.Error("bitset(room 1, light bit) = false, want true")
	}
	if !game.bitset(LocEndOfRoad, 2) {
		t.Error("bitset(room 1, water bit) = false, want true")
	}
	if game.bitset(LocHallOfMists, 0) {
		t.Error("bitset(room 15, light bit) = true, want false")
	}
	if game.bitset(0, 0) || game.bitset(MaxRooms+1, 0) {
		t.Error("bitset accepted an out-of-range room")
	}

	if !game.forced(16) {
		t.Error("forced(room 16) = false, want true")
	}
	if game.forced(LocEndOfRoad) {
		t.Error("forced(room 1) = true, want false")
	}
}

func TestDark(t *testing.T) {
	game := newInventoryGame(t)

	game.Loc = LocBuilding // Bit 0 is set: always lit above ground.
	if game.dark() {
		t.Error("dark() = true in a lit room")
	}

	game.Loc = LocHallOfMists
	game.Place[ObjLamp] = LocBuilding
	game.Prop[ObjLamp] = 1
	if !game.dark() {
		t.Error("dark() = false without a carried lamp")
	}

	game.Place[ObjLamp] = -1
	if game.dark() {
		t.Error("dark() = true with a carried lit lamp")
	}

	game.Prop[ObjLamp] = 0
	if !game.dark() {
		t.Error("dark() = false with a carried unlit lamp")
	}
}

func TestLiquids(t *testing.T) {
	game := newInventoryGame(t)

	game.Place[ObjBottle] = -1
	tests := []struct {
		prop int
		want int
	}{
		{-3, ObjOil},
		{-2, 0},
		{-1, ObjWater},
		{0, ObjWater},
		{1, 0},
		{2, ObjOil},
	}
	for _, test := range tests {
		game.Prop[ObjBottle] = test.prop
		if got := game.liq(); got != test.want {
			t.Errorf("liq() with bottle PROP=%d = %d, want %d", test.prop, got, test.want)
		}
	}

	game.Prop[ObjBottle] = -1
	if got := game.liqLoc(LocEndOfRoad); got != ObjWater {
		t.Errorf("liqLoc(room 1) = %d, want water %d", got, ObjWater)
	}
	if got := game.liqLoc(24); got != ObjOil {
		t.Errorf("liqLoc(room 24) = %d, want oil %d", got, ObjOil)
	}
	if got := game.liqLoc(LocHallOfMists); got != 0 {
		t.Errorf("liqLoc(room 15) = %d, want none", got)
	}
}

func TestCarryAndDrop(t *testing.T) {
	game := newInventoryGame(t)
	game.Loc = LocBuilding

	game.carry(ObjKeys, LocBuilding)
	if !game.toting(ObjKeys) {
		t.Error("carry() did not mark keys as carried")
	}
	if game.Holding != 1 {
		t.Errorf("Holding after carry = %d, want 1", game.Holding)
	}
	if containsToken(game.RoomObjects[LocBuilding], ObjKeys) {
		t.Error("carry() left keys in the room list")
	}

	game.drop(ObjKeys, LocValley)
	if game.Place[ObjKeys] != LocValley {
		t.Errorf("Place[keys] after drop = %d, want %d", game.Place[ObjKeys], LocValley)
	}
	if game.Holding != 0 {
		t.Errorf("Holding after drop = %d, want 0", game.Holding)
	}
	if got := game.RoomObjects[LocValley]; len(got) == 0 || got[0] != ObjKeys {
		t.Errorf("RoomObjects[valley] = %v, want keys prefixed", got)
	}
}

func TestCarryDoesNotCountFixedSide(t *testing.T) {
	game := newInventoryGame(t)

	game.carry(ObjGrate+MaxObjects, 9)
	if game.Holding != 0 {
		t.Errorf("Holding after moving fixed side = %d, want 0", game.Holding)
	}
	if game.Fixed[ObjGrate] != 9 {
		t.Errorf("Fixed[grate] = %d, want unchanged 9", game.Fixed[ObjGrate])
	}
	if containsToken(game.RoomObjects[9], ObjGrate+MaxObjects) {
		t.Error("carry() left the fixed token in room 9")
	}
}

func TestMoveTwoSidedObject(t *testing.T) {
	game := newInventoryGame(t)

	game.move(ObjGrate+MaxObjects, 0)
	if game.Fixed[ObjGrate] != 0 {
		t.Errorf("Fixed[grate] = %d, want 0", game.Fixed[ObjGrate])
	}
	if game.Place[ObjGrate] != 8 {
		t.Errorf("Place[grate] = %d, want unchanged 8", game.Place[ObjGrate])
	}
	if containsToken(game.RoomObjects[9], ObjGrate+MaxObjects) {
		t.Error("move() left the fixed token in room 9")
	}
}

func TestJuggleMovesObjectToFront(t *testing.T) {
	game := newInventoryGame(t)
	game.Loc = LocBuilding

	game.juggle(ObjBottle)
	if got := game.RoomObjects[LocBuilding]; len(got) == 0 || got[0] != ObjBottle {
		t.Fatalf("RoomObjects[building] = %v, want bottle first", got)
	}
	if game.Place[ObjBottle] != LocBuilding {
		t.Errorf("Place[bottle] = %d, want %d", game.Place[ObjBottle], LocBuilding)
	}
}

func TestPutAndDstroy(t *testing.T) {
	game := newInventoryGame(t)

	if got, want := game.put(ObjFood, LocValley, 0), -1; got != want {
		t.Errorf("put(pval 0) = %d, want %d", got, want)
	}
	if game.Place[ObjFood] != LocValley {
		t.Errorf("Place[food] = %d, want %d", game.Place[ObjFood], LocValley)
	}
	if got, want := game.put(ObjFood, LocValley, 2), -3; got != want {
		t.Errorf("put(pval 2) = %d, want %d", got, want)
	}

	game.dstroy(ObjFood)
	if game.Place[ObjFood] != 0 {
		t.Errorf("Place[food] after dstroy = %d, want 0", game.Place[ObjFood])
	}
	if containsToken(game.RoomObjects[LocValley], ObjFood) {
		t.Error("dstroy() left food in the valley list")
	}
}

func TestCarryingLimit(t *testing.T) {
	game := newInventoryGame(t)
	game.Holding = CarryLimit - 1
	if game.carryingFull() {
		t.Error("carryingFull() = true below the limit")
	}
	game.Holding = CarryLimit
	if !game.carryingFull() {
		t.Error("carryingFull() = false at the limit")
	}
}

// containsToken reports whether list contains token.
func containsToken(list []int, token int) bool {
	for _, candidate := range list {
		if candidate == token {
			return true
		}
	}
	return false
}

// newOutputGame returns a game whose SPEAK-family output is captured in memory.
func newOutputGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	return game, buffer
}

// renderMessage applies the same line layout as speak without BLKLIN spacing.
func renderMessage(message Message) string {
	var builder strings.Builder
	for _, line := range message {
		builder.WriteString(" ")
		builder.WriteString(line)
		builder.WriteString("\n")
	}
	return builder.String()
}

func TestSpeakAndBlankLine(t *testing.T) {
	game, buffer := newOutputGame(t)
	message := Message{"FIRST LINE", "SECOND LINE"}

	game.BlankLine = true
	game.speak(message)
	if got, want := buffer.String(), "\n FIRST LINE\n SECOND LINE\n"; got != want {
		t.Errorf("speak with BLKLIN = %q, want %q", got, want)
	}

	buffer.Reset()
	game.BlankLine = false
	game.speak(message)
	if got, want := buffer.String(), " FIRST LINE\n SECOND LINE\n"; got != want {
		t.Errorf("speak without BLKLIN = %q, want %q", got, want)
	}

	buffer.Reset()
	game.speak(nil)
	if got := buffer.String(); got != "" {
		t.Errorf("speak(nil) = %q, want no output", got)
	}
}

func TestSpeakSilentMarker(t *testing.T) {
	game, buffer := newOutputGame(t)
	game.BlankLine = true

	tests := []struct {
		name    string
		message Message
		want    string
	}{
		{"marker only", Message{">$<"}, ""},
		{"marker with comment", Message{">$<  (CHASED AWAY)"}, ""},
		{"marker with following line", Message{">$<", "SECOND"}, ""},
		{"marker on later line", Message{"NORMAL", ">$<"}, "\n NORMAL\n >$<\n"},
		{"marker prefix but not first word", Message{">$<X"}, "\n >$<X\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buffer.Reset()
			game.speak(test.message)
			if got := buffer.String(); got != test.want {
				t.Errorf("speak(%q) = %q, want %q", test.message, got, test.want)
			}
		})
	}
}

func TestSpeakTruncatesTo14A5Width(t *testing.T) {
	game, buffer := newOutputGame(t)
	longLine := strings.Repeat("A", speakLineWidth+5)

	game.speak(Message{longLine})
	want := " " + strings.Repeat("A", speakLineWidth) + "\n"
	if got := buffer.String(); got != want {
		t.Errorf("speak() did not truncate to %d columns", speakLineWidth)
	}
}

func TestRSpeak(t *testing.T) {
	game, buffer := newOutputGame(t)

	game.rspeak(0)
	if got := buffer.String(); got != "" {
		t.Fatalf("rspeak(0) = %q, want no output", got)
	}

	game.rspeak(1)
	got := buffer.String()
	if want := " SOMEWHERE NEARBY IS COLOSSAL CAVE, WHERE OTHERS HAVE FOUND FORTUNES IN\n"; !strings.HasPrefix(got, want) {
		t.Errorf("rspeak(1) does not start with %q; got %q", want, got)
	}
	if lines := strings.Count(got, "\n"); lines != 12 {
		t.Errorf("rspeak(1) printed %d lines, want 12", lines)
	}

	buffer.Reset()
	game.rspeak(MaxRandomMessages + 1)
	if got := buffer.String(); got != "" {
		t.Errorf("out-of-range rspeak printed %q", got)
	}
}

func TestMSpeak(t *testing.T) {
	game, buffer := newOutputGame(t)

	game.mspeak(0)
	if got := buffer.String(); got != "" {
		t.Fatalf("mspeak(0) = %q, want no output", got)
	}

	game.mspeak(1)
	got := buffer.String()
	if want := " A LARGE CLOUD OF GREEN SMOKE APPEARS IN FRONT OF YOU.  IT CLEARS AWAY\n"; !strings.HasPrefix(got, want) {
		t.Errorf("mspeak(1) does not start with %q; got %q", want, got)
	}
	if lines := strings.Count(got, "\n"); lines != 5 {
		t.Errorf("mspeak(1) printed %d lines, want 5", lines)
	}

	buffer.Reset()
	game.mspeak(MaxMagicMessages + 1)
	if got := buffer.String(); got != "" {
		t.Errorf("out-of-range mspeak printed %q", got)
	}
}

func TestPSpeak(t *testing.T) {
	game, buffer := newOutputGame(t)

	tests := []struct {
		name   string
		object int
		skip   int
		want   string
	}{
		{"lamp inventory", ObjLamp, -1, " BRASS LANTERN\n"},
		{"lamp state 0", ObjLamp, 0, " THERE IS A SHINY BRASS LAMP NEARBY.\n"},
		{"lamp state 1", ObjLamp, 1, " THERE IS A LAMP SHINING NEARBY.\n"},
		{"missing state", ObjLamp, 2, ""},
		{"unknown object", 0, 0, ""},
		{
			"dragon multi-line state",
			ObjDragon,
			1,
			" CONGRATULATIONS!  YOU HAVE JUST VANQUISHED A DRAGON WITH YOUR BARE\n" +
				" HANDS!\t(UNBELIEVABLE, ISN'T IT?)\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buffer.Reset()
			game.pspeak(test.object, test.skip)
			if got := buffer.String(); got != test.want {
				t.Errorf("pspeak(%d, %d) = %q, want %q", test.object, test.skip, got, test.want)
			}
		})
	}
}

func TestLocationDescriptionSelection(t *testing.T) {
	db := loadTestDatabase(t)
	game := NewGame(db)
	game.BlankLine = false
	buffer := &bytes.Buffer{}
	game.Out = buffer

	long := db.Locations[LocEndOfRoad].LongDescription
	short := db.Locations[LocEndOfRoad].ShortDescription
	if len(short) == 0 {
		t.Fatal("room 1 has no short description")
	}

	game.Abbrev[LocEndOfRoad] = 0
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, long) {
		t.Errorf("ABB=0 selected %v, want long description", got)
	}
	game.Abbrev[LocEndOfRoad] = 1
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, short) {
		t.Errorf("ABB=1 selected %v, want short description", got)
	}
	game.Abbrev[LocEndOfRoad] = 4
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, short) {
		t.Errorf("ABB=4 selected %v, want short description", got)
	}
	game.Abbrev[LocEndOfRoad] = 5
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, long) {
		t.Errorf("ABB=5 selected %v, want long description", got)
	}

	// BRIEF sets ABBNUM to a very large value: only the first visit is long.
	game.AbbNum = 10000
	game.Abbrev[LocEndOfRoad] = 1
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, short) {
		t.Errorf("BRIEF ABB=1 selected %v, want short description", got)
	}
	game.Abbrev[LocEndOfRoad] = 0
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, long) {
		t.Errorf("BRIEF ABB=0 selected %v, want long description", got)
	}

	// LOOK resets ABB to zero, which forces the long description.
	game.Abbrev[LocEndOfRoad] = 0
	if got := game.locationDescription(LocEndOfRoad); !slices.Equal(got, long) {
		t.Errorf("LOOK selection returned %v, want long description", got)
	}

	// Rooms without a short description always use the long form.
	const roomWithoutShort = 12
	if len(db.Locations[roomWithoutShort].ShortDescription) != 0 {
		t.Fatalf("room %d unexpectedly has a short description", roomWithoutShort)
	}
	game.Abbrev[roomWithoutShort] = 1
	if got := game.locationDescription(roomWithoutShort); !slices.Equal(got, db.Locations[roomWithoutShort].LongDescription) {
		t.Errorf("room without short description selected %v", got)
	}

	if got := game.locationDescription(0); got != nil {
		t.Errorf("locationDescription(0) = %v, want nil", got)
	}
	if got := game.locationDescription(MaxRooms + 1); got != nil {
		t.Errorf("locationDescription(%d) = %v, want nil", MaxRooms+1, got)
	}
}

func TestDescribeLocationCountsVisits(t *testing.T) {
	db := loadTestDatabase(t)
	game := NewGame(db)
	game.BlankLine = false
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.Loc = LocEndOfRoad
	game.Abbrev[LocEndOfRoad] = 0

	long := db.Locations[LocEndOfRoad].LongDescription
	short := db.Locations[LocEndOfRoad].ShortDescription

	game.describeLocation()
	if got, want := buffer.String(), renderMessage(long); got != want {
		t.Errorf("first describeLocation() = %q, want long %q", got, want)
	}
	if got, want := game.Abbrev[LocEndOfRoad], 1; got != want {
		t.Errorf("ABB after first visit = %d, want %d", got, want)
	}

	buffer.Reset()
	game.describeLocation()
	if got, want := buffer.String(), renderMessage(short); got != want {
		t.Errorf("second describeLocation() = %q, want short %q", got, want)
	}
	if got, want := game.Abbrev[LocEndOfRoad], 2; got != want {
		t.Errorf("ABB after second visit = %d, want %d", got, want)
	}

	// LOC 0 must not print or touch ABB.
	game.Loc = 0
	buffer.Reset()
	game.describeLocation()
	if got := buffer.String(); got != "" {
		t.Errorf("describeLocation() at LOC 0 printed %q", got)
	}
}

func TestNewGameOutputDefaults(t *testing.T) {
	game := NewGame(loadTestDatabase(t))
	if !game.BlankLine {
		t.Error("NewGame() did not enable BLKLIN")
	}
	if game.Out == nil {
		t.Error("NewGame() did not set an output writer")
	}
	if got, want := game.AbbNum, defaultAbbNum; got != want {
		t.Errorf("NewGame() ABBNUM = %d, want %d", got, want)
	}
}

// newLampHintGame returns a deterministic game with initialized objects and a
// captured output buffer. Input is supplied separately by tests that reach a
// YES prompt.
func newLampHintGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 99}
	return game, buffer
}

func TestInitLamp(t *testing.T) {
	game, _ := newLampHintGame(t)

	if got, want := game.Limit, initialLampLimit; got != want {
		t.Errorf("initial Limit = %d, want %d", got, want)
	}
	if game.LMWarn {
		t.Error("initial LMWarn = true, want false")
	}

	game.HintUsed[3] = true
	game.InitLamp()
	if got, want := game.Limit, hintLampLimit; got != want {
		t.Errorf("Limit with instructions hint = %d, want %d", got, want)
	}
}

func TestLampTurnDecrementsOnlyWhileLit(t *testing.T) {
	game, _ := newLampHintGame(t)
	game.Loc = LocHallOfMists
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Limit = 100

	game.Prop[ObjLamp] = 1
	game.processLampTurn()
	if got, want := game.Limit, 99; got != want {
		t.Errorf("Limit with lit lamp = %d, want %d", got, want)
	}

	game.Prop[ObjLamp] = 0
	game.processLampTurn()
	if got, want := game.Limit, 99; got != want {
		t.Errorf("Limit with dark lamp = %d, want %d", got, want)
	}
}

func TestLampDimWarning(t *testing.T) {
	t.Run("spare batteries elsewhere", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.carry(ObjLamp, game.Place[ObjLamp])
		game.Prop[ObjLamp] = 1
		game.Limit = 31
		game.Place[ObjBatteries] = LocPirateLair
		game.Prop[ObjBatteries] = 0

		result := game.processLampTurn()
		if !result.Warning {
			t.Error("processLampTurn did not report the dim warning")
		}
		if got, want := game.Limit, 30; got != want {
			t.Errorf("Limit = %d, want %d", got, want)
		}
		if !game.LMWarn {
			t.Error("LMWarn = false, want true")
		}
		if !strings.Contains(buffer.String(), "GETTING DIM") {
			t.Errorf("warning output = %q", buffer.String())
		}
	})

	t.Run("batteries not found yet", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.carry(ObjLamp, game.Place[ObjLamp])
		game.Prop[ObjLamp] = 1
		game.Limit = 30
		game.Place[ObjBatteries] = 0
		game.Prop[ObjBatteries] = 0

		game.processLampTurn()
		if !strings.Contains(buffer.String(), "VENDING") {
			t.Errorf("missing-batteries warning = %q", buffer.String())
		}
	})

	t.Run("spare batteries already used", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.carry(ObjLamp, game.Place[ObjLamp])
		game.Prop[ObjLamp] = 1
		game.Limit = 30
		game.Place[ObjBatteries] = LocPirateLair
		game.Prop[ObjBatteries] = 1

		game.processLampTurn()
		if !strings.Contains(buffer.String(), "OUT OF SPARE BATTERIES") {
			t.Errorf("used-batteries warning = %q", buffer.String())
		}
	})

	t.Run("warn only once", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.carry(ObjLamp, game.Place[ObjLamp])
		game.Prop[ObjLamp] = 1
		game.Limit = 31
		game.Place[ObjBatteries] = LocPirateLair

		game.processLampTurn()
		buffer.Reset()
		game.processLampTurn()
		if strings.Contains(buffer.String(), "GETTING DIM") {
			t.Errorf("second warning output = %q, want none", buffer.String())
		}
	})
}

func TestLampBatteryReplacement(t *testing.T) {
	game, buffer := newLampHintGame(t)
	game.Loc = LocHallOfMists
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.carry(ObjBatteries, game.Place[ObjBatteries])
	game.Prop[ObjLamp] = 1
	game.Prop[ObjBatteries] = 0
	game.Limit = 30
	game.LMWarn = true

	result := game.processLampTurn()
	if !result.Replaced {
		t.Error("processLampTurn did not report a battery replacement")
	}
	if got, want := game.Limit, 2529; got != want {
		t.Errorf("Limit after replacement = %d, want %d", got, want)
	}
	if got, want := game.Prop[ObjBatteries], 1; got != want {
		t.Errorf("battery Prop = %d, want %d", got, want)
	}
	if game.toting(ObjBatteries) {
		t.Error("batteries are still being carried after replacement")
	}
	if game.LMWarn {
		t.Error("LMWarn = true after replacement, want false")
	}
	if !game.here(ObjBatteries) {
		t.Error("batteries were not left in the current room")
	}
	if !strings.Contains(buffer.String(), "REPLACING THE") {
		t.Errorf("replacement output = %q", buffer.String())
	}
}

func TestLampRunsOut(t *testing.T) {
	game, buffer := newLampHintGame(t)
	game.Loc = LocHallOfMists
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Prop[ObjLamp] = 1
	game.Limit = 1
	game.Place[ObjBatteries] = 0

	result := game.processLampTurn()
	if !result.Extinguished {
		t.Error("processLampTurn did not report the lamp going out")
	}
	if got, want := game.Limit, -1; got != want {
		t.Errorf("Limit = %d, want %d", got, want)
	}
	if got := game.Prop[ObjLamp]; got != 0 {
		t.Errorf("lamp Prop = %d, want 0", got)
	}
	if !strings.Contains(buffer.String(), "RUN OUT OF POWER") {
		t.Errorf("dead-lamp output = %q", buffer.String())
	}
}

func TestLampExhaustionAboveGroundEndsGame(t *testing.T) {
	game, buffer := newLampHintGame(t)
	game.Loc = LocEndOfRoad
	game.Place[ObjLamp] = LocBuilding
	game.Prop[ObjLamp] = 0
	game.Limit = -1
	game.Place[ObjBatteries] = 0

	result := game.processLampTurn()
	if !result.GaveUp || !game.GaveUp {
		t.Error("processLampTurn did not end the game above ground")
	}
	if !strings.Contains(buffer.String(), "CALL IT A DAY") {
		t.Errorf("give-up output = %q", buffer.String())
	}

	// Below ground the same dead lamp merely warns or stays silent.
	game, buffer = newLampHintGame(t)
	game.Loc = LocHallOfMists
	game.Place[ObjLamp] = 0
	game.Prop[ObjLamp] = 0
	game.Limit = -1
	game.Place[ObjBatteries] = 0

	result = game.processLampTurn()
	if result.GaveUp || game.GaveUp {
		t.Error("processLampTurn ended the game below ground")
	}
	if buffer.Len() != 0 {
		t.Errorf("below-ground dead lamp output = %q, want none", buffer.String())
	}
}

func TestDarkPitFall(t *testing.T) {
	t.Run("fall in an already dark room", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.WZDark = true
		game.Rand = fixedRandom{value: 0}

		result := game.checkDarkness()
		if !result.Died || result.Dark {
			t.Errorf("checkDarkness result = %+v, want a fatal fall", result)
		}
		if got, want := game.OldLC2, LocHallOfMists; got != want {
			t.Errorf("OldLC2 = %d, want %d", got, want)
		}
		if !strings.Contains(buffer.String(), "FELL INTO A PIT") {
			t.Errorf("pit output = %q", buffer.String())
		}
	})

	t.Run("survive a dark room", func(t *testing.T) {
		game, buffer := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.WZDark = true
		game.Rand = fixedRandom{value: 99}

		result := game.checkDarkness()
		if result.Died || !result.Dark {
			t.Errorf("checkDarkness result = %+v, want darkness only", result)
		}
		if !strings.Contains(buffer.String(), "PITCH DARK") {
			t.Errorf("dark output = %q", buffer.String())
		}
	})

	t.Run("first turn in darkness does not fall", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = LocHallOfMists
		game.WZDark = false
		game.Rand = fixedRandom{value: 0}

		result := game.checkDarkness()
		if result.Died {
			t.Error("checkDarkness killed the player on the first dark turn")
		}
	})

	t.Run("lit and forced rooms are safe", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = LocEndOfRoad
		game.WZDark = true
		game.Rand = fixedRandom{value: 0}
		if result := game.checkDarkness(); result.Died || result.Dark {
			t.Errorf("lit room result = %+v", result)
		}

		game.Loc = 16
		if !game.forced(game.Loc) {
			t.Fatalf("room %d is not forced", game.Loc)
		}
		if result := game.checkDarkness(); result.Died || result.Dark {
			t.Errorf("forced room result = %+v", result)
		}
	})
}

func TestRecordDarkness(t *testing.T) {
	game, _ := newLampHintGame(t)

	game.Loc = LocHallOfMists
	game.recordDarkness()
	if !game.WZDark {
		t.Error("recordDarkness did not record an unlit room")
	}

	game.Loc = LocEndOfRoad
	game.recordDarkness()
	if game.WZDark {
		t.Error("recordDarkness recorded a lit room as dark")
	}
}

func TestHintConditionQuickTests(t *testing.T) {
	t.Run("cave", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = LocDepression
		game.Prop[ObjGrate] = 0
		game.move(ObjKeys, LocBuilding)
		if got := game.hintCondition(4, 0); got != hintOffer {
			t.Errorf("cave condition = %v, want hintOffer", got)
		}
		game.Prop[ObjGrate] = 1
		if got := game.hintCondition(4, 0); got != hintClear {
			t.Errorf("open-grate condition = %v, want hintClear", got)
		}
	})

	t.Run("bird", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = 13
		game.move(ObjBird, game.Loc)
		game.carry(ObjRod, game.Place[ObjRod])
		if got := game.hintCondition(5, ObjBird); got != hintOffer {
			t.Errorf("bird condition = %v, want hintOffer", got)
		}
		if got := game.hintCondition(5, 0); got != hintWait {
			t.Errorf("bird with wrong object = %v, want hintWait", got)
		}
	})

	t.Run("snake", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = LocHallOfMountainKing
		game.move(ObjSnake, game.Loc)
		game.move(ObjBird, 0)
		if got := game.hintCondition(6, 0); got != hintOffer {
			t.Errorf("snake condition = %v, want hintOffer", got)
		}
		game.move(ObjBird, game.Loc)
		if got := game.hintCondition(6, 0); got != hintClear {
			t.Errorf("snake with bird = %v, want hintClear", got)
		}
	})

	t.Run("maze", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = 42
		game.OldLoc = 43
		game.OldLC2 = 44
		for _, room := range []int{game.Loc, game.OldLoc, game.OldLC2} {
			game.RoomObjects[room] = nil
		}
		game.Holding = 2
		if got := game.hintCondition(7, 0); got != hintOffer {
			t.Errorf("maze condition = %v, want hintOffer", got)
		}
		game.Holding = 1
		if got := game.hintCondition(7, 0); got != hintClear {
			t.Errorf("maze with one item = %v, want hintClear", got)
		}
	})

	t.Run("dark room", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		game.Loc = 99
		game.Prop[ObjEmerald] = 0
		game.Prop[ObjPyramid] = -1
		if got := game.hintCondition(8, 0); got != hintOffer {
			t.Errorf("dark-room condition = %v, want hintOffer", got)
		}
		game.Prop[ObjPyramid] = 0
		if got := game.hintCondition(8, 0); got != hintClear {
			t.Errorf("dark-room with pyramid = %v, want hintClear", got)
		}
	})

	t.Run("witt", func(t *testing.T) {
		game, _ := newLampHintGame(t)
		if got := game.hintCondition(9, 0); got != hintOffer {
			t.Errorf("Witt condition = %v, want hintOffer", got)
		}
	})
}

func TestHintThresholdAndAcceptance(t *testing.T) {
	game, buffer := newLampHintGame(t)
	game.Loc = LocDepression
	game.Prop[ObjGrate] = 0
	game.move(ObjKeys, LocBuilding)
	game.Limit = 100
	game.In = strings.NewReader("Y\nY\n")

	for turn := 1; turn <= 3; turn++ {
		result, err := game.checkHints(0)
		if err != nil {
			t.Fatalf("turn %d checkHints() error = %v", turn, err)
		}
		if result.Offered {
			t.Fatalf("turn %d offered the hint too early", turn)
		}
		if got, want := game.HintCount[4], turn; got != want {
			t.Errorf("turn %d HintCount[4] = %d, want %d", turn, got, want)
		}
	}

	result, err := game.checkHints(0)
	if err != nil {
		t.Fatalf("fourth checkHints() error = %v", err)
	}
	if !result.Offered || !result.Accepted {
		t.Errorf("fourth checkHints result = %+v, want offered and accepted", result)
	}
	if !game.HintUsed[4] {
		t.Error("HintUsed[4] = false after acceptance")
	}
	if got, want := game.HintCount[4], 0; got != want {
		t.Errorf("HintCount[4] = %d, want %d", got, want)
	}
	if got, want := game.Limit, 160; got != want {
		t.Errorf("Limit after 2-point hint = %d, want %d", got, want)
	}
	if got, want := game.hintPenalty(), 2; got != want {
		t.Errorf("hintPenalty() = %d, want %d", got, want)
	}
	if !strings.Contains(buffer.String(), "ARE YOU TRYING TO GET INTO THE CAVE") {
		t.Errorf("hint question output = %q", buffer.String())
	}
	if !strings.Contains(buffer.String(), "it will cost you 2 points") {
		t.Errorf("hint cost output = %q", buffer.String())
	}
	if !strings.Contains(buffer.String(), "HARDENED STEEL LOCK") {
		t.Errorf("hint answer output = %q", buffer.String())
	}

	// An accepted hint is never offered again.
	buffer.Reset()
	result, err = game.checkHints(0)
	if err != nil {
		t.Fatalf("post-hint checkHints() error = %v", err)
	}
	if result.Offered {
		t.Error("accepted hint was offered a second time")
	}
	if buffer.Len() != 0 {
		t.Errorf("post-hint output = %q, want none", buffer.String())
	}
}

func TestHintDeclinedClearsCounter(t *testing.T) {
	game, _ := newLampHintGame(t)
	game.Loc = LocDepression
	game.Prop[ObjGrate] = 0
	game.move(ObjKeys, LocBuilding)
	game.In = strings.NewReader("N\n")

	for turn := 1; turn <= 3; turn++ {
		if _, err := game.checkHints(0); err != nil {
			t.Fatalf("turn %d checkHints() error = %v", turn, err)
		}
	}
	result, err := game.checkHints(0)
	if err != nil {
		t.Fatalf("decline checkHints() error = %v", err)
	}
	if !result.Offered || result.Accepted {
		t.Errorf("decline result = %+v, want offered but not accepted", result)
	}
	if game.HintUsed[4] {
		t.Error("HintUsed[4] = true after declining")
	}
	if got, want := game.HintCount[4], 0; got != want {
		t.Errorf("HintCount[4] = %d, want %d", got, want)
	}
}

func TestHintWaitingConditionKeepsCounter(t *testing.T) {
	game, _ := newLampHintGame(t)
	game.Loc = 13 // bird room
	game.move(ObjBird, game.Loc)
	game.carry(ObjRod, game.Place[ObjRod])
	game.HintCount[5] = game.DB.Hints[5].TurnThreshold - 1

	// The wrong OBJ leaves the counter at the threshold and does not ask yet.
	result, err := game.checkHints(0)
	if err != nil {
		t.Fatalf("checkHints() error = %v", err)
	}
	if result.Offered {
		t.Error("bird hint offered without the bird object")
	}
	if got, want := game.HintCount[5], game.DB.Hints[5].TurnThreshold; got != want {
		t.Errorf("HintCount[5] = %d, want %d", got, want)
	}
}

func TestHintThresholdUsesRoomConditionBit(t *testing.T) {
	game, _ := newLampHintGame(t)
	game.Loc = LocHallOfMists // no hint bit 4
	game.HintCount[4] = 10

	if _, err := game.checkHints(0); err != nil {
		t.Fatalf("checkHints() error = %v", err)
	}
	if got, want := game.HintCount[4], 0; got != want {
		t.Errorf("HintCount[4] = %d, want %d after leaving the hint area", got, want)
	}
}

// loadTestDatabase parses the embedded 350-point database.
func loadTestDatabase(t *testing.T) *Database {
	t.Helper()
	db, err := ParseEmbeddedDatabase()
	if err != nil {
		t.Fatalf("ParseEmbeddedDatabase() failed: %v", err)
	}
	return db
}

func countMessages(messages []Message) int {
	count := 0
	for _, message := range messages {
		if len(message) > 0 {
			count++
		}
	}
	return count
}

func highestMessage(messages []Message) int {
	for index := len(messages) - 1; index >= 0; index-- {
		if len(messages[index]) > 0 {
			return index
		}
	}
	return 0
}

func TestDatabaseSectionCounts(t *testing.T) {
	db := loadTestDatabase(t)

	sectionCounts := [...]int{0, 300, 65, 493, 295, 149, 327, 55, 31, 13, 9, 8, 38}
	for section, want := range sectionCounts {
		if got := db.SectionCounts[section]; got != want {
			t.Errorf("section %d record count = %d, want %d", section, got, want)
		}
	}

	if got, want := db.MessageWords, 9616; got != want {
		t.Errorf("MessageWords = %d, want %d", got, want)
	}
	if got, want := len(db.Travel), 742; got != want {
		t.Errorf("len(Travel) = %d, want %d (sentinel plus 741 entries)", got, want)
	}
	if got, want := len(db.Vocabulary), 295; got != want {
		t.Errorf("len(Vocabulary) = %d, want %d", got, want)
	}

	vocabularyClasses := map[VocabClass]int{}
	for _, entry := range db.Vocabulary {
		vocabularyClasses[entry.Class()]++
	}
	if got, want := vocabularyClasses[VocabMotion], 104; got != want {
		t.Errorf("motion vocabulary words = %d, want %d", got, want)
	}
	if got, want := vocabularyClasses[VocabObject], 83; got != want {
		t.Errorf("object vocabulary words = %d, want %d", got, want)
	}
	if got, want := vocabularyClasses[VocabAction], 83; got != want {
		t.Errorf("action vocabulary words = %d, want %d", got, want)
	}
	if got, want := vocabularyClasses[VocabSpecial], 25; got != want {
		t.Errorf("special vocabulary words = %d, want %d", got, want)
	}

	roomsWithLong := 0
	roomsWithShort := 0
	for room := 1; room <= MaxRooms; room++ {
		if len(db.Locations[room].LongDescription) > 0 {
			roomsWithLong++
		}
		if len(db.Locations[room].ShortDescription) > 0 {
			roomsWithShort++
		}
	}
	if got, want := roomsWithLong, 140; got != want {
		t.Errorf("rooms with long descriptions = %d, want %d", got, want)
	}
	if got, want := roomsWithShort, 65; got != want {
		t.Errorf("rooms with short descriptions = %d, want %d", got, want)
	}

	objectsWithInventory := 0
	for object := 1; object <= MaxObjects; object++ {
		if len(db.Objects[object].Inventory) > 0 {
			objectsWithInventory++
		}
	}
	if got, want := objectsWithInventory, 53; got != want {
		t.Errorf("objects with inventory descriptions = %d, want %d", got, want)
	}

	if got, want := countMessages(db.RandomMessages), 198; got != want {
		t.Errorf("non-empty RTEXT messages = %d, want %d", got, want)
	}
	if got, want := highestMessage(db.RandomMessages), 201; got != want {
		t.Errorf("highest RTEXT message = %d, want %d", got, want)
	}
	if got, want := countMessages(db.MagicMessages), 32; got != want {
		t.Errorf("non-empty MTEXT messages = %d, want %d", got, want)
	}
	if got, want := highestMessage(db.MagicMessages), 32; got != want {
		t.Errorf("highest MTEXT message = %d, want %d", got, want)
	}

	if got, want := len(db.Classes), 10; got != want {
		t.Errorf("len(Classes) = %d, want %d (sentinel plus 9 classes)", got, want)
	}
	if got, want := db.HintMax, 9; got != want {
		t.Errorf("HintMax = %d, want %d", got, want)
	}
	hints := 0
	for number := 1; number <= MaxHints; number++ {
		if db.Hints[number].Number != 0 {
			hints++
		}
	}
	if got, want := hints, 8; got != want {
		t.Errorf("defined hints = %d, want %d", got, want)
	}
}

func TestTwoSidedObjectFixedLocations(t *testing.T) {
	db := loadTestDatabase(t)

	tests := []struct {
		name  string
		obj   int
		place int
		fixed int
	}{
		{"grate", ObjGrate, 8, 9},
		{"steps", ObjSteps, 14, 15},
		{"fissure", ObjFissure, 17, 27},
		{"plant", ObjPlant2, 23, 67},
		{"shadow", ObjShadow, 35, 110},
		{"dragon", ObjDragon, 119, 121},
		{"chasm", ObjChasm, 117, 122},
		{"troll", ObjTroll, 117, 122},
		{"rug", ObjRug, 119, 121},
	}
	for _, test := range tests {
		object := db.Objects[test.obj]
		if object.InitialPlace != test.place {
			t.Errorf("%s InitialPlace = %d, want %d", test.name, object.InitialPlace, test.place)
		}
		if object.InitialFixed != test.fixed {
			t.Errorf("%s InitialFixed = %d, want %d", test.name, object.InitialFixed, test.fixed)
		}
	}

	if got, want := db.Objects[ObjTroll2].InitialPlace, 0; got != want {
		t.Errorf("troll2 InitialPlace = %d, want %d", got, want)
	}
	if got, want := db.Objects[ObjTroll2].InitialFixed, 0; got != want {
		t.Errorf("troll2 InitialFixed = %d, want %d", got, want)
	}
	if got, want := db.Objects[ObjDoor].InitialFixed, -1; got != want {
		t.Errorf("door InitialFixed = %d, want %d", got, want)
	}
}

func TestInitialTreasureTally(t *testing.T) {
	db := loadTestDatabase(t)
	game := NewGame(db)
	game.InitObjects()

	if got, want := game.Tally, 15; got != want {
		t.Errorf("initial Tally = %d, want %d", got, want)
	}
	if got, want := game.Tally2, 0; got != want {
		t.Errorf("initial Tally2 = %d, want %d", got, want)
	}
	if got, want := game.Holding, 0; got != want {
		t.Errorf("initial Holding = %d, want %d", got, want)
	}

	treasures := []int{ObjNugget, ObjDiamonds, ObjBars, ObjJewelry, ObjCoins, ObjChest, ObjEggs, ObjTrident, ObjVase, ObjEmerald, ObjPyramid, ObjPearl, ObjRug, ObjSpices, ObjChain}
	for _, object := range treasures {
		if got, want := game.Prop[object], -1; got != want {
			t.Errorf("Prop[%d] = %d, want %d", object, got, want)
		}
	}
	if got, want := game.Prop[ObjKeys], 0; got != want {
		t.Errorf("Prop[ObjKeys] = %d, want %d", got, want)
	}
	if got, want := game.Place[ObjKeys], 3; got != want {
		t.Errorf("Place[ObjKeys] = %d, want %d", got, want)
	}
	if got, want := game.Place[ObjNugget], 18; got != want {
		t.Errorf("Place[ObjNugget] = %d, want %d", got, want)
	}
	if got, want := game.Place[ObjChest], 0; got != want {
		t.Errorf("Place[ObjChest] = %d, want %d", got, want)
	}
	if got, want := game.Place[ObjGrate], 8; got != want {
		t.Errorf("Place[ObjGrate] = %d, want %d", got, want)
	}
	if got, want := game.Fixed[ObjGrate], 9; got != want {
		t.Errorf("Fixed[ObjGrate] = %d, want %d", got, want)
	}
}

func TestParsedDetails(t *testing.T) {
	db := loadTestDatabase(t)

	if got, want := db.Locations[LocEndOfRoad].LongDescription[0], "YOU ARE STANDING AT THE END OF A ROAD BEFORE A SMALL BRICK BUILDING."; got != want {
		t.Errorf("room 1 long description = %q, want %q", got, want)
	}
	if got, want := len(db.Locations[LocEndOfRoad].LongDescription), 3; got != want {
		t.Errorf("room 1 long description line count = %d, want %d", got, want)
	}
	if got, want := len(db.Locations[LocHallOfMists].LongDescription), 5; got != want {
		t.Errorf("room 15 long description line count = %d, want %d", got, want)
	}
	if got, want := db.Locations[LocEndOfRoad].ShortDescription[0], "YOU'RE AT END OF ROAD AGAIN."; got != want {
		t.Errorf("room 1 short description = %q, want %q", got, want)
	}
	if got, want := db.Objects[ObjLamp].Inventory[0], "BRASS LANTERN"; got != want {
		t.Errorf("lamp inventory = %q, want %q", got, want)
	}
	if got, want := db.Objects[ObjLamp].States[0][0], "THERE IS A SHINY BRASS LAMP NEARBY."; got != want {
		t.Errorf("lamp state 0 = %q, want %q", got, want)
	}
	if got, want := db.Objects[ObjLamp].States[1][0], "THERE IS A LAMP SHINING NEARBY."; got != want {
		t.Errorf("lamp state 1 = %q, want %q", got, want)
	}
	if got, want := len(db.Objects[ObjDragon].States[1]), 2; got != want {
		t.Errorf("dragon state 1 line count = %d, want %d", got, want)
	}
	if got, want := db.RandomMessages[1][0], "SOMEWHERE NEARBY IS COLOSSAL CAVE, WHERE OTHERS HAVE FOUND FORTUNES IN"; got != want {
		t.Errorf("RTEXT 1 = %q, want %q", got, want)
	}
	if got, want := len(db.MagicMessages[1]), 5; got != want {
		t.Errorf("MTEXT 1 line count = %d, want %d", got, want)
	}
	if got, want := db.ActionDefaults[1], 24; got != want {
		t.Errorf("action default 1 = %d, want %d", got, want)
	}

	if got, want := db.Locations[LocEndOfRoad].Conditions&(1<<0), 1<<0; got != want {
		t.Errorf("room 1 light bit = %d, want %d", got, want)
	}
	if got, want := db.Locations[24].Conditions&(1<<1), 1<<1; got != want {
		t.Errorf("room 24 oil bit = %d, want %d", got, want)
	}
	if got, want := db.Locations[24].Conditions&(1<<2), 1<<2; got != want {
		t.Errorf("room 24 liquid bit = %d, want %d", got, want)
	}
	if got, want := db.Locations[46].Conditions&(1<<3), 1<<3; got != want {
		t.Errorf("room 46 no-pirate bit = %d, want %d", got, want)
	}
	if got, want := db.Locations[LocDepression].Conditions&(1<<4), 1<<4; got != want {
		t.Errorf("room 8 cave hint bit = %d, want %d", got, want)
	}
	if got, want := db.Locations[LocWittsEnd].Conditions&(1<<9), 1<<9; got != want {
		t.Errorf("room 108 Witt's End hint bit = %d, want %d", got, want)
	}

	hint := db.Hints[4]
	if hint.TurnThreshold != 4 || hint.Points != 2 || hint.Question != 62 || hint.Answer != 63 {
		t.Errorf("hint 4 = %+v, want threshold 4, points 2, question 62, answer 63", hint)
	}
	if got, want := db.Classes[1].Threshold, 35; got != want {
		t.Errorf("first player class threshold = %d, want %d", got, want)
	}

	var keys VocabEntry
	found := false
	for _, entry := range db.Vocabulary {
		if entry.Word == "KEYS" {
			keys = entry
			found = true
			break
		}
	}
	if !found {
		t.Fatal("vocabulary word KEYS not found")
	}
	if keys.Code != 1001 || keys.Class() != VocabObject || keys.ID() != 1 {
		t.Errorf("KEYS entry = %+v, want code 1001, class object, id 1", keys)
	}

	start := db.Locations[LocEndOfRoad].TravelStart
	if start == 0 {
		t.Fatal("room 1 has no travel entries")
	}
	first := db.Travel[start]
	if first.From != LocEndOfRoad || first.Verb != 2 || first.Condition != 0 || first.Destination != 2 {
		t.Errorf("room 1 first travel = %+v, want from 1, verb 2, condition 0, destination 2", first)
	}
	second := db.Travel[start+1]
	if second.Verb != 44 || second.Condition != 0 || second.Destination != 2 {
		t.Errorf("room 1 second travel = %+v, want verb 44, condition 0, destination 2", second)
	}
}

func TestForcedMotionRooms(t *testing.T) {
	db := loadTestDatabase(t)

	forced := []int{16, 20, 21, 22, 26, 31, 32, 40, 59, 79, 89, 90}
	for _, room := range forced {
		location := db.Locations[room]
		if location.TravelStart == 0 {
			t.Errorf("room %d has no travel entries", room)
			continue
		}
		if got, want := db.Travel[location.TravelStart].Verb, 1; got != want {
			t.Errorf("room %d first travel verb = %d, want %d", room, got, want)
		}
		if got, want := location.Conditions, 2; got != want {
			t.Errorf("room %d conditions = %d, want forced-motion value %d", room, got, want)
		}
	}

	// Rooms whose first travel verb is not 1 keep their section 9 bitmask.
	if got, want := db.Locations[LocEndOfRoad].Conditions, 1|1<<2; got != want {
		t.Errorf("room 1 conditions = %d, want light and liquid bits %d", got, want)
	}
	if got, want := db.Locations[24].Conditions, 1<<1|1<<2; got != want {
		t.Errorf("room 24 conditions = %d, want liquid bits %d", got, want)
	}
	if got, want := db.Locations[46].Conditions, 1<<3|1<<7; got != want {
		t.Errorf("room 46 conditions = %d, want no-pirate and maze bits %d", got, want)
	}
}

func TestParseDatabaseMinimalSections(t *testing.T) {
	data := []byte("1\n1\tROOM\n-1\tEND\n" +
		"2\n1\tSHORT\n-1\n" +
		"3\n1\t2\t2\n-1\n" +
		"4\n1001\tKEYS\n-1\n" +
		"5\n1\tKEY\n000\tTHERE ARE KEYS.\n-1\n" +
		"6\n1\tMESSAGE\n-1\n" +
		"7\n1\t1\n-1\n" +
		"8\n1\t24\n-1\n" +
		"9\n0\t1\n-1\n" +
		"10\n35\tCLASS\n-1\n" +
		"11\n4\t4\t2\t62\t63\n-1\n" +
		"12\n1\tMAGIC\n-1\n" +
		"0\n")

	db, err := ParseDatabase(data)
	if err != nil {
		t.Fatalf("ParseDatabase() failed: %v", err)
	}
	if got, want := db.Locations[1].LongDescription[0], "ROOM"; got != want {
		t.Errorf("long description = %q, want %q", got, want)
	}
	if got, want := db.Locations[1].ShortDescription[0], "SHORT"; got != want {
		t.Errorf("short description = %q, want %q", got, want)
	}
	if got, want := db.Objects[1].States[0][0], "THERE ARE KEYS."; got != want {
		t.Errorf("state description = %q, want %q", got, want)
	}
	if got, want := db.Locations[1].TravelStart, 1; got != want {
		t.Errorf("TravelStart = %d, want %d", got, want)
	}
	if got, want := db.Travel[1].Destination, 2; got != want {
		t.Errorf("travel destination = %d, want %d", got, want)
	}
	if got, want := len(db.Classes), 2; got != want {
		t.Errorf("len(Classes) = %d, want %d", got, want)
	}
	if got, want := db.HintMax, 4; got != want {
		t.Errorf("HintMax = %d, want %d", got, want)
	}
}

func TestParseDatabaseRejectsMissingSection(t *testing.T) {
	if _, err := ParseDatabase([]byte("1\n1\tROOM\n-1\n")); err == nil {
		t.Fatal("ParseDatabase() accepted a database with missing sections")
	}
}

func TestScoringCalculation(t *testing.T) {
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	game.MaxDie = 3
	game.NumDie = 0

	score, maxScore := game.performScoring()
	if maxScore != 350 {
		t.Errorf("maxScore = %d, want 350", maxScore)
	}
	if score <= 0 {
		t.Errorf("initial score = %d, want > 0", score)
	}
}

func TestSaveAndResumeRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	savePath := filepath.Join(tmpDir, "savegame.json")

	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	game.Loc = LocHallOfMists
	game.Holding = 2
	game.Place[ObjLamp] = -1

	if err := game.saveGame(savePath); err != nil {
		t.Fatalf("saveGame() failed: %v", err)
	}

	restored := NewGame(loadTestDatabase(t))
	if err := restored.loadGame(savePath); err != nil {
		t.Fatalf("loadGame() failed: %v", err)
	}

	if restored.Loc != LocHallOfMists {
		t.Errorf("restored Loc = %d, want %d", restored.Loc, LocHallOfMists)
	}
	if restored.Holding != 2 {
		t.Errorf("restored Holding = %d, want 2", restored.Holding)
	}
	if !restored.toting(ObjLamp) {
		t.Error("restored game is not toting the lamp")
	}

	os.Remove(savePath)
}

// newTravelGame returns a game with the standard object layout, captured output
// and a deterministic random source.
func newTravelGame(t *testing.T, randomValue int) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: randomValue}
	return game, buffer
}

func TestUnconditionalMotion(t *testing.T) {
	game, buffer := newTravelGame(t, 0)

	game.Loc = LocEndOfRoad
	result := game.motion(MotionWest)
	if got, want := result.NewLoc, LocHill; got != want {
		t.Errorf("NewLoc = %d, want %d", got, want)
	}
	if !result.Moved || result.Died {
		t.Errorf("result = %+v, want moved and alive", result)
	}
	if game.NewLoc != LocHill {
		t.Errorf("Game.NewLoc = %d, want %d", game.NewLoc, LocHill)
	}
	if game.OldLoc != LocEndOfRoad {
		t.Errorf("OldLoc = %d, want %d", game.OldLoc, LocEndOfRoad)
	}
	if buffer.Len() != 0 {
		t.Errorf("unexpected output %q", buffer.String())
	}
}

func TestProbabilityMotion(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = 5

	// A fixed random value of 0 makes PCT(50) succeed. The success branch
	// points back to room 5, so the player stays put.
	result := game.motion(MotionNorth)
	if result.NewLoc != 5 || result.Moved {
		t.Errorf("successful 50%% exit = %+v, want to stay in room 5", result)
	}

	// A fixed value of 99 makes PCT(50) fail, so the fallback exit to room 6 is
	// used.
	game.Rand = fixedRandom{value: 99}
	game.Loc = 5
	result = game.motion(MotionNorth)
	if result.NewLoc != 6 || !result.Moved {
		t.Errorf("failed 50%% exit = %+v, want room 6", result)
	}
}

func TestTotingConditionalMotion(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = 14

	// DOWN first tries the nugget exit (condition 150, destination 20) and
	// falls back to room 15 when the nugget is not carried.
	result := game.motion(MotionDown)
	if result.NewLoc != LocHallOfMists {
		t.Errorf("DOWN without nugget = %d, want %d", result.NewLoc, LocHallOfMists)
	}

	game.Place[ObjNugget] = -1
	game.Loc = 14
	result = game.motion(MotionDown)
	if result.NewLoc != 20 {
		t.Errorf("DOWN with nugget = %d, want 20", result.NewLoc)
	}
}

func TestPropertyConditionalGrate(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = LocDepression

	// The grate starts locked (PROP 0), so ENTER falls through to the canned
	// "locked steel grate" message.
	game.Prop[ObjGrate] = 0
	result := game.motion(MotionEnter)
	if result.NewLoc != LocDepression {
		t.Errorf("ENTER with locked grate = %d, want %d", result.NewLoc, LocDepression)
	}
	if !strings.Contains(buffer.String(), "LOCKED STEEL GRATE") {
		t.Errorf("locked grate output = %q", buffer.String())
	}

	// Unlocking the grate sets a non-zero property, satisfying condition 303.
	buffer.Reset()
	game.Prop[ObjGrate] = 1
	result = game.motion(MotionEnter)
	if result.NewLoc != LocSmallChamber {
		t.Errorf("ENTER with open grate = %d, want %d", result.NewLoc, LocSmallChamber)
	}
	if buffer.Len() != 0 {
		t.Errorf("unexpected output %q", buffer.String())
	}
}

func TestAtConditionalTroll(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = 117

	// The troll blocks the bridge while it is at either side of the bridge.
	result := game.motion(MotionOver)
	if result.NewLoc != 117 || result.Moved {
		t.Errorf("OVER with troll present = %+v, want to stay", result)
	}
	if !strings.Contains(buffer.String(), "REFUSES TO LET YOU CROSS") {
		t.Errorf("troll output = %q", buffer.String())
	}

	// With the troll gone and the chasm intact, the second alternative reports
	// that there is no longer any way across.
	buffer.Reset()
	game.Place[ObjTroll] = 0
	game.Fixed[ObjTroll] = 0
	game.Prop[ObjChasm] = 1
	result = game.motion(MotionOver)
	if result.NewLoc != 117 {
		t.Errorf("OVER without troll = %d, want 117", result.NewLoc)
	}
	if !strings.Contains(buffer.String(), "NO LONGER ANY WAY ACROSS") {
		t.Errorf("missing bridge output = %q", buffer.String())
	}
}

func TestBackDirect(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = LocHallOfMists
	game.OldLoc = 14
	game.OldLC2 = 13

	result := game.motion(MotionBack)
	if result.NewLoc != 14 || !result.Moved {
		t.Errorf("BACK = %+v, want room 14", result)
	}
	if game.OldLoc != LocHallOfMists {
		t.Errorf("OldLoc = %d, want %d", game.OldLoc, LocHallOfMists)
	}
	if game.OldLC2 != 14 {
		t.Errorf("OldLC2 = %d, want 14", game.OldLC2)
	}
}

func TestBackToSameRoom(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = LocHallOfMists
	game.OldLoc = LocHallOfMists

	result := game.motion(MotionBack)
	if result.NewLoc != LocHallOfMists {
		t.Errorf("BACK to same room = %d, want %d", result.NewLoc, LocHallOfMists)
	}
	if !strings.Contains(buffer.String(), "NO LONGER SEEM TO REMEMBER") {
		t.Errorf("same-room BACK output = %q", buffer.String())
	}
}

func TestBackNoRoute(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = LocEndOfRoad
	game.OldLoc = LocWittsEnd

	result := game.motion(MotionBack)
	if result.NewLoc != LocEndOfRoad {
		t.Errorf("BACK without route = %d, want %d", result.NewLoc, LocEndOfRoad)
	}
	if !strings.Contains(buffer.String(), "CAN'T GET THERE FROM HERE") {
		t.Errorf("no-route BACK output = %q", buffer.String())
	}
}

func TestBackSkipsForcedRoom(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = 14
	game.OldLoc = 16 // Forced-motion room.
	game.OldLC2 = LocHallOfMists

	result := game.motion(MotionBack)
	if result.NewLoc != LocHallOfMists {
		t.Errorf("BACK through forced room = %d, want %d", result.NewLoc, LocHallOfMists)
	}
	if game.OldLoc != 14 {
		t.Errorf("OldLoc = %d, want 14", game.OldLoc)
	}
	if game.OldLC2 != 16 {
		t.Errorf("OldLC2 = %d, want 16", game.OldLC2)
	}
}

func TestBackUsesForcedPath(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = 25
	game.OldLoc = 31 // Forced room: BACK must use OldLC2 instead.
	game.OldLC2 = 89

	// Room 25 has no direct exit to 89. Its CLIMB exit reaches forced room 31,
	// whose first exit in turn leads to 89, so BACK must synthesise CLIMB.
	result := game.motion(MotionBack)
	if result.NewLoc != 31 {
		t.Errorf("BACK forced-path result = %d, want forced room 31", result.NewLoc)
	}
}

func TestLookAndCave(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = LocHallOfMists
	game.Detail = 0
	game.Abbrev[LocHallOfMists] = 3
	game.WZDark = true

	result := game.motion(MotionLook)
	if result.NewLoc != LocHallOfMists || result.Moved {
		t.Errorf("LOOK = %+v, want to stay", result)
	}
	if game.Detail != 1 {
		t.Errorf("Detail = %d, want 1", game.Detail)
	}
	if game.Abbrev[LocHallOfMists] != 0 {
		t.Errorf("Abbrev = %d, want 0", game.Abbrev[LocHallOfMists])
	}
	if game.WZDark {
		t.Error("LOOK left WZDark set")
	}
	if !strings.Contains(buffer.String(), "MORE DETAIL") {
		t.Errorf("LOOK output = %q", buffer.String())
	}

	// After DETAIL reaches three, LOOK is silent.
	buffer.Reset()
	game.Detail = 3
	game.motion(MotionLook)
	if buffer.Len() != 0 {
		t.Errorf("fourth LOOK output = %q, want none", buffer.String())
	}

	buffer.Reset()
	game.Loc = LocEndOfRoad
	game.motion(MotionCave)
	if !strings.Contains(buffer.String(), "SURFACE FOR LONG") {
		t.Errorf("CAVE above ground output = %q", buffer.String())
	}

	buffer.Reset()
	game.Loc = LocSmallChamber
	game.motion(MotionCave)
	if !strings.Contains(buffer.String(), "MORE DETAILED INSTRUCTIONS") {
		t.Errorf("CAVE below ground output = %q", buffer.String())
	}
}

func TestNullAndInapplicableMotions(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = LocEndOfRoad

	result := game.motion(MotionNull)
	if result.NewLoc != LocEndOfRoad || result.Moved {
		t.Errorf("NULL = %+v, want to stay", result)
	}
	if buffer.Len() != 0 {
		t.Errorf("NULL output = %q, want none", buffer.String())
	}

	buffer.Reset()
	game.motion(MotionCrawl)
	if !strings.Contains(buffer.String(), "WHICH WAY?") {
		t.Errorf("CRAWL output = %q", buffer.String())
	}

	buffer.Reset()
	game.motion(MotionNW)
	if !strings.Contains(buffer.String(), "NO WAY TO GO THAT DIRECTION") {
		t.Errorf("NW output = %q", buffer.String())
	}

	// FIND/INVENTORY changes the generic feedback for non-compass words.
	buffer.Reset()
	game.Loc = LocHallOfMists
	game.Verb = VerbFind
	game.motion(MotionRight)
	if !strings.Contains(buffer.String(), "I CAN ONLY TELL YOU") {
		t.Errorf("FIND feedback = %q", buffer.String())
	}

	buffer.Reset()
	game.Verb = 0
	game.motion(MotionXyzzy)
	if !strings.Contains(buffer.String(), "NOTHING HAPPENS") {
		t.Errorf("XYZZY feedback = %q", buffer.String())
	}
}

func TestPloverPassage(t *testing.T) {
	game, buffer := newTravelGame(t, 0)

	// Empty-handed passage works in both directions.
	game.Loc = 99
	result := game.motion(MotionEast)
	if result.NewLoc != 100 {
		t.Errorf("empty-handed passage = %d, want 100", result.NewLoc)
	}

	game.Loc = 100
	result = game.motion(MotionWest)
	if result.NewLoc != 99 {
		t.Errorf("reverse passage = %d, want 99", result.NewLoc)
	}

	// Carrying only the emerald is allowed.
	game.Loc = 99
	game.Place[ObjEmerald] = -1
	game.Holding = 1
	result = game.motion(MotionEast)
	if result.NewLoc != 100 {
		t.Errorf("emerald-only passage = %d, want 100", result.NewLoc)
	}

	// Any other burden blocks the passage.
	buffer.Reset()
	game.Place[ObjEmerald] = 100
	game.Place[ObjKeys] = -1
	game.Holding = 1
	result = game.motion(MotionEast)
	if result.NewLoc != 99 {
		t.Errorf("blocked passage = %d, want to stay", result.NewLoc)
	}
	if !strings.Contains(buffer.String(), "WON'T FIT THROUGH THE TUNNEL") {
		t.Errorf("blocked passage output = %q", buffer.String())
	}
}

func TestPloverTransport(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = LocY2
	game.Place[ObjEmerald] = -1
	game.Holding = 1

	result := game.motion(MotionPlover)
	if result.NewLoc != 100 {
		t.Errorf("PLOVER transport = %d, want 100", result.NewLoc)
	}
	if got, want := game.Place[ObjEmerald], LocY2; got != want {
		t.Errorf("emerald place = %d, want %d", got, want)
	}
	if game.Holding != 0 {
		t.Errorf("Holding = %d, want 0", game.Holding)
	}
	if !containsToken(game.RoomObjects[LocY2], ObjEmerald) {
		t.Error("emerald was not dropped in Y2")
	}
}

func TestTrollBridgeCrossing(t *testing.T) {
	game, _ := newTravelGame(t, 0)
	game.Loc = 117
	game.Prop[ObjTroll] = 0
	game.Place[ObjTroll] = 0
	game.Fixed[ObjTroll] = 0

	result := game.motion(MotionOver)
	if result.NewLoc != 122 || !result.Moved || result.Died {
		t.Errorf("troll crossing = %+v, want room 122", result)
	}
	if game.Prop[ObjTroll] != 1 {
		t.Errorf("troll PROP = %d, want 1 (paid)", game.Prop[ObjTroll])
	}
}

func TestTrollBridgeReset(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = 117
	game.Prop[ObjTroll] = 1
	game.Place[ObjTroll] = 0
	game.Fixed[ObjTroll] = 0

	result := game.motion(MotionOver)
	if result.NewLoc != 117 || result.Moved {
		t.Errorf("troll reset = %+v, want to stay", result)
	}
	if game.Prop[ObjTroll] != 0 {
		t.Errorf("troll PROP = %d, want 0", game.Prop[ObjTroll])
	}
	if game.Place[ObjTroll] != 117 || game.Fixed[ObjTroll] != 122 {
		t.Errorf("troll place/fixed = %d/%d, want 117/122",
			game.Place[ObjTroll], game.Fixed[ObjTroll])
	}
	if !strings.Contains(buffer.String(), "STEPS OUT FROM BENEATH THE BRIDGE") {
		t.Errorf("troll reset output = %q", buffer.String())
	}
}

func TestTrollBridgeCollapsesUnderBear(t *testing.T) {
	game, buffer := newTravelGame(t, 0)
	game.Loc = 117
	game.Prop[ObjTroll] = 0
	game.Place[ObjTroll] = 0
	game.Fixed[ObjTroll] = 0
	game.carry(ObjBear, 130)
	game.Prop[ObjSpices] = -1

	result := game.motion(MotionOver)
	if !result.Died {
		t.Error("bridge collapse did not report death")
	}
	if result.NewLoc != 122 {
		t.Errorf("death destination = %d, want 122", result.NewLoc)
	}
	if game.Prop[ObjChasm] != 1 {
		t.Errorf("chasm PROP = %d, want 1", game.Prop[ObjChasm])
	}
	if game.Prop[ObjTroll] != 2 {
		t.Errorf("troll PROP = %d, want 2", game.Prop[ObjTroll])
	}
	if game.Place[ObjBear] != 122 || game.Fixed[ObjBear] != -1 {
		t.Errorf("bear place/fixed = %d/%d, want 122/-1",
			game.Place[ObjBear], game.Fixed[ObjBear])
	}
	if game.Prop[ObjBear] != 3 {
		t.Errorf("bear PROP = %d, want 3", game.Prop[ObjBear])
	}
	if game.Tally2 != 1 {
		t.Errorf("Tally2 = %d, want 1", game.Tally2)
	}
	if game.OldLC2 != 122 {
		t.Errorf("OldLC2 = %d, want 122", game.OldLC2)
	}
	if game.Holding != 0 {
		t.Errorf("Holding = %d, want 0 after dropping the bear", game.Holding)
	}
	if !strings.Contains(buffer.String(), "BRIDGE BUCKLES") {
		t.Errorf("collapse output = %q", buffer.String())
	}
}

// newObjectVerbGame returns a deterministic game with the object layout and a
// captured output buffer.
func newObjectVerbGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 99}
	return game, buffer
}

func TestTakeObjectAndCarryingLimit(t *testing.T) {
	game, buffer := newObjectVerbGame(t)
	game.Loc = LocBuilding

	result := game.performAction(VerbTake, ObjLamp)
	if !game.toting(ObjLamp) {
		t.Error("TAKE LAMP did not pick up the lamp")
	}
	if game.Holding != 1 {
		t.Errorf("Holding = %d, want 1", game.Holding)
	}
	if result.Moved || result.Died {
		t.Errorf("TAKE result = %+v, want no movement", result)
	}
	if !strings.Contains(buffer.String(), "OK") {
		t.Errorf("TAKE output = %q, want OK", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbTake, ObjLamp)
	if !strings.Contains(buffer.String(), "ALREADY CARRYING IT") {
		t.Errorf("second TAKE output = %q", buffer.String())
	}

	buffer.Reset()
	game.Holding = CarryLimit
	game.performAction(VerbTake, ObjKeys)
	if !strings.Contains(buffer.String(), "CAN'T CARRY ANYTHING MORE") {
		t.Errorf("full-inventory output = %q", buffer.String())
	}

	buffer.Reset()
	game.Loc = LocDepression
	game.performAction(VerbTake, ObjGrate)
	if !strings.Contains(buffer.String(), "CAN'T BE SERIOUS") {
		t.Errorf("fixed-object output = %q", buffer.String())
	}
	if game.toting(ObjGrate) {
		t.Error("TAKE GRATE picked up a fixed object")
	}
}

func TestTakeIntransitive(t *testing.T) {
	game, buffer := newObjectVerbGame(t)

	// Room 106 contains only the magazine, so TAKE with no object is
	// unambiguous.
	game.Loc = 106
	game.performAction(VerbTake, 0)
	if !game.toting(ObjMagazine) {
		t.Error("TAKE with a single object did not pick up the magazine")
	}

	buffer.Reset()
	game.Loc = LocBuilding
	game.performAction(VerbTake, 0)
	if !strings.Contains(buffer.String(), "What?") {
		t.Errorf("ambiguous TAKE output = %q", buffer.String())
	}

	// An active dwarf in the room makes the automatic choice ambiguous.
	game.Loc = 13
	game.Place[ObjBird] = 13
	game.RoomObjects[13] = []int{ObjBird}
	game.DFlag = 2
	game.DLoc[1] = 13
	buffer.Reset()
	game.performAction(VerbTake, 0)
	if !strings.Contains(buffer.String(), "What?") {
		t.Errorf("dwarf-blocked TAKE output = %q", buffer.String())
	}
}

func TestTakeBirdNeedsCageAndFearsRod(t *testing.T) {
	t.Run("rod frightens bird", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 13
		game.carry(ObjRod, game.Place[ObjRod])

		game.performAction(VerbTake, ObjBird)
		if !strings.Contains(buffer.String(), "CANNOT CATCH IT") {
			t.Errorf("rod output = %q", buffer.String())
		}
		if game.Prop[ObjBird] != 0 {
			t.Errorf("bird PROP = %d, want 0", game.Prop[ObjBird])
		}
	})

	t.Run("cage required", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 13

		game.performAction(VerbTake, ObjBird)
		if !strings.Contains(buffer.String(), "CANNOT CARRY IT") {
			t.Errorf("no-cage output = %q", buffer.String())
		}
	})

	t.Run("bird and cage together", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 13
		game.carry(ObjCage, game.Place[ObjCage])

		game.performAction(VerbTake, ObjBird)
		if !game.toting(ObjBird) || !game.toting(ObjCage) {
			t.Error("bird and cage were not carried together")
		}
		if game.Prop[ObjBird] != 1 {
			t.Errorf("bird PROP = %d, want 1", game.Prop[ObjBird])
		}
		if !strings.Contains(buffer.String(), "OK") {
			t.Errorf("bird pickup output = %q", buffer.String())
		}
	})

	t.Run("taking cage brings caged bird", func(t *testing.T) {
		game, _ := newObjectVerbGame(t)
		game.Loc = 10
		game.drop(ObjBird, 10)
		game.Prop[ObjBird] = 1

		game.performAction(VerbTake, ObjCage)
		if !game.toting(ObjCage) || !game.toting(ObjBird) {
			t.Error("taking the cage did not bring the caged bird")
		}
	})
}

func TestTakeLiquids(t *testing.T) {
	t.Run("water fills empty bottle", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = LocEndOfRoad
		game.carry(ObjBottle, game.Place[ObjBottle])
		game.Prop[ObjBottle] = 1

		game.performAction(VerbTake, ObjWater)
		if game.Prop[ObjBottle] != 0 {
			t.Errorf("bottle PROP = %d, want water value 0", game.Prop[ObjBottle])
		}
		if game.Place[ObjWater] != -1 {
			t.Errorf("water Place = %d, want carried", game.Place[ObjWater])
		}
		if !strings.Contains(buffer.String(), "FULL OF WATER") {
			t.Errorf("water output = %q", buffer.String())
		}
	})

	t.Run("oil fills empty bottle", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 24
		game.carry(ObjBottle, game.Place[ObjBottle])
		game.Prop[ObjBottle] = 1

		game.performAction(VerbTake, ObjOil)
		if game.Prop[ObjBottle] != 2 {
			t.Errorf("bottle PROP = %d, want oil value 2", game.Prop[ObjBottle])
		}
		if game.Place[ObjOil] != -1 {
			t.Errorf("oil Place = %d, want carried", game.Place[ObjOil])
		}
		if !strings.Contains(buffer.String(), "FULL OF OIL") {
			t.Errorf("oil output = %q", buffer.String())
		}
	})

	t.Run("bottle must be carried", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = LocEndOfRoad
		game.Prop[ObjBottle] = 1

		game.performAction(VerbTake, ObjWater)
		if !strings.Contains(buffer.String(), "NOTHING IN WHICH TO CARRY IT") {
			t.Errorf("uncarried bottle output = %q", buffer.String())
		}
	})

	t.Run("full bottle rejects another liquid", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 24
		game.carry(ObjBottle, game.Place[ObjBottle])
		game.Prop[ObjBottle] = 0 // Water.

		game.performAction(VerbTake, ObjOil)
		if !strings.Contains(buffer.String(), "ALREADY FULL") {
			t.Errorf("full bottle output = %q", buffer.String())
		}
	})
}

func TestDropSpecials(t *testing.T) {
	t.Run("bird drives away snake", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 19
		game.carry(ObjBird, game.Place[ObjBird])

		game.performAction(VerbDrop, ObjBird)
		if game.Place[ObjSnake] != 0 || game.Prop[ObjSnake] != 1 {
			t.Errorf("snake place/prop = %d/%d, want 0/1", game.Place[ObjSnake], game.Prop[ObjSnake])
		}
		if game.Place[ObjBird] != 19 || game.Prop[ObjBird] != 0 {
			t.Errorf("bird place/prop = %d/%d, want 19/0", game.Place[ObjBird], game.Prop[ObjBird])
		}
		if !strings.Contains(buffer.String(), "DRIVES THE SNAKE AWAY") {
			t.Errorf("bird/snake output = %q", buffer.String())
		}
	})

	t.Run("bird attacks dragon", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 119
		game.carry(ObjBird, game.Place[ObjBird])

		game.performAction(VerbDrop, ObjBird)
		if game.Place[ObjBird] != 0 {
			t.Errorf("bird Place = %d, want destroyed", game.Place[ObjBird])
		}
		if game.Tally2 != 1 {
			t.Errorf("Tally2 = %d, want 1", game.Tally2)
		}
		if !strings.Contains(buffer.String(), "BURNT TO A CINDER") {
			t.Errorf("bird/dragon output = %q", buffer.String())
		}
	})

	t.Run("coins buy batteries", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 140
		game.carry(ObjCoins, game.Place[ObjCoins])

		game.performAction(VerbDrop, ObjCoins)
		if game.Place[ObjCoins] != 0 {
			t.Errorf("coins Place = %d, want destroyed", game.Place[ObjCoins])
		}
		if game.Place[ObjBatteries] != 140 {
			t.Errorf("batteries Place = %d, want 140", game.Place[ObjBatteries])
		}
		if !strings.Contains(buffer.String(), "FRESH BATTERIES") {
			t.Errorf("vending output = %q", buffer.String())
		}
	})

	t.Run("bear chases troll", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 117
		game.carry(ObjBear, game.Place[ObjBear])

		game.performAction(VerbDrop, ObjBear)
		if game.Place[ObjTroll] != 0 || game.Prop[ObjTroll] != 2 {
			t.Errorf("troll place/prop = %d/%d, want 0/2", game.Place[ObjTroll], game.Prop[ObjTroll])
		}
		if game.Place[ObjTroll2] != 117 || game.Fixed[ObjTroll2] != 122 {
			t.Errorf("troll2 place/fixed = %d/%d, want 117/122", game.Place[ObjTroll2], game.Fixed[ObjTroll2])
		}
		if game.Place[ObjBear] != 117 {
			t.Errorf("bear Place = %d, want 117", game.Place[ObjBear])
		}
		if !strings.Contains(buffer.String(), "LUMBERS TOWARD THE TROLL") {
			t.Errorf("bear/troll output = %q", buffer.String())
		}
	})

	t.Run("vase shatters away from pillow room", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 97
		game.carry(ObjVase, game.Place[ObjVase])

		game.performAction(VerbDrop, ObjVase)
		if game.Prop[ObjVase] != 2 || game.Fixed[ObjVase] != -1 {
			t.Errorf("vase prop/fixed = %d/%d, want 2/-1", game.Prop[ObjVase], game.Fixed[ObjVase])
		}
		if !strings.Contains(buffer.String(), "DROPS WITH A DELICATE CRASH") {
			t.Errorf("vase output = %q", buffer.String())
		}
	})

	t.Run("vase is safe in pillow room", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 96
		game.carry(ObjVase, game.Place[ObjVase])

		game.performAction(VerbDrop, ObjVase)
		if game.Place[ObjVase] != 96 {
			t.Errorf("vase Place = %d, want 96", game.Place[ObjVase])
		}
		if !strings.Contains(buffer.String(), "OK") {
			t.Errorf("safe vase output = %q", buffer.String())
		}
	})
}

func TestOpenLockGrateAndDoor(t *testing.T) {
	game, buffer := newObjectVerbGame(t)
	game.Loc = LocDepression
	game.carry(ObjKeys, game.Place[ObjKeys])
	game.Prop[ObjGrate] = 0

	game.performAction(VerbOpen, ObjGrate)
	if game.Prop[ObjGrate] != 1 {
		t.Errorf("grate PROP = %d, want 1", game.Prop[ObjGrate])
	}
	if !strings.Contains(buffer.String(), "NOW UNLOCKED") {
		t.Errorf("unlock output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbOpen, ObjGrate)
	if !strings.Contains(buffer.String(), "ALREADY UNLOCKED") {
		t.Errorf("re-unlock output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbLock, ObjGrate)
	if game.Prop[ObjGrate] != 0 {
		t.Errorf("grate PROP = %d, want 0", game.Prop[ObjGrate])
	}
	if !strings.Contains(buffer.String(), "NOW LOCKED") {
		t.Errorf("lock output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbLock, ObjGrate)
	if !strings.Contains(buffer.String(), "ALREADY LOCKED") {
		t.Errorf("re-lock output = %q", buffer.String())
	}

	// Without the keys the grate cannot be unlocked.
	game.move(ObjKeys, LocBuilding)
	buffer.Reset()
	game.performAction(VerbOpen, ObjGrate)
	if !strings.Contains(buffer.String(), "YOU HAVE NO KEYS") {
		t.Errorf("missing-keys output = %q", buffer.String())
	}

	// The rusty door only reports its state; oil is handled by POUR.
	game.Loc = 94
	game.Prop[ObjDoor] = 0
	buffer.Reset()
	game.performAction(VerbOpen, ObjDoor)
	if !strings.Contains(buffer.String(), "EXTREMELY RUSTY") {
		t.Errorf("door output = %q", buffer.String())
	}
	game.Prop[ObjDoor] = 1
	buffer.Reset()
	game.performAction(VerbOpen, ObjDoor)
	if !strings.Contains(buffer.String(), "OK") {
		t.Errorf("open door output = %q", buffer.String())
	}
}

func TestOpenClamAndOyster(t *testing.T) {
	t.Run("clam yields pearl", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 103
		game.carry(ObjTrident, game.Place[ObjTrident])

		game.performAction(VerbOpen, ObjClam)
		if game.Place[ObjClam] != 0 {
			t.Errorf("clam Place = %d, want destroyed", game.Place[ObjClam])
		}
		if game.Place[ObjOyster] != 103 {
			t.Errorf("oyster Place = %d, want 103", game.Place[ObjOyster])
		}
		if game.Place[ObjPearl] != LocShellRoom {
			t.Errorf("pearl Place = %d, want %d", game.Place[ObjPearl], LocShellRoom)
		}
		if !strings.Contains(buffer.String(), "PEARL FALLS OUT") {
			t.Errorf("clam output = %q", buffer.String())
		}
	})

	t.Run("oyster reveals nothing", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 103
		game.drop(ObjOyster, 103)
		game.carry(ObjTrident, game.Place[ObjTrident])

		game.performAction(VerbOpen, ObjOyster)
		if game.Place[ObjOyster] != 103 {
			t.Errorf("oyster Place = %d, want unchanged", game.Place[ObjOyster])
		}
		if game.Place[ObjPearl] != 0 {
			t.Errorf("pearl Place = %d, want none", game.Place[ObjPearl])
		}
		if !strings.Contains(buffer.String(), "NOTHING BUT OYSTER") {
			t.Errorf("oyster output = %q", buffer.String())
		}
	})

	t.Run("clam needs trident", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 103

		game.performAction(VerbOpen, ObjClam)
		if !strings.Contains(buffer.String(), "STRONG ENOUGH TO OPEN THE CLAM") {
			t.Errorf("no-trident output = %q", buffer.String())
		}
	})
}

func TestOpenAndLockChain(t *testing.T) {
	t.Run("unlock chain frees bear", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 130
		game.carry(ObjKeys, game.Place[ObjKeys])
		game.Prop[ObjChain] = 1
		game.Prop[ObjBear] = 2

		game.performAction(VerbOpen, ObjChain)
		if game.Prop[ObjChain] != 0 || game.Fixed[ObjChain] != 0 {
			t.Errorf("chain prop/fixed = %d/%d, want 0/0", game.Prop[ObjChain], game.Fixed[ObjChain])
		}
		if game.Prop[ObjBear] != 2 || game.Fixed[ObjBear] != 0 {
			t.Errorf("bear prop/fixed = %d/%d, want 2/0", game.Prop[ObjBear], game.Fixed[ObjBear])
		}
		if !strings.Contains(buffer.String(), "CHAIN IS NOW UNLOCKED") {
			t.Errorf("chain output = %q", buffer.String())
		}
	})

	t.Run("blocked by bear", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 130
		game.carry(ObjKeys, game.Place[ObjKeys])
		game.Prop[ObjChain] = 1
		game.Prop[ObjBear] = 0

		game.performAction(VerbOpen, ObjChain)
		if !strings.Contains(buffer.String(), "NO WAY TO GET PAST THE BEAR") {
			t.Errorf("bear-blocked output = %q", buffer.String())
		}
	})

	t.Run("lock chain", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 130
		game.carry(ObjKeys, game.Place[ObjKeys])
		game.Prop[ObjChain] = 0
		game.Fixed[ObjChain] = 0

		game.performAction(VerbLock, ObjChain)
		if game.Prop[ObjChain] != 2 || game.Fixed[ObjChain] != -1 {
			t.Errorf("chain prop/fixed = %d/%d, want 2/-1", game.Prop[ObjChain], game.Fixed[ObjChain])
		}
		if !strings.Contains(buffer.String(), "CHAIN IS NOW LOCKED") {
			t.Errorf("lock-chain output = %q", buffer.String())
		}
	})
}

func TestLightAndExtinguish(t *testing.T) {
	game, buffer := newObjectVerbGame(t)
	game.Loc = LocBuilding
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Limit = 100

	result := game.performAction(VerbLight, ObjLamp)
	if game.Prop[ObjLamp] != 1 {
		t.Errorf("lamp PROP = %d, want 1", game.Prop[ObjLamp])
	}
	if result.Redescribe {
		t.Error("LIGHT requested a redescription in a lit room")
	}
	if !strings.Contains(buffer.String(), "LAMP IS NOW ON") {
		t.Errorf("LIGHT output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbExtinguish, ObjLamp)
	if game.Prop[ObjLamp] != 0 {
		t.Errorf("lamp PROP = %d, want 0", game.Prop[ObjLamp])
	}
	if !strings.Contains(buffer.String(), "LAMP IS NOW OFF") {
		t.Errorf("OFF output = %q", buffer.String())
	}
	if strings.Contains(buffer.String(), "PITCH DARK") {
		t.Errorf("OFF in a lit room printed the darkness warning: %q", buffer.String())
	}

	// Turning the lamp off in a dark room prints the warning.
	game.Loc = LocHallOfMists
	game.Prop[ObjLamp] = 1
	buffer.Reset()
	game.performAction(VerbExtinguish, ObjLamp)
	if !strings.Contains(buffer.String(), "PITCH DARK") {
		t.Errorf("dark OFF output = %q", buffer.String())
	}

	// A dead lamp reports that it has run out of power.
	game.Prop[ObjLamp] = 0
	game.Limit = -1
	buffer.Reset()
	game.performAction(VerbLight, ObjLamp)
	if !strings.Contains(buffer.String(), "RUN OUT OF POWER") {
		t.Errorf("dead lamp output = %q", buffer.String())
	}

	// Without the lamp, LIGHT uses the ACTSPK default.
	game.move(ObjLamp, LocBuilding)
	buffer.Reset()
	game.performAction(VerbLight, ObjLamp)
	if !strings.Contains(buffer.String(), "NO SOURCE OF LIGHT") {
		t.Errorf("missing lamp output = %q", buffer.String())
	}
}

func TestLightRedescribesDarkRoom(t *testing.T) {
	game, _ := newObjectVerbGame(t)
	game.Loc = LocHallOfMists
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Prop[ObjLamp] = 0
	game.WZDark = true

	result := game.performAction(VerbLight, ObjLamp)
	if !result.Redescribe {
		t.Error("LIGHT in a previously dark room did not request redescription")
	}
}

func TestWaveRodAtFissure(t *testing.T) {
	game, buffer := newObjectVerbGame(t)
	game.Loc = 17
	game.carry(ObjRod, game.Place[ObjRod])

	game.performAction(VerbWave, ObjRod)
	if game.Prop[ObjFissure] != 1 {
		t.Errorf("fissure PROP = %d, want 1", game.Prop[ObjFissure])
	}
	if !strings.Contains(buffer.String(), "CRYSTAL BRIDGE NOW SPANS") {
		t.Errorf("first WAVE output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbWave, ObjRod)
	if game.Prop[ObjFissure] != 0 {
		t.Errorf("fissure PROP = %d, want 0", game.Prop[ObjFissure])
	}
	if !strings.Contains(buffer.String(), "CRYSTAL BRIDGE HAS VANISHED") {
		t.Errorf("second WAVE output = %q", buffer.String())
	}

	// Away from the fissure the rod does nothing.
	game.Loc = LocHallOfMists
	buffer.Reset()
	game.performAction(VerbWave, ObjRod)
	if !strings.Contains(buffer.String(), "NOTHING HAPPENS") {
		t.Errorf("wrong-room WAVE output = %q", buffer.String())
	}

	// Waving an object that is not carried reports the standard failure.
	game.move(ObjRod, LocHallOfMists)
	buffer.Reset()
	game.performAction(VerbWave, ObjRod)
	if !strings.Contains(buffer.String(), "AREN'T CARRYING IT") {
		t.Errorf("uncarried WAVE output = %q", buffer.String())
	}
}

func TestThrowAxeAndTreasure(t *testing.T) {
	t.Run("axe kills dwarf", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 19
		game.DFlag = 2
		game.DLoc[1] = 19
		game.carry(ObjAxe, game.Place[ObjAxe])
		game.Rand = fixedRandom{value: 1}

		game.performAction(VerbThrow, ObjAxe)
		if game.DLoc[1] != 0 {
			t.Errorf("dwarf location = %d, want 0", game.DLoc[1])
		}
		if game.DKill != 1 {
			t.Errorf("DKill = %d, want 1", game.DKill)
		}
		if game.Place[ObjAxe] != 19 {
			t.Errorf("axe Place = %d, want 19", game.Place[ObjAxe])
		}
		if !strings.Contains(buffer.String(), "KILLED A LITTLE DWARF") {
			t.Errorf("kill output = %q", buffer.String())
		}
	})

	t.Run("axe misses dwarf", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 19
		game.DFlag = 2
		game.DLoc[1] = 19
		game.carry(ObjAxe, game.Place[ObjAxe])
		game.Rand = fixedRandom{value: 0}

		game.performAction(VerbThrow, ObjAxe)
		if game.DLoc[1] != 19 {
			t.Errorf("dwarf location = %d, want unchanged", game.DLoc[1])
		}
		if !strings.Contains(buffer.String(), "DODGES OUT OF THE WAY") {
			t.Errorf("miss output = %q", buffer.String())
		}
	})

	t.Run("axe versus dragon", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 119
		game.carry(ObjAxe, game.Place[ObjAxe])

		game.performAction(VerbThrow, ObjAxe)
		if game.Place[ObjAxe] != 119 {
			t.Errorf("axe Place = %d, want 119", game.Place[ObjAxe])
		}
		if !strings.Contains(buffer.String(), "BOUNCES HARMLESSLY") {
			t.Errorf("dragon output = %q", buffer.String())
		}
	})

	t.Run("axe versus troll", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 117
		game.carry(ObjAxe, game.Place[ObjAxe])

		game.performAction(VerbThrow, ObjAxe)
		if !strings.Contains(buffer.String(), "CATCHES THE AXE") {
			t.Errorf("troll output = %q", buffer.String())
		}
	})

	t.Run("axe versus bear", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 130
		game.carry(ObjAxe, game.Place[ObjAxe])

		game.performAction(VerbThrow, ObjAxe)
		if game.Fixed[ObjAxe] != -1 || game.Prop[ObjAxe] != 1 {
			t.Errorf("axe fixed/prop = %d/%d, want -1/1", game.Fixed[ObjAxe], game.Prop[ObjAxe])
		}
		if !strings.Contains(buffer.String(), "MISSES AND LANDS NEAR THE BEAR") {
			t.Errorf("bear output = %q", buffer.String())
		}
	})

	t.Run("treasure satisfies troll", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 117
		game.carry(ObjNugget, game.Place[ObjNugget])

		game.performAction(VerbThrow, ObjNugget)
		if game.Place[ObjNugget] != 0 {
			t.Errorf("nugget Place = %d, want destroyed", game.Place[ObjNugget])
		}
		if game.Place[ObjTroll] != 0 {
			t.Errorf("troll Place = %d, want gone", game.Place[ObjTroll])
		}
		if game.Place[ObjTroll2] != 117 || game.Fixed[ObjTroll2] != 122 {
			t.Errorf("troll2 place/fixed = %d/%d, want 117/122", game.Place[ObjTroll2], game.Fixed[ObjTroll2])
		}
		if !strings.Contains(buffer.String(), "CATCHES YOUR TREASURE") {
			t.Errorf("troll treasure output = %q", buffer.String())
		}
	})

	t.Run("food tames bear", func(t *testing.T) {
		game, buffer := newObjectVerbGame(t)
		game.Loc = 130
		game.carry(ObjFood, game.Place[ObjFood])

		game.performAction(VerbThrow, ObjFood)
		if game.Place[ObjFood] != 0 {
			t.Errorf("food Place = %d, want destroyed", game.Place[ObjFood])
		}
		if game.Prop[ObjBear] != 1 {
			t.Errorf("bear PROP = %d, want 1", game.Prop[ObjBear])
		}
		if !strings.Contains(buffer.String(), "WOLFS DOWN YOUR FOOD") {
			t.Errorf("bear food output = %q", buffer.String())
		}
	})
}

// newWorldVerbGame returns a deterministic game with initialized objects and
// captured output for the environmental and informational verb tests.
func newWorldVerbGame(t *testing.T) (*Game, *bytes.Buffer) {
	t.Helper()
	game := NewGame(loadTestDatabase(t))
	game.InitObjects()
	buffer := &bytes.Buffer{}
	game.Out = buffer
	game.BlankLine = false
	game.Rand = fixedRandom{value: 99}
	return game, buffer
}

// carryWater puts the bottle in the player's hands filled with water.
func carryWater(game *Game) {
	game.carry(ObjBottle, game.Place[ObjBottle])
	game.Prop[ObjBottle] = 0
	game.Place[ObjWater] = -1
}

// carryOil puts the bottle in the player's hands filled with oil.
func carryOil(game *Game) {
	game.carry(ObjBottle, game.Place[ObjBottle])
	game.Prop[ObjBottle] = 2
	game.Place[ObjOil] = -1
}

// lightLamp puts a lit brass lantern in the player's hands.
func lightLamp(game *Game) {
	game.carry(ObjLamp, game.Place[ObjLamp])
	game.Prop[ObjLamp] = 1
}

func TestAttackEnemies(t *testing.T) {
	t.Run("snake blocks attack", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 19

		result := game.performAction(VerbKill, 0)
		if result.Moved || result.Ended {
			t.Errorf("attack result = %+v, want no movement", result)
		}
		if !strings.Contains(buffer.String(), "ATTACKING THE SNAKE") {
			t.Errorf("snake attack output = %q", buffer.String())
		}
	})

	t.Run("troll and bear are tough", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 117
		game.performAction(VerbKill, 0)
		if !strings.Contains(buffer.String(), "TROLLS ARE CLOSE RELATIVES") {
			t.Errorf("troll attack output = %q", buffer.String())
		}

		buffer.Reset()
		game.Loc = 130
		game.performAction(VerbKill, 0)
		if !strings.Contains(buffer.String(), "BEAR HANDS") {
			t.Errorf("bear attack output = %q", buffer.String())
		}
	})

	t.Run("clam shell is impervious", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 103
		game.performAction(VerbKill, 0)
		if !strings.Contains(buffer.String(), "SHELL IS VERY STRONG") {
			t.Errorf("clam attack output = %q", buffer.String())
		}
	})

	t.Run("bird dies and costs a treasure", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 13
		before := game.Tally2

		game.performAction(VerbKill, 0)
		if !strings.Contains(buffer.String(), "LITTLE BIRD IS NOW DEAD") {
			t.Errorf("bird attack output = %q", buffer.String())
		}
		if game.Place[ObjBird] != 0 || game.Prop[ObjBird] != 0 {
			t.Errorf("bird state = place %d prop %d, want destroyed", game.Place[ObjBird], game.Prop[ObjBird])
		}
		if game.Tally2 != before+1 {
			t.Errorf("Tally2 = %d, want %d", game.Tally2, before+1)
		}
	})

	t.Run("dwarf can be attacked", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocHallOfMists
		game.DFlag = 2
		game.DLoc[1] = game.Loc

		game.performAction(VerbKill, 0)
		if !strings.Contains(buffer.String(), "WITH WHAT?") {
			t.Errorf("dwarf attack output = %q", buffer.String())
		}
	})
}

func TestAttackDwarfDuringClosingEndsGame(t *testing.T) {
	game, buffer := newWorldVerbGame(t)
	game.Loc = LocHallOfMists
	game.DFlag = 2
	game.DLoc[1] = game.Loc
	game.Closed = true

	result := game.performAction(VerbKill, 0)
	if !result.Ended {
		t.Errorf("attack result = %+v, want Ended", result)
	}
	if !strings.Contains(buffer.String(), "RESULTING RUCKUS") {
		t.Errorf("closing attack output = %q", buffer.String())
	}
}

func TestBareHandedDragonEasterEgg(t *testing.T) {
	game, buffer := newWorldVerbGame(t)
	game.Loc = 119
	game.In = strings.NewReader("Y\n")

	result := game.performAction(VerbKill, 0)
	if !result.Moved || result.NewLoc != 120 {
		t.Fatalf("dragon result = %+v, want move to room 120", result)
	}
	if game.Loc != 120 {
		t.Errorf("Loc = %d, want 120", game.Loc)
	}
	if game.Prop[ObjDragon] != 2 {
		t.Errorf("dragon Prop = %d, want 2", game.Prop[ObjDragon])
	}
	if game.Prop[ObjRug] != 0 {
		t.Errorf("rug Prop = %d, want 0", game.Prop[ObjRug])
	}
	if game.Fixed[ObjDragon] != -1 {
		t.Errorf("dragon Fixed = %d, want -1", game.Fixed[ObjDragon])
	}
	if game.Place[ObjRug] != 120 {
		t.Errorf("rug Place = %d, want 120", game.Place[ObjRug])
	}
	if !strings.Contains(buffer.String(), "CONGRATULATIONS") {
		t.Errorf("dragon output = %q", buffer.String())
	}

	buffer.Reset()
	game.performAction(VerbKill, ObjDragon)
	if !strings.Contains(buffer.String(), "ALREADY DEAD") {
		t.Errorf("dead dragon output = %q", buffer.String())
	}
}

func TestAttackDragonDeclined(t *testing.T) {
	game, _ := newWorldVerbGame(t)
	game.Loc = 119
	game.In = strings.NewReader("N\n")

	result := game.performAction(VerbKill, 0)
	if result.Moved {
		t.Errorf("declined dragon attack result = %+v, want no movement", result)
	}
	if game.Prop[ObjDragon] != 0 {
		t.Errorf("dragon Prop = %d, want 0", game.Prop[ObjDragon])
	}
}

func TestPourWaterGrowsBeanstalk(t *testing.T) {
	game, buffer := newWorldVerbGame(t)
	game.Loc = 25
	game.Prop[ObjPlant] = 0

	carryWater(game)
	result := game.performAction(VerbPour, ObjWater)
	if !result.Redescribe {
		t.Error("first watering did not request a room description")
	}
	if game.Prop[ObjPlant] != 2 || game.Prop[ObjPlant2] != 1 {
		t.Errorf("after first watering plant = %d plant2 = %d, want 2/1", game.Prop[ObjPlant], game.Prop[ObjPlant2])
	}
	if !strings.Contains(buffer.String(), "FURIOUS GROWTH") {
		t.Errorf("first watering output = %q", buffer.String())
	}

	carryWater(game)
	buffer.Reset()
	game.performAction(VerbPour, ObjWater)
	if game.Prop[ObjPlant] != 4 || game.Prop[ObjPlant2] != 2 {
		t.Errorf("after second watering plant = %d plant2 = %d, want 4/2", game.Prop[ObjPlant], game.Prop[ObjPlant2])
	}
	if !strings.Contains(buffer.String(), "GROWS EXPLOSIVELY") {
		t.Errorf("second watering output = %q", buffer.String())
	}

	carryWater(game)
	buffer.Reset()
	game.performAction(VerbPour, ObjWater)
	if game.Prop[ObjPlant] != 0 || game.Prop[ObjPlant2] != 0 {
		t.Errorf("after third watering plant = %d plant2 = %d, want 0/0", game.Prop[ObjPlant], game.Prop[ObjPlant2])
	}
	if !strings.Contains(buffer.String(), "OVER-WATERED") {
		t.Errorf("third watering output = %q", buffer.String())
	}
}

func TestPourOilAndDoor(t *testing.T) {
	t.Run("oil on the plant is refused", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 25
		carryOil(game)

		game.performAction(VerbPour, ObjOil)
		if !strings.Contains(buffer.String(), "INDIGNANTLY SHAKES") {
			t.Errorf("oil plant output = %q", buffer.String())
		}
		if game.Prop[ObjBottle] != 1 || game.Place[ObjOil] != 0 {
			t.Errorf("bottle = %d oil place = %d, want emptied", game.Prop[ObjBottle], game.Place[ObjOil])
		}
		if game.Prop[ObjPlant] != 0 {
			t.Errorf("plant Prop = %d, want unchanged", game.Prop[ObjPlant])
		}
	})

	t.Run("oil frees the door", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 94
		carryOil(game)
		game.Prop[ObjDoor] = 0

		game.performAction(VerbPour, ObjOil)
		if game.Prop[ObjDoor] != 1 {
			t.Errorf("door Prop = %d, want 1", game.Prop[ObjDoor])
		}
		if !strings.Contains(buffer.String(), "OIL HAS FREED UP THE HINGES") {
			t.Errorf("oil door output = %q", buffer.String())
		}
	})

	t.Run("water rusts the door again", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 94
		carryWater(game)
		game.Prop[ObjDoor] = 1

		game.performAction(VerbPour, ObjWater)
		if game.Prop[ObjDoor] != 0 {
			t.Errorf("door Prop = %d, want 0", game.Prop[ObjDoor])
		}
		if !strings.Contains(buffer.String(), "THOROUGHLY RUSTED NOW") {
			t.Errorf("water door output = %q", buffer.String())
		}
	})

	t.Run("pouring in the open wets the ground", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		carryWater(game)

		game.performAction(VerbPour, 0)
		if !strings.Contains(buffer.String(), "BOTTLE IS EMPTY AND THE GROUND IS WET") {
			t.Errorf("ground pour output = %q", buffer.String())
		}
	})
}

func TestEatDrinkRub(t *testing.T) {
	t.Run("eat food", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding

		game.performAction(VerbEat, 0)
		if !strings.Contains(buffer.String(), "DELICIOUS") {
			t.Errorf("eat output = %q", buffer.String())
		}
		if game.Place[ObjFood] != 0 {
			t.Errorf("food Place = %d, want destroyed", game.Place[ObjFood])
		}
	})

	t.Run("eating a creature is ridiculous", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 13

		game.performAction(VerbEat, ObjBird)
		if !strings.Contains(buffer.String(), "LOST MY APPETITE") {
			t.Errorf("eat bird output = %q", buffer.String())
		}
	})

	t.Run("drink from the bottle", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		carryWater(game)

		game.performAction(VerbDrink, 0)
		if !strings.Contains(buffer.String(), "BOTTLE OF WATER IS NOW EMPTY") {
			t.Errorf("drink bottle output = %q", buffer.String())
		}
		if game.Prop[ObjBottle] != 1 || game.Place[ObjWater] != 0 {
			t.Errorf("bottle = %d water place = %d, want emptied", game.Prop[ObjBottle], game.Place[ObjWater])
		}
	})

	t.Run("drink from the stream", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocValley

		game.performAction(VerbDrink, 0)
		if !strings.Contains(buffer.String(), "TAKEN A DRINK FROM THE STREAM") {
			t.Errorf("stream drink output = %q", buffer.String())
		}
	})

	t.Run("drinking oil is ridiculous", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		carryOil(game)

		game.performAction(VerbDrink, ObjOil)
		if !strings.Contains(buffer.String(), "DON'T BE RIDICULOUS") {
			t.Errorf("oil drink output = %q", buffer.String())
		}
	})

	t.Run("rub the lamp and other things", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding

		game.performAction(VerbRub, ObjLamp)
		if !strings.Contains(buffer.String(), "RUBBING THE ELECTRIC LAMP") {
			t.Errorf("rub lamp output = %q", buffer.String())
		}

		buffer.Reset()
		game.performAction(VerbRub, ObjFood)
		if !strings.Contains(buffer.String(), "PECULIAR") {
			t.Errorf("rub food output = %q", buffer.String())
		}
	})
}

func TestFillBottleAndVase(t *testing.T) {
	t.Run("fill bottle with water", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocValley
		game.carry(ObjBottle, game.Place[ObjBottle])
		game.Prop[ObjBottle] = 1

		game.performAction(VerbFill, ObjBottle)
		if game.Prop[ObjBottle] != 0 {
			t.Errorf("bottle Prop = %d, want water", game.Prop[ObjBottle])
		}
		if !strings.Contains(buffer.String(), "NOW FULL OF WATER") {
			t.Errorf("fill output = %q", buffer.String())
		}
	})

	t.Run("fill vase shatters it", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocValley
		game.carry(ObjVase, game.Place[ObjVase])

		game.performAction(VerbFill, ObjVase)
		if game.Prop[ObjVase] != 2 || game.Fixed[ObjVase] != -1 {
			t.Errorf("vase = prop %d fixed %d, want shattered and fixed", game.Prop[ObjVase], game.Fixed[ObjVase])
		}
		if !strings.Contains(buffer.String(), "SUDDEN CHANGE IN TEMPERATURE") {
			t.Errorf("vase fill output = %q", buffer.String())
		}
	})

	t.Run("fill vase without liquid", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 2
		game.carry(ObjVase, game.Place[ObjVase])

		game.performAction(VerbFill, ObjVase)
		if !strings.Contains(buffer.String(), "NOTHING HERE WITH WHICH TO FILL THE VASE") {
			t.Errorf("dry vase output = %q", buffer.String())
		}
	})

	t.Run("cannot fill other objects", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocValley

		game.performAction(VerbFill, ObjLamp)
		if !strings.Contains(buffer.String(), "CAN'T FILL THAT") {
			t.Errorf("fill lamp output = %q", buffer.String())
		}
	})
}

func TestFeedAnimalsAndDwarves(t *testing.T) {
	t.Run("feed the bear", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 130
		game.carry(ObjFood, game.Place[ObjFood])

		game.performAction(VerbFeed, ObjBear)
		if !strings.Contains(buffer.String(), "EAGERLY WOLFS DOWN") {
			t.Errorf("feed bear output = %q", buffer.String())
		}
		if game.Prop[ObjBear] != 1 || game.Place[ObjFood] != 0 {
			t.Errorf("bear = %d food place = %d, want tamed and eaten", game.Prop[ObjBear], game.Place[ObjFood])
		}
		if game.Fixed[ObjAxe] != 0 || game.Prop[ObjAxe] != 0 {
			t.Errorf("axe = fixed %d prop %d, want released", game.Fixed[ObjAxe], game.Prop[ObjAxe])
		}
	})

	t.Run("bird distracts the snake", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 19
		game.drop(ObjBird, game.Loc)
		before := game.Tally2

		game.performAction(VerbFeed, ObjSnake)
		if !strings.Contains(buffer.String(), "DEVOURED YOUR BIRD") {
			t.Errorf("feed snake output = %q", buffer.String())
		}
		if game.Place[ObjBird] != 0 {
			t.Errorf("bird Place = %d, want destroyed", game.Place[ObjBird])
		}
		if game.Tally2 != before+1 {
			t.Errorf("Tally2 = %d, want %d", game.Tally2, before+1)
		}
	})

	t.Run("feeding a dwarf raises DFLAG", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 15
		game.DFlag = 2
		game.drop(ObjFood, game.Loc)

		game.performAction(VerbFeed, ObjDwarf)
		if !strings.Contains(buffer.String(), "DWARVES EAT ONLY COAL") {
			t.Errorf("feed dwarf output = %q", buffer.String())
		}
		if game.DFlag != 3 {
			t.Errorf("DFlag = %d, want 3", game.DFlag)
		}
	})

	t.Run("no bird seed", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbFeed, ObjBird)
		if !strings.Contains(buffer.String(), "NO BIRD SEED") {
			t.Errorf("feed bird output = %q", buffer.String())
		}
	})
}

func TestSayAndMagicWords(t *testing.T) {
	t.Run("say echoes the second word", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbSay, 0, "SAY", "HELLO")
		if !strings.Contains(buffer.String(), "Okay, \"HELLO\".") {
			t.Errorf("SAY output = %q", buffer.String())
		}
	})

	t.Run("say magic word moves the player", func(t *testing.T) {
		game, _ := newWorldVerbGame(t)
		game.Loc = LocBuilding
		game.In = strings.NewReader("SAY XYZZY\n")

		command, err := game.parseCommand()
		if err != nil {
			t.Fatalf("parseCommand() error = %v", err)
		}
		result := game.performCommand(command)
		if !result.Moved || result.NewLoc != 11 {
			t.Fatalf("SAY XYZZY result = %+v, want move to room 11", result)
		}
	})

	t.Run("fee fie foe foo", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 92

		game.performAction(VerbFoo, 0, "FEE")
		if game.FooBar != 1 {
			t.Errorf("FooBar after FEE = %d, want 1", game.FooBar)
		}
		if !strings.Contains(buffer.String(), "OK") {
			t.Errorf("FEE output = %q", buffer.String())
		}

		game.performAction(VerbFoo, 0, "FIE")
		game.performAction(VerbFoo, 0, "FOE")
		if game.FooBar != 3 {
			t.Errorf("FooBar after FOE = %d, want 3", game.FooBar)
		}
		game.performAction(VerbFoo, 0, "FOO")
		if game.FooBar != 0 {
			t.Errorf("FooBar after FOO = %d, want 0", game.FooBar)
		}
	})

	t.Run("out of order magic words", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbFoo, 0, "FIE")
		if !strings.Contains(buffer.String(), "NOTHING HAPPENS") {
			t.Errorf("wrong-order output = %q", buffer.String())
		}
	})

	t.Run("say fee starts the sequence", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbSay, 0, "SAY", "FEE")
		if game.FooBar != 1 {
			t.Errorf("FooBar = %d, want 1", game.FooBar)
		}
		if !strings.Contains(buffer.String(), "OK") {
			t.Errorf("SAY FEE output = %q", buffer.String())
		}
	})
}

func TestFindInventoryBrief(t *testing.T) {
	t.Run("find carried object", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		game.carry(ObjLamp, game.Place[ObjLamp])

		game.performAction(VerbFind, ObjLamp)
		if !strings.Contains(buffer.String(), "ALREADY CARRYING IT") {
			t.Errorf("find output = %q", buffer.String())
		}
	})

	t.Run("find visible object", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding

		game.performAction(VerbFind, ObjFood)
		if !strings.Contains(buffer.String(), "RIGHT HERE WITH YOU") {
			t.Errorf("find food output = %q", buffer.String())
		}
	})

	t.Run("inventory lists carried objects", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		game.carry(ObjLamp, game.Place[ObjLamp])
		game.carry(ObjBottle, game.Place[ObjBottle])

		game.performAction(VerbInventory, 0)
		if !strings.Contains(buffer.String(), "CURRENTLY HOLDING") {
			t.Errorf("inventory header missing in %q", buffer.String())
		}
		if !strings.Contains(buffer.String(), "BRASS LANTERN") {
			t.Errorf("inventory lamp missing in %q", buffer.String())
		}
	})

	t.Run("empty inventory", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbInventory, 0)
		if !strings.Contains(buffer.String(), "NOT CARRYING ANYTHING") {
			t.Errorf("empty inventory output = %q", buffer.String())
		}
	})

	t.Run("bear gets its own message", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.carry(ObjBear, game.Place[ObjBear])

		game.performAction(VerbInventory, 0)
		if !strings.Contains(buffer.String(), "FOLLOWED BY A VERY LARGE, TAME BEAR") {
			t.Errorf("bear inventory output = %q", buffer.String())
		}
	})

	t.Run("brief changes description policy", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbBrief, 0)
		if game.AbbNum != 10000 || game.Detail != 3 {
			t.Errorf("brief = AbbNum %d Detail %d, want 10000/3", game.AbbNum, game.Detail)
		}
		if !strings.Contains(buffer.String(), "ONLY DESCRIBE A PLACE IN FULL THE FIRST TIME") {
			t.Errorf("brief output = %q", buffer.String())
		}
	})
}

func TestReadBreakWake(t *testing.T) {
	t.Run("read readable objects", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		lightLamp(game)
		game.Loc = 106
		game.performAction(VerbRead, 0)
		if !strings.Contains(buffer.String(), "WRITTEN IN DWARVISH") {
			t.Errorf("magazine output = %q", buffer.String())
		}

		buffer.Reset()
		game.Loc = 101
		game.performAction(VerbRead, ObjTablet)
		if !strings.Contains(buffer.String(), "BRINGING LIGHT INTO THE DARK-ROOM") {
			t.Errorf("tablet output = %q", buffer.String())
		}

		buffer.Reset()
		game.Loc = 140
		game.performAction(VerbRead, ObjMessage)
		if !strings.Contains(buffer.String(), "NOT THE MAZE") {
			t.Errorf("message output = %q", buffer.String())
		}
	})

	t.Run("read oyster in the endgame", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = LocBuilding
		game.carry(ObjOyster, game.Place[ObjOyster])
		game.Closed = true
		game.In = strings.NewReader("Y\n")

		game.performAction(VerbRead, ObjOyster)
		if !game.HintUsed[2] {
			t.Error("reading the oyster did not record the hint penalty")
		}
		if !strings.Contains(buffer.String(), "LOOKS LIKE A CLUE") {
			t.Errorf("oyster output = %q", buffer.String())
		}
		if !strings.Contains(buffer.String(), "SOMETHING STRANGE ABOUT THIS PLACE") {
			t.Errorf("oyster clue missing in %q", buffer.String())
		}

		buffer.Reset()
		game.performAction(VerbRead, ObjOyster)
		if !strings.Contains(buffer.String(), "SAME THING IT DID BEFORE") {
			t.Errorf("re-read output = %q", buffer.String())
		}
	})

	t.Run("break the vase", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 97
		game.Prop[ObjVase] = 0

		game.performAction(VerbBreak, ObjVase)
		if game.Prop[ObjVase] != 2 || game.Fixed[ObjVase] != -1 {
			t.Errorf("vase = prop %d fixed %d, want shattered", game.Prop[ObjVase], game.Fixed[ObjVase])
		}
		if !strings.Contains(buffer.String(), "HURLED IT DELICATELY") {
			t.Errorf("vase break output = %q", buffer.String())
		}
	})

	t.Run("break the repository mirror", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 115
		game.Closed = true

		result := game.performAction(VerbBreak, ObjMirror)
		if !result.Ended {
			t.Errorf("mirror result = %+v, want Ended", result)
		}
		if !strings.Contains(buffer.String(), "SHATTERS INTO A") {
			t.Errorf("mirror output = %q", buffer.String())
		}
	})

	t.Run("break mirror before the endgame", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Loc = 115
		game.Closed = false

		game.performAction(VerbBreak, ObjMirror)
		if !strings.Contains(buffer.String(), "TOO FAR UP") {
			t.Errorf("early mirror output = %q", buffer.String())
		}
	})

	t.Run("wake a dwarf in the repository", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.Closed = true

		result := game.performAction(VerbWake, ObjDwarf)
		if !result.Ended {
			t.Errorf("wake result = %+v, want Ended", result)
		}
		if !strings.Contains(buffer.String(), "PROD THE NEAREST DWARF") {
			t.Errorf("wake output = %q", buffer.String())
		}
	})
}

func TestQuitScoreHours(t *testing.T) {
	t.Run("quit confirmed", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.In = strings.NewReader("Y\n")

		result := game.performAction(VerbQuit, 0)
		if !result.Ended || !game.GaveUp {
			t.Errorf("quit result = %+v GaveUp = %v, want Ended", result, game.GaveUp)
		}
		if !strings.Contains(buffer.String(), "REALLY WANT TO QUIT") {
			t.Errorf("quit output = %q", buffer.String())
		}
	})

	t.Run("quit declined", func(t *testing.T) {
		game, _ := newWorldVerbGame(t)
		game.In = strings.NewReader("N\n")

		result := game.performAction(VerbQuit, 0)
		if result.Ended || game.GaveUp {
			t.Errorf("declined quit result = %+v GaveUp = %v", result, game.GaveUp)
		}
	})

	t.Run("score requests the scoring section", func(t *testing.T) {
		game, _ := newWorldVerbGame(t)
		result := game.performAction(VerbScore, 0)
		if !result.Score || !game.Scoring {
			t.Errorf("score result = %+v Scoring = %v, want scoring request", result, game.Scoring)
		}
	})

	t.Run("hours prints the schedule notice", func(t *testing.T) {
		game, buffer := newWorldVerbGame(t)
		game.performAction(VerbHours, 0)
		if !strings.Contains(buffer.String(), "OPEN TO REGULAR ADVENTURERS") {
			t.Errorf("hours output = %q", buffer.String())
		}
	})
}
