package main

import (
	"slices"
	"testing"
)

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
