// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the brass lantern lifecycle, the darkness hazards that
// can end a turn, and the progressive hint system from advent.for. The original
// runs all three from the main turn loop: label 2600 advances the hint counters,
// label 2605 records whether the room was dark, and the block after label 2608
// ages the lamp. This port keeps those steps as separate methods so the turn
// loop added by a later layer can call them in the same order as the Fortran
// program.

import "fmt"

// Lantern and hint constants from advent.for.
const (
	// initialLampLimit is the LIMIT value set at label 1 for a normal game.
	initialLampLimit = 330

	// hintLampLimit is the LIMIT value used when the player accepted the
	// instructions hint (HINTED(3)) at startup.
	hintLampLimit = 1000

	// lampWarningLimit is the LIMIT threshold at which the lamp starts warning
	// the player and can be refreshed from spare batteries.
	lampWarningLimit = 30

	// lampBatteryLife is the number of turns added when fresh batteries are
	// installed at label 12000.
	lampBatteryLife = 2500

	// hintLampBonus is the extra lamp lifetime granted per hint point when a
	// hint is accepted while LIMIT is above lampWarningLimit.
	hintLampBonus = 30

	// hintQuestionMessage is message 175, "DO YOU WANT THE HINT?".
	hintQuestionMessage = 175

	// hintDeclineMessage is message 54, the "OK" printed after a NO answer.
	hintDeclineMessage = 54

	// pitchDarkMessage is RTEXT(16), printed when a dark room is entered.
	pitchDarkMessage = 16

	// pitFallMessage is RTEXT(23), printed when the player falls into a pit.
	pitFallMessage = 23
)

// LampResult reports what the per-turn lantern check did. The caller uses the
// flags to decide whether the command should be aborted (GaveUp) or whether the
// lamp state changed visibly.
type LampResult struct {
	// Replaced reports that fresh batteries were installed at label 12000.
	Replaced bool

	// Warning reports that the dim-lamp warning was printed at label 12200.
	Warning bool

	// Extinguished reports that the lamp ran out at label 12400.
	Extinguished bool

	// GaveUp reports that the player exhausted the lamp above ground and the
	// game must end at label 12600.
	GaveUp bool
}

// InitLamp restores the lamp lifetime that label 1 assigns at the start of a
// game. It is called by NewGame; callers that replay the startup hint question
// may call it again after setting HintUsed[3].
//
// Ref: advent.for label 1 - LIMIT=330; IF(HINTED(3))LIMIT=1000.
func (g *Game) InitLamp() {
	g.Limit = initialLampLimit
	if g.HintUsed[3] {
		g.Limit = hintLampLimit
	}
	g.LMWarn = false
}

// processLampTurn ages the lamp and applies the checks at labels 12000-12600.
// The original executes this block once per command after the cave-closing
// clocks and before parsing the command's action.
//
// Ref: advent.for labels 12000-12600 and the lamp block after label 2608.
func (g *Game) processLampTurn() LampResult {
	var result LampResult

	// Ref: advent.for label 2608 - IF(PROP(LAMP).EQ.1)LIMIT=LIMIT-1.
	if g.Prop[ObjLamp] == 1 {
		g.Limit--
	}

	// Ref: advent.for label 12000 - fresh batteries are installed even when the
	// lamp has just reached zero, because this test comes first.
	if g.Limit <= lampWarningLimit && g.here(ObjBatteries) &&
		g.Prop[ObjBatteries] == 0 && g.here(ObjLamp) {
		g.rspeak(188)
		g.Prop[ObjBatteries] = 1
		if g.toting(ObjBatteries) {
			g.drop(ObjBatteries, g.Loc)
		}
		g.Limit += lampBatteryLife
		g.LMWarn = false
		result.Replaced = true
		return result
	}

	// Ref: advent.for label 12400 - the lamp has run out of power.
	if g.Limit == 0 {
		g.Limit = -1
		g.Prop[ObjLamp] = 0
		if g.here(ObjLamp) {
			g.rspeak(184)
		}
		result.Extinguished = true
		return result
	}

	// Ref: advent.for label 12600 - a dead lamp above ground ends the game.
	if g.Limit < 0 && g.Loc <= 8 {
		g.rspeak(185)
		g.GaveUp = true
		result.GaveUp = true
		return result
	}

	// Ref: advent.for label 12200 - warn once while the lamp is getting dim.
	if g.Limit <= lampWarningLimit {
		if g.LMWarn || !g.here(ObjLamp) {
			return result
		}
		g.LMWarn = true
		spk := 187
		if g.Place[ObjBatteries] == 0 {
			spk = 183
		}
		if g.Prop[ObjBatteries] == 1 {
			spk = 189
		}
		g.rspeak(spk)
		result.Warning = true
	}

	return result
}

// recordDarkness copies DARK(0) into WZDARK before the command is read. The
// original does this at label 2605 so that the next room description can decide
// whether the player was moving in darkness.
//
// Ref: advent.for label 2605.
func (g *Game) recordDarkness() {
	g.WZDark = g.dark()
}

// DarknessResult reports whether the current room must be described as dark and
// whether the player fell into a pit instead of seeing the description.
type DarknessResult struct {
	// Dark reports that the room is unlit and RTEXT(16) replaced the normal
	// room description.
	Dark bool

	// Died reports that the player fell into a pit at label 90.
	Died bool
}

// checkDarkness implements the darkness test at the start of label 2000. It must
// be called before describeLocation: when the room is dark, the normal
// description is replaced by the pitch-dark warning or by a fatal pit fall.
//
// Ref: advent.for label 2000 - FORCED/DARK test, WZDARK.AND.PCT(35), label 90.
func (g *Game) checkDarkness() DarknessResult {
	if g.Loc < 1 || g.Loc > MaxRooms {
		return DarknessResult{}
	}
	if g.forced(g.Loc) || !g.dark() {
		return DarknessResult{}
	}

	// Ref: advent.for label 2000 - if the room was already dark when the turn
	// began, there is a 35% chance of falling into a pit.
	if g.WZDark && g.pct(35) {
		g.rspeak(pitFallMessage)
		g.OldLC2 = g.Loc
		return DarknessResult{Died: true}
	}

	g.rspeak(pitchDarkMessage)
	return DarknessResult{Dark: true}
}

// HintResult reports the hints processed during one turn. A turn may cross more
// than one hint threshold, so the flags are cumulative.
type HintResult struct {
	// Offered reports that at least one hint question reached the player.
	Offered bool

	// Accepted reports that the player accepted at least one hint.
	Accepted bool
}

// hintCondition is the outcome of a hint's quick test at labels 40400-40900.
type hintCondition int

const (
	// hintWait leaves HINTLC above the threshold and tries again next turn.
	hintWait hintCondition = iota

	// hintOffer asks the player whether to reveal the hint.
	hintOffer

	// hintClear resets HINTLC because the hint's preconditions are not met.
	hintClear
)

// checkHints advances the HINTLC counters and offers any hint whose threshold
// has been reached. object is the OBJ value of the command just processed; it is
// needed by the bird hint's quick test at label 40500. The function may read
// input through yes(), so it returns the usual input error unchanged.
//
// Ref: advent.for labels 2600-2602 and 40000-40900.
func (g *Game) checkHints(object int) (HintResult, error) {
	var result HintResult
	if g.DB == nil {
		return result, nil
	}

	maxHint := g.DB.HintMax
	if maxHint > MaxHints {
		maxHint = MaxHints
	}

	// Ref: advent.for label 2600 - hints below 4 are special cases handled by
	// other commands and are never advanced here.
	for hint := 4; hint <= maxHint; hint++ {
		if g.HintUsed[hint] {
			continue
		}

		// Ref: advent.for label 2600 - leaving a hint area stores -1, then the
		// increment below turns it into zero so the count starts over.
		if !g.bitset(g.Loc, hint) {
			g.HintCount[hint] = -1
		}
		g.HintCount[hint]++
		if g.HintCount[hint] < g.DB.Hints[hint].TurnThreshold {
			continue
		}

		switch g.hintCondition(hint, object) {
		case hintWait:
			continue
		case hintClear:
			g.HintCount[hint] = 0
			continue
		}

		accepted, err := g.offerHint(hint)
		if err != nil {
			return result, err
		}
		result.Offered = true
		if accepted {
			result.Accepted = true
		}
	}

	return result, nil
}

// hintCondition applies the short precondition test for one hint. The order and
// labels match the jump table at label 40000.
//
// Ref: advent.for labels 40400-40900.
func (g *Game) hintCondition(hint, object int) hintCondition {
	switch hint {
	case 4:
		// CAVE - the grate must still be closed and the keys out of reach.
		// Ref: advent.for label 40400.
		if g.Prop[ObjGrate] == 0 && !g.here(ObjKeys) {
			return hintOffer
		}
		return hintClear

	case 5:
		// BIRD - only offered while the player is trying to catch the bird
		// with the rod.
		// Ref: advent.for label 40500.
		if g.here(ObjBird) && g.toting(ObjRod) && object == ObjBird {
			return hintOffer
		}
		return hintWait

	case 6:
		// SNAKE - the hint is irrelevant once the bird is available.
		// Ref: advent.for label 40600.
		if g.here(ObjSnake) && !g.here(ObjBird) {
			return hintOffer
		}
		return hintClear

	case 7:
		// MAZE - no objects in the current, previous, or last-safe room, and
		// the player is carrying more than one item.
		// Ref: advent.for label 40700.
		if g.atlocEmpty(g.Loc) && g.atlocEmpty(g.OldLoc) &&
			g.atlocEmpty(g.OldLC2) && g.Holding > 1 {
			return hintOffer
		}
		return hintClear

	case 8:
		// DARK - the emerald has been found but the pyramid has not.
		// Ref: advent.for label 40800.
		if g.Prop[ObjEmerald] != -1 && g.Prop[ObjPyramid] == -1 {
			return hintOffer
		}
		return hintClear

	case 9:
		// WITT - always offered once the player has lingered at Witt's End.
		// Ref: advent.for label 40900.
		return hintOffer
	}

	return hintClear
}

// atlocEmpty reports whether a room's ATLOC list is empty. Locations outside the
// map are treated as empty, which matches the useful cases at label 40700.
func (g *Game) atlocEmpty(loc int) bool {
	if loc < 1 || loc > MaxRooms {
		return true
	}
	return len(g.RoomObjects[loc]) == 0
}

// offerHint asks the two YES questions and records an accepted hint. It resets
// HINTLC before asking, exactly like label 40010, and extends the lamp only when
// the player still has more than lampWarningLimit turns left.
//
// Ref: advent.for labels 40010-40020.
func (g *Game) offerHint(hint int) (bool, error) {
	g.HintCount[hint] = 0
	data := &g.DB.Hints[hint]

	accepted, err := g.yes(data.Question, 0, hintDeclineMessage)
	if err != nil || !accepted {
		return false, err
	}

	// Ref: advent.for FORMAT 40012 - the blank line belongs to the TYPE.
	out := g.outputWriter()
	fmt.Fprintf(out, "\n I am prepared to give you a hint, but it will cost you%2d points.\n", data.Points)

	used, err := g.yes(hintQuestionMessage, data.Answer, hintDeclineMessage)
	if err != nil {
		return false, err
	}
	g.HintUsed[hint] = used
	if used && g.Limit > lampWarningLimit {
		g.Limit += hintLampBonus * data.Points
	}
	return used, nil
}

// hintPenalty returns the total score reduction for all accepted hints,
// including the two special hints below 4. The scoring layer applies this at
// label 20030.
//
// Ref: advent.for labels 20030 and 2057.
func (g *Game) hintPenalty() int {
	if g.DB == nil {
		return 0
	}
	total := 0
	for hint := 1; hint <= g.DB.HintMax && hint <= MaxHints; hint++ {
		if g.HintUsed[hint] {
			total += g.DB.Hints[hint].Points
		}
	}
	return total
}
