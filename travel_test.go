package main

import (
	"bytes"
	"strings"
	"testing"
)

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
