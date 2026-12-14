// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the dwarf and pirate AI from advent.for labels 71-77
// and 6000-6030. The original keeps five ordinary dwarves plus the pirate in
// the DLOC/ODLOC/DSEEN arrays and runs the whole subsystem after every motion.
// This port keeps the same state on Game so that the turn loop added by a later
// layer can drive it one command at a time.
//
// The AI deliberately follows the original control flow rather than using a
// generic pathfinding abstraction: dwarves wander across valid travel-table
// destinations, remember their previous room, chase the player once they have
// seen him, and throw knives when they are already in the same room. The pirate
// is the sixth "dwarf" and follows the same movement rules but steals treasure
// instead of attacking.

import "fmt"

const (
	// dwarfAlternateLoc is DALTLC: the room used when a dwarf would otherwise
	// start on top of the player during first activation.
	//
	// Ref: advent.for label 1700.
	dwarfAlternateLoc = 18

	// dwarfMaxChoices mirrors the TK(20) bound at label 6012. The original
	// skips a destination once the next free slot would be 20 or higher.
	dwarfMaxChoices = 19
)

// InitDwarves restores the hard-wired initial dwarf state. It is called by
// NewGame so that a fresh game starts exactly like the setup code in the
// original, and tests may call it again to reset the AI.
//
// Ref: advent.for labels 1700-1702.
func (g *Game) InitDwarves() {
	g.CHLoc = LocPirateLair
	g.CHLoc2 = LocMazeDeadEnd

	initial := [MaxDwarves + 1]int{
		0,
		19, // DLOC(1)
		27, // DLOC(2)
		33, // DLOC(3)
		44, // DLOC(4)
		64, // DLOC(5)
		LocPirateLair,
	}

	for i := 1; i <= MaxDwarves; i++ {
		g.DSeen[i] = false
		g.DLoc[i] = initial[i]
		g.ODLoc[i] = initial[i]
	}
	g.DFlag = 0
	g.DKill = 0
}

// ran implements the RAN statement function using the injected random source.
// It returns a value in [0, n), matching RAN(RANGE).
//
// Ref: advent.for function RAN.
func (g *Game) ran(n int) int {
	if n <= 0 || g.Rand == nil {
		return 0
	}
	return g.Rand.IntN(n)
}

// checkDwarfBlock implements labels 71-73: if a dwarf that has seen the player
// came from the intended destination, it bars the way and the move is cancelled.
// Forced-motion rooms and rooms beyond the pirate bridge are exempt.
//
// Ref: advent.for labels 71-73.
func (g *Game) checkDwarfBlock(result MotionResult) MotionResult {
	if result.Died || result.NewLoc == g.Loc {
		return result
	}
	if g.forced(g.Loc) || g.bitset(g.Loc, 3) {
		return result
	}

	for i := 1; i <= DwarfCount; i++ {
		if g.ODLoc[i] != result.NewLoc || !g.DSeen[i] {
			continue
		}
		g.rspeak(2)
		result.NewLoc = g.Loc
		result.Moved = false
		g.NewLoc = g.Loc
		break
	}
	return result
}

// runDwarfTurn advances the dwarf system after the player's location has been
// set to newLoc. It returns true when the knife attack kills the player; the
// caller must then enter the death routine at label 99, which is implemented by
// a later layer.
//
// Ref: advent.for labels 2, 71-77, and 6000-6030.
func (g *Game) runDwarfTurn(newLoc int) bool {
	// Ref: advent.for label 6000 - no dwarves in forced rooms or in areas
	// forbidden to the pirate.
	if g.Loc == 0 || g.forced(g.Loc) || g.bitset(newLoc, 3) {
		return false
	}

	switch {
	case g.DFlag == 0:
		// Ref: advent.for label 6000 - the first visit to the Hall of Mists
		// merely arms the subsystem.
		if g.Loc >= LocHallOfMists {
			g.DFlag = 1
		}
		return false

	case g.DFlag == 1:
		// Ref: advent.for labels 6000-6002 - the first dwarf encounter kills
		// zero, one, or two of the five ordinary dwarves. A saved game skips
		// the random deaths because START was bypassed.
		if g.Loc < LocHallOfMists || !g.pct(95) {
			return false
		}
		g.DFlag = 2
		for i := 0; i < 2; i++ {
			j := 1 + g.ran(DwarfCount)
			if g.pct(50) && g.SavedDay == -1 {
				g.DLoc[j] = 0
			}
		}
		for i := 1; i <= DwarfCount; i++ {
			if g.DLoc[i] == g.Loc {
				g.DLoc[i] = dwarfAlternateLoc
			}
			g.ODLoc[i] = g.DLoc[i]
		}
		g.rspeak(3)
		g.drop(ObjAxe, g.Loc)
		return false
	}

	dtotal := 0
	attack := 0
	stick := 0

	for i := 1; i <= MaxDwarves; i++ {
		if g.DLoc[i] == 0 {
			continue
		}

		// Ref: advent.for labels 6012-6016 - collect valid destinations and
		// fall back to the previous room only when there is no alternative.
		// RAN is still called when the fallback is the only choice, so the
		// random stream stays identical to the original.
		choices := g.dwarfChoices(i, g.DLoc[i])
		next := g.ODLoc[i]
		choiceCount := len(choices)
		if choiceCount == 0 {
			choiceCount = 1
		}
		pick := g.ran(choiceCount)
		if len(choices) > 0 {
			next = choices[pick]
		}

		g.ODLoc[i] = g.DLoc[i]
		g.DLoc[i] = next
		g.DSeen[i] = (g.DSeen[i] && g.Loc >= LocHallOfMists) ||
			g.DLoc[i] == g.Loc || g.ODLoc[i] == g.Loc

		if !g.DSeen[i] {
			continue
		}

		// Ref: advent.for label 6027 - a dwarf that has seen the player moves
		// into the player's room. The pirate has its own branch at label 6020.
		g.DLoc[i] = g.Loc
		if i == 6 {
			g.pirateTurn()
			continue
		}

		dtotal++
		if g.ODLoc[i] != g.DLoc[i] {
			continue
		}
		attack++
		if g.KnfLoc >= 0 {
			g.KnfLoc = g.Loc
		}
		if g.ran(1000) < 95*(g.DFlag-2) {
			stick++
		}
	}

	return g.reportDwarfAttack(dtotal, attack, stick)
}

// dwarfChoices returns the valid destinations for dwarf i standing in room.
// It mirrors the filters at label 6012, including the pirate's exclusion from
// rooms with condition bit 3 and the special M == 100 "no dwarves" marker.
//
// Ref: advent.for label 6012.
func (g *Game) dwarfChoices(i, room int) []int {
	var choices []int
	for index := g.travelStart(room); ; index++ {
		entry, ok := g.travelEntry(room, index)
		if !ok {
			break
		}

		next := entry.Destination
		switch {
		case next > 300 || next < LocHallOfMists:
		case next == g.ODLoc[i]:
		case next == g.DLoc[i]:
		case g.forced(next):
		case i == 6 && g.bitset(next, 3):
		case entry.Condition == 100:
		case len(choices) >= dwarfMaxChoices:
		case len(choices) > 0 && next == choices[len(choices)-1]:
		default:
			choices = append(choices, next)
		}
	}
	return choices
}

// reportDwarfAttack prints the end-of-turn dwarf report and returns true when a
// knife kills the player. The original uses TYPE statements for the plural
// cases and RSPEAK for the singular cases.
//
// Ref: advent.for labels 67-84 and 6027-6030.
func (g *Game) reportDwarfAttack(dtotal, attack, stick int) bool {
	if dtotal == 0 {
		return false
	}

	if dtotal == 1 {
		g.rspeak(4)
	} else {
		g.printDwarfLine("There are %d threatening little dwarves in the room with you.", dtotal)
	}
	if attack == 0 {
		return false
	}

	// Ref: advent.for labels 77-79 - a knife has now been thrown, so later
	// attacks are more accurate. A restored game makes the dwarves furious.
	if g.DFlag == 2 {
		g.DFlag = 3
	}
	if g.SavedDay != -1 {
		g.DFlag = 20
	}

	k := 6
	if attack == 1 {
		g.rspeak(5)
		k = 52
	} else {
		g.printDwarfLine("%d of them throw knives at you!", attack)
	}

	if stick > 1 {
		g.printDwarfLine("%d of them get you!", stick)
	} else {
		g.rspeak(k + stick)
		if stick == 0 {
			return false
		}
	}

	// Ref: advent.for label 84 - remember the last safe room for the death
	// and reincarnation routine at label 99.
	g.OldLC2 = g.Loc
	return true
}

// printDwarfLine writes a TYPE-style line that always starts with a blank line,
// matching the leading slash in FORMAT 67, 68, and 78.
func (g *Game) printDwarfLine(format string, args ...any) {
	out := g.outputWriter()
	fmt.Fprintln(out)
	fmt.Fprintf(out, " "+format+"\n", args...)
}

// pirateTurn implements the sixth dwarf's special behaviour. It steals every
// treasure in the room or inventory, hides it in the maze, and gives up on the
// chest while the player is carrying the lamp because the pirate can be spotted.
//
// Ref: advent.for labels 6020-6025.
func (g *Game) pirateTurn() {
	if g.Loc == g.CHLoc || g.Prop[ObjChest] >= 0 {
		return
	}

	treasureHere := false
	for object := FirstTreasure; object <= MaxTreasures; object++ {
		if g.pirateSkipsPyramid(object) {
			continue
		}
		if g.toting(object) {
			g.pirateStealsTreasure()
			return
		}
		if g.here(object) {
			treasureHere = true
		}
	}

	// Ref: advent.for label 6025 - when the unseen chest is the only treasure
	// left, the pirate makes a dramatic appearance carrying it.
	if g.Tally == g.Tally2+1 && !treasureHere && g.Place[ObjChest] == 0 &&
		g.here(ObjLamp) && g.Prop[ObjLamp] == 1 {
		g.rspeak(186)
		g.move(ObjChest, g.CHLoc)
		g.move(ObjMessage, g.CHLoc2)
		g.pirateVanishes()
		return
	}

	// Ref: advent.for label 6020 - a rustling noise warns that the pirate has
	// just moved, but only when the player did not see him directly.
	if g.ODLoc[6] != g.DLoc[6] && g.pct(20) {
		g.rspeak(127)
	}
}

// pirateSkipsPyramid reports whether the pirate must leave the platinum pyramid
// alone because the player is in the Plover room or the dark room.
//
// Ref: advent.for labels 6020 and 6023.
func (g *Game) pirateSkipsPyramid(object int) bool {
	if object != ObjPyramid || g.DB == nil {
		return false
	}
	return g.Loc == g.DB.Objects[ObjPyramid].InitialPlace ||
		g.Loc == g.DB.Objects[ObjEmerald].InitialPlace
}

// pirateStealsTreasure implements the theft path at labels 6022-6024. The
// message in the second maze moves with the loot so the player can still find
// the pirate's lair.
//
// Ref: advent.for labels 6022-6024.
func (g *Game) pirateStealsTreasure() {
	g.rspeak(128)

	// Ref: advent.for label 6022 - do not steal the chest back from the troll.
	if g.Place[ObjMessage] == 0 {
		g.move(ObjChest, g.CHLoc)
	}
	g.move(ObjMessage, g.CHLoc2)

	for object := FirstTreasure; object <= MaxTreasures; object++ {
		if g.pirateSkipsPyramid(object) {
			continue
		}
		if g.at(object) && g.Fixed[object] == 0 {
			g.carry(object, g.Loc)
		}
		if g.toting(object) {
			g.drop(object, g.CHLoc)
		}
	}

	g.pirateVanishes()
}

// pirateVanishes sends the pirate back to the maze chest and clears the
// "has seen the player" flag.
//
// Ref: advent.for label 6024.
func (g *Game) pirateVanishes() {
	g.DLoc[6] = g.CHLoc
	g.ODLoc[6] = g.CHLoc
	g.DSeen[6] = false
}
