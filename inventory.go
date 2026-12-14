// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the object-location layer: the TOTING, HERE, AT, LIQ,
// LIQLOC, BITSET, FORCED and DARK statement functions, and the DSTROY, JUGGLE,
// MOVE, PUT, CARRY and DROP subroutines. The original keeps a linked list of
// objects for each room (ATLOC / LINK); this port uses RoomObjects, an ordered
// slice per room. A token greater than MaxObjects denotes the fixed side of a
// two-sided object, mirroring the original's OBJECT+100 convention.

// toting reports whether obj is being carried.
//
// Ref: advent.for statement function TOTING.
func (g *Game) toting(obj int) bool {
	return g.Place[obj] == -1
}

// here reports whether obj is in the current room or being carried.
//
// Ref: advent.for statement function HERE.
func (g *Game) here(obj int) bool {
	return g.Place[obj] == g.Loc || g.toting(obj)
}

// at reports whether obj is on either side of a two-sided object in the current
// room.
//
// Ref: advent.for statement function AT.
func (g *Game) at(obj int) bool {
	return g.Place[obj] == g.Loc || g.Fixed[obj] == g.Loc
}

// liq returns the object number of the liquid in the bottle, or zero when the
// bottle is empty.
//
// Ref: advent.for statement function LIQ.
func (g *Game) liq() int {
	pbotl := g.Prop[ObjBottle]
	if alternate := -1 - pbotl; alternate > pbotl {
		pbotl = alternate
	}
	return liq2(pbotl)
}

// liqLoc returns the object number of the liquid naturally present in a
// location, or zero when there is none.
//
// Ref: advent.for statement functions LIQLOC and LIQ2.
func (g *Game) liqLoc(loc int) int {
	if g.DB == nil || loc < 1 || loc > MaxRooms {
		return 0
	}
	condition := g.DB.Locations[loc].Conditions
	pbotl := (condition/2*2)%8 - 5
	pbotl *= (condition / 4) % 2
	return liq2(pbotl + 1)
}

// liq2 maps a bottle index to the liquid object: <= 0 is water, 1 is empty,
// and 2 or more is oil.
//
// Ref: advent.for statement function LIQ2.
func liq2(pbotl int) int {
	return (1-pbotl)*ObjWater + (pbotl/2)*(ObjWater+ObjOil)
}

// bitset reports whether COND[loc] has bit n set. Bit 0 is the light bit.
//
// Ref: advent.for statement function BITSET.
func (g *Game) bitset(loc, bit int) bool {
	if g.DB == nil || loc < 1 || loc > MaxRooms || bit < 0 {
		return false
	}
	return g.DB.Locations[loc].Conditions&(1<<uint(bit)) != 0
}

// forced reports whether a location moves the player without asking for a
// command. Such rooms have COND == 2.
//
// Ref: advent.for statement function FORCED.
func (g *Game) forced(loc int) bool {
	if g.DB == nil || loc < 1 || loc > MaxRooms {
		return false
	}
	return g.DB.Locations[loc].Conditions == 2
}

// dark reports whether the current room is unlit and the player has no working
// light. A lantern is only effective when carried and its PROP is non-zero.
//
// Ref: advent.for statement function DARK.
func (g *Game) dark() bool {
	if g.DB == nil || g.Loc < 1 || g.Loc > MaxRooms {
		return true
	}
	return g.DB.Locations[g.Loc].Conditions%2 == 0 &&
		(g.Prop[ObjLamp] == 0 || !g.here(ObjLamp))
}

// roomTokenIndex returns the position of token in a room's object list, or -1
// when it is absent.
func (g *Game) roomTokenIndex(room, token int) int {
	if room < 1 || room > MaxRooms {
		return -1
	}
	for index, candidate := range g.RoomObjects[room] {
		if candidate == token {
			return index
		}
	}
	return -1
}

// removeRoomToken removes token from a room's object list while preserving the
// order of the remaining objects.
func (g *Game) removeRoomToken(room, token int) {
	index := g.roomTokenIndex(room, token)
	if index < 0 {
		return
	}
	list := g.RoomObjects[room]
	g.RoomObjects[room] = append(list[:index], list[index+1:]...)
}

// addRoomToken prefixes token onto a room's object list. DROP uses the same
// ordering rule as the original ATLOC chain.
func (g *Game) addRoomToken(room, token int) {
	if room < 1 || room > MaxRooms {
		return
	}
	list := make([]int, 0, len(g.RoomObjects[room])+1)
	list = append(list, token)
	g.RoomObjects[room] = append(list, g.RoomObjects[room]...)
}

// carry starts carrying an object, removing it from the list of things at its
// former location. For tokens greater than MaxObjects (the fixed side of a
// two-sided object), PLACE and HOLDNG are untouched.
//
// Ref: advent.for subroutine CARRY.
func (g *Game) carry(object, where int) {
	if object <= MaxObjects {
		if g.Place[object] == -1 {
			return
		}
		g.Place[object] = -1
		g.Holding++
	}
	g.removeRoomToken(where, object)
}

// drop places an object at a location, prefixing it onto that room's object
// list. HOLDNG is decremented when the object was being carried. For tokens
// greater than MaxObjects, FIXED is updated instead of PLACE.
//
// Ref: advent.for subroutine DROP.
func (g *Game) drop(object, where int) {
	if object <= MaxObjects {
		if g.Place[object] == -1 {
			g.Holding--
		}
		g.Place[object] = where
	} else {
		g.Fixed[object-MaxObjects] = where
	}
	if where <= 0 {
		return
	}
	g.addRoomToken(where, object)
}

// move places an object anywhere by picking it up from its former location and
// dropping it at where. It is safe to move an object the player is already
// carrying.
//
// Ref: advent.for subroutine MOVE.
func (g *Game) move(object, where int) {
	from := 0
	if object > MaxObjects {
		from = g.Fixed[object-MaxObjects]
	} else {
		from = g.Place[object]
	}
	if from > 0 && from <= 300 {
		g.carry(object, from)
	}
	g.drop(object, where)
}

// juggle moves an object to the front of the object list at its current
// location, keeping both sides of a two-sided object together.
//
// Ref: advent.for subroutine JUGGLE.
func (g *Game) juggle(object int) {
	place := g.Place[object]
	fixed := g.Fixed[object]
	g.move(object, place)
	g.move(object+MaxObjects, fixed)
}

// put is MOVE plus the negated property value used when setting up repository
// objects.
//
// Ref: advent.for function PUT.
func (g *Game) put(object, where, pval int) int {
	g.move(object, where)
	return -1 - pval
}

// dstroy permanently eliminates an object by moving it to location zero.
//
// Ref: advent.for subroutine DSTROY.
func (g *Game) dstroy(object int) {
	g.move(object, 0)
}

// carryingFull reports whether the player has reached the seven-item carrying
// limit. The original enforces this in the TAKE verb rather than in CARRY.
//
// Ref: advent.for label 9017 - IF(HOLDNG.LT.7)GOTO 9016.
func (g *Game) carryingFull() bool {
	return g.Holding >= CarryLimit
}
