// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the room-to-room movement engine from advent.for labels
// 8 through 50. It resolves motion keywords against the travel table, handles
// conditional exits, the BACK/LOOK/CAVE pseudo-motions, the three special
// travel routines (Plover passage, Plover transport and the troll bridge), and
// the "I can't go that way" feedback.
//
// The original stores each exit as NEWLOC*1000+keyword, where NEWLOC itself is
// Condition*1000+Destination. This port keeps the decoded Condition and
// Destination fields and reconstructs the packed value when an alternative exit
// has to be examined, so the fallback chain behaves exactly like label 12.

// Motion keyword IDs from section 4 of advent.dat. These are the K values that
// reach label 8.
const (
	MotionEnter   = 3  // ENTER
	MotionForward = 7  // FORWARD / CONTINUE / ONWARD
	MotionBack    = 8  // BACK / RETURN / RETREAT
	MotionOut     = 11 // OUT / OUTSIDE / EXIT / LEAVE
	MotionIn      = 19 // INWARD / INSIDE / IN
	MotionNull    = 21 // NULL / NOWHERE
	MotionUp      = 29 // UPWARD / UP / U / ABOVE / ASCEND
	MotionDown    = 30 // D / DOWNWARD / DOWN / DESCEND
	MotionLeft    = 36 // LEFT
	MotionRight   = 37 // RIGHT
	MotionOver    = 41 // OVER
	MotionEast    = 43 // EAST / E
	MotionWest    = 44 // WEST / W
	MotionNorth   = 45 // NORTH / N
	MotionSouth   = 46 // SOUTH / S
	MotionNE      = 47 // NE
	MotionSE      = 48 // SE
	MotionSW      = 49 // SW
	MotionNW      = 50 // NW
	MotionLook    = 57 // LOOK / EXAMINE / TOUCH / DESCRIBE
	MotionCrawl   = 17 // CRAWL
	MotionXyzzy   = 62 // XYZZY
	MotionPlugh   = 65 // PLUGH
	MotionCave    = 67 // CAVE
	MotionPlover  = 71 // PLOVER
)

// MotionResult reports the result of label 8 through label 50.
type MotionResult struct {
	// NewLoc is the final NEWLOC value. The caller applies the room transition
	// (and the dwarf/darkness checks of label 2) in the main turn loop.
	NewLoc int

	// Moved reports whether the motion asks for an actual room change.
	Moved bool

	// Died reports that special travel 303 collapsed the bridge under the bear
	// and the caller must enter the death routine at label 99.
	Died bool
}

// motion resolves one motion keyword from the current room.
//
// Ref: advent.for labels 8-50.
func (g *Game) motion(k int) (result MotionResult) {
	newLoc := g.Loc
	g.NewLoc = newLoc

	if g.DB == nil || g.Loc < 1 || g.Loc > MaxRooms {
		return MotionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for labels 2 and 71-73 - after every motion a dwarf that has
	// seen the player may block the intended destination.
	defer func() {
		result = g.checkDwarfBlock(result)
	}()

	// Ref: advent.for label 2 - the closing check runs before the dwarf check.
	// Deferred functions run in reverse order, so this one executes first.
	defer func() {
		result = g.checkClosingExit(result)
	}()

	switch k {
	case MotionNull:
		// Ref: advent.for label 8 - K=NULL simply returns to label 2.
		return MotionResult{NewLoc: g.Loc}

	case MotionBack:
		return g.motionBack()

	case MotionLook:
		// LOOK cannot reveal more detail. Pretend the room was not dark so the
		// player cannot fall into a pit while staring into the gloom.
		//
		// Ref: advent.for label 30.
		if g.Detail < 3 {
			g.rspeak(15)
		}
		g.Detail++
		g.WZDark = false
		g.Abbrev[g.Loc] = 0
		return MotionResult{NewLoc: g.Loc}

	case MotionCave:
		// Ref: advent.for label 40.
		if g.Loc < 8 {
			g.rspeak(57)
		} else {
			g.rspeak(58)
		}
		return MotionResult{NewLoc: g.Loc}
	}

	if g.travelStart(g.Loc) == 0 {
		// The original calls BUG(26) for a room with no travel table, but a
		// graceful "not applicable" message keeps the engine usable with
		// partially populated databases.
		return g.inapplicableMotion(k)
	}

	// Save the current room for BACK, and the previous one for reincarnation.
	//
	// Ref: advent.for labels 1012-1013.
	g.OldLC2 = g.OldLoc
	g.OldLoc = g.Loc

	return g.travelFrom(k)
}

// travelFrom scans the current room's travel entries for a matching motion
// keyword and resolves the first applicable alternative.
//
// Ref: advent.for labels 9-16.
func (g *Game) travelFrom(k int) MotionResult {
	room := g.Loc
	index := g.travelStart(room)

	var entry TravelEntry
	found := false
	for {
		candidate, ok := g.travelEntry(room, index)
		if !ok {
			break
		}
		// Verb 1 is the internal forced-motion keyword and also acts as a
		// wildcard matching any requested direction.
		//
		// Ref: advent.for label 9 - MOD(LL,1000).EQ.1.OR.MOD(LL,1000).EQ.K.
		if candidate.Verb == 1 || candidate.Verb == k {
			entry = candidate
			found = true
			break
		}
		index++
	}
	if !found {
		return g.inapplicableMotion(k)
	}

	return g.evaluateTravel(room, index, entry.Condition*1000+entry.Destination, k)
}

// evaluateTravel tests an exit condition and either takes its destination or
// advances to the next alternative entry.
//
// Ref: advent.for labels 11-16.
func (g *Game) evaluateTravel(room, index, packed, k int) MotionResult {
	for {
		condition := packed / 1000
		if g.travelConditionMet(condition) {
			return g.travelDestination(room, index, packed, k)
		}

		next, nextPacked, ok := g.nextTravelAlternative(room, index, packed)
		if !ok {
			// The original calls BUG(25) when the fallback chain runs off the
			// end of a room's entries. Treat it as an ordinary failed motion so
			// malformed data cannot crash the game.
			return g.inapplicableMotion(k)
		}
		index, packed = next, nextPacked
	}
}

// travelConditionMet evaluates the M value of one travel entry.
//
// Ref: advent.for labels 11-14.
func (g *Game) travelConditionMet(condition int) bool {
	switch {
	case condition == 0:
		return true
	case condition < 100:
		return g.pct(condition)
	case condition == 100:
		// Unconditional for the player; the source uses this value to mark
		// exits that dwarves may not follow.
		return true
	case condition <= 200:
		object := condition - 100
		return g.objectInRange(object) && g.toting(object)
	case condition <= 300:
		// Ref: advent.for label 13 - TOTING(K).OR.(NEWLOC.GT.200.AND.AT(K)).
		object := condition - 200
		return g.objectInRange(object) && (g.toting(object) || g.at(object))
	default:
		object := condition % 100
		return g.objectInRange(object) && g.Prop[object] != condition/100-3
	}
}

// nextTravelAlternative implements label 12: move to the next exit in the
// current room, skipping entries that share the same packed condition and
// destination (the duplicates created for each motion keyword).
//
// Ref: advent.for label 12.
func (g *Game) nextTravelAlternative(room, index, packed int) (int, int, bool) {
	for index++; ; index++ {
		entry, ok := g.travelEntry(room, index)
		if !ok {
			return 0, 0, false
		}
		candidate := entry.Condition*1000 + entry.Destination
		if candidate != packed {
			return index, candidate, true
		}
	}
}

// travelDestination acts on an applicable destination.
//
// Ref: advent.for label 16 and special motions at label 30000.
func (g *Game) travelDestination(room, index, packed, k int) MotionResult {
	destination := packed % 1000

	switch {
	case destination <= 300:
		g.NewLoc = destination
		return MotionResult{NewLoc: destination, Moved: destination != g.Loc}

	case destination <= 500:
		switch destination {
		case 301:
			return g.travelPloverPassage()
		case 302:
			return g.travelPloverTransport(room, index, packed, k)
		case 303:
			return g.travelTrollBridge()
		}
		// Unknown special travel routines are a BUG(20) in the original.
		// Falling through to the ordinary message path is safer.

	default:
		// Destinations above 500 are canned messages: print message N-500 and
		// remain where the player is.
		g.rspeak(destination - 500)
		g.NewLoc = g.Loc
		return MotionResult{NewLoc: g.Loc}
	}

	g.NewLoc = g.Loc
	return MotionResult{NewLoc: g.Loc}
}

// travelPloverPassage implements special travel 301, the narrow Alcove/Plover
// passage. The player may enter only with empty hands or with the emerald
// alone.
//
// Ref: advent.for label 30100.
func (g *Game) travelPloverPassage() MotionResult {
	destination := 99 + 100 - g.Loc
	if g.Holding == 0 || (g.Holding == 1 && g.toting(ObjEmerald)) {
		g.NewLoc = destination
		return MotionResult{NewLoc: destination, Moved: destination != g.Loc}
	}

	g.rspeak(117)
	g.NewLoc = g.Loc
	return MotionResult{NewLoc: g.Loc}
}

// travelPloverTransport implements special travel 302, the PLOVER transport
// between Y2 and the Plover room. The emerald is dropped before the alternative
// exit is retried, forcing the player to use the narrow passage to retrieve it.
//
// Ref: advent.for label 30200.
func (g *Game) travelPloverTransport(room, index, packed, k int) MotionResult {
	g.drop(ObjEmerald, g.Loc)

	next, nextPacked, ok := g.nextTravelAlternative(room, index, packed)
	if !ok {
		return g.inapplicableMotion(k)
	}
	return g.evaluateTravel(room, next, nextPacked, k)
}

// travelTrollBridge implements special travel 303. It keeps the troll's two
// sides together, blocks a second crossing without payment, and collapses the
// bridge if the player is leading the bear.
//
// Ref: advent.for labels 30300-30310.
func (g *Game) travelTrollBridge() MotionResult {
	if g.Prop[ObjTroll] == 1 {
		// The player has crossed since paying the toll. Step back out and
		// restore the troll to its place on the bridge.
		g.pspeak(ObjTroll, 1)
		g.Prop[ObjTroll] = 0

		initialPlace := g.DB.Objects[ObjTroll].InitialPlace
		initialFixed := g.DB.Objects[ObjTroll].InitialFixed
		g.move(ObjTroll2, 0)
		g.move(ObjTroll2+MaxObjects, 0)
		g.move(ObjTroll, initialPlace)
		g.move(ObjTroll+MaxObjects, initialFixed)
		g.juggle(ObjChasm)

		g.NewLoc = g.Loc
		return MotionResult{NewLoc: g.Loc}
	}

	destination := g.DB.Objects[ObjTroll].InitialPlace +
		g.DB.Objects[ObjTroll].InitialFixed - g.Loc
	if g.Prop[ObjTroll] == 0 {
		g.Prop[ObjTroll] = 1
	}
	if !g.toting(ObjBear) {
		g.NewLoc = destination
		return MotionResult{NewLoc: destination, Moved: destination != g.Loc}
	}

	// The bear's weight breaks the bridge.
	g.rspeak(162)
	g.Prop[ObjChasm] = 1
	g.Prop[ObjTroll] = 2
	g.drop(ObjBear, destination)
	g.Fixed[ObjBear] = -1
	g.Prop[ObjBear] = 3
	if g.Prop[ObjSpices] < 0 {
		g.Tally2++
	}
	g.OldLC2 = destination
	g.NewLoc = destination

	// Ref: advent.for label 30310 - GOTO 99, the death routine.
	return MotionResult{NewLoc: destination, Moved: true, Died: true}
}

// motionBack implements BACK, which looks for an exit from the current room to
// the remembered previous room. If that room was a forced-motion room, the room
// before it is used instead. K2 remembers a path through a forced room.
//
// Ref: advent.for labels 20-25.
func (g *Game) motionBack() MotionResult {
	target := g.OldLoc
	if g.forced(target) {
		target = g.OldLC2
	}
	g.OldLC2 = g.OldLoc
	g.OldLoc = g.Loc

	if target == g.Loc {
		g.rspeak(91)
		g.NewLoc = g.Loc
		return MotionResult{NewLoc: g.Loc}
	}

	room := g.Loc
	found := 0
	forcedPath := 0
	for index := g.travelStart(room); ; index++ {
		entry, ok := g.travelEntry(room, index)
		if !ok {
			break
		}
		if entry.Destination == target {
			found = index
			break
		}
		if entry.Destination > 300 {
			continue
		}

		first, ok := g.travelEntry(entry.Destination, g.travelStart(entry.Destination))
		if ok && g.forced(entry.Destination) && first.Destination == target {
			forcedPath = index
		}
	}
	if found == 0 {
		found = forcedPath
	}
	if found == 0 {
		g.rspeak(140)
		g.NewLoc = g.Loc
		return MotionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 25 - synthesise the direction that leads back and
	// re-enter the normal motion search.
	k := g.DB.Travel[found].Verb
	return g.travelFrom(k)
}

// inapplicableMotion prints the label 50 message for a direction that does not
// lead anywhere from the current room.
//
// Ref: advent.for label 50.
func (g *Game) inapplicableMotion(k int) MotionResult {
	message := 12
	if (k >= MotionEast && k <= MotionNW) || k == MotionUp || k == MotionDown {
		message = 9
	}
	if k == MotionForward || k == MotionLeft || k == MotionRight {
		message = 10
	}
	if k == MotionOut || k == MotionIn {
		message = 11
	}
	if g.Verb == VerbFind || g.Verb == VerbInventory {
		message = 59
	}
	if k == MotionXyzzy || k == MotionPlugh {
		message = 42
	}
	if k == MotionCrawl {
		message = 80
	}

	g.rspeak(message)
	g.NewLoc = g.Loc
	return MotionResult{NewLoc: g.Loc}
}

// travelStart returns the first travel-table index for a room, or zero when the
// room has no exits.
func (g *Game) travelStart(room int) int {
	if g.DB == nil || room < 1 || room > MaxRooms {
		return 0
	}
	return g.DB.Locations[room].TravelStart
}

// travelEntry returns the travel entry at index when it belongs to room.
func (g *Game) travelEntry(room, index int) (TravelEntry, bool) {
	if g.DB == nil || index < 1 || index >= len(g.DB.Travel) {
		return TravelEntry{}, false
	}
	entry := g.DB.Travel[index]
	if entry.From != room {
		return TravelEntry{}, false
	}
	return entry, true
}

// objectInRange reports whether object is a valid index into the object arrays.
func (g *Game) objectInRange(object int) bool {
	return object >= 1 && object <= MaxObjects
}
