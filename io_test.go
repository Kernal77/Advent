package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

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
