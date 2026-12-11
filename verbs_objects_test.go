package main

import (
	"bytes"
	"strings"
	"testing"
)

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
