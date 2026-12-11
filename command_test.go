package main

import (
	"bytes"
	"strings"
	"testing"
)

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
