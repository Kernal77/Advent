package main

import "testing"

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
