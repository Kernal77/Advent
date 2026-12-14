package main

// This file implements the environmental, informational and magic action verbs
// from advent.for: ATTACK/KILL, POUR, EAT, DRINK, RUB, FEED, FILL, SAY, the FEE
// FIE FOE FOO sequence, FIND, INVENTORY, BRIEF, READ, BREAK, WAKE, QUIT, SCORE
// and HOURS. It covers the intransitive handlers 8140-8310 and the transitive
// handlers 9120-9290.
//
// The original keeps the action routines on shared VERB, OBJ and SPK variables
// and exits through labels 2009-2012. This port returns an actionResult so the
// turn loop added by a later layer can apply room changes, redraw the room, run
// scoring or stop at the endgame exit.

// performCommand executes a fully parsed command. It is the bridge between the
// syntactic analyser in command.go and the action and travel engines.
func (g *Game) performCommand(command Command) actionResult {
	switch command.Kind {
	case CommandMotion:
		result := g.motion(command.Motion)
		return actionResult{
			NewLoc: result.NewLoc,
			Moved:  result.Moved,
			Died:   result.Died,
		}
	case CommandAction:
		return g.performAction(command.Verb, command.Object, command.FirstWord, command.SecondWord)
	}
	return actionResult{NewLoc: g.Loc}
}

// firstActionWord returns the first complete input word, or an empty string
// when the caller supplied no words.
func firstActionWord(words []string) string {
	if len(words) > 0 {
		return words[0]
	}
	return ""
}

// lastActionWord returns the last non-empty complete input word. Commands that
// re-analyse an object after a verb use this to recover the object text.
func lastActionWord(words []string) string {
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] != "" {
			return words[i]
		}
	}
	return ""
}

// actionAttack implements ATTACK/KILL. THROW reaches the same routine when it
// has no special target. An omitted object is resolved against the enemies
// present; if more than one remains the handler asks "What?".
//
// Ref: advent.for labels 9120-9126.
func (g *Game) actionAttack(verb, object int, words []string) actionResult {
	spk := g.actionDefault(verb)

	if object == 0 {
		dwarf := 0
		for i := 1; i <= DwarfCount; i++ {
			if g.DLoc[i] == g.Loc && g.DFlag >= 2 {
				dwarf = i
				break
			}
		}
		if dwarf != 0 {
			object = ObjDwarf
		}
		if g.here(ObjSnake) {
			object = object*100 + ObjSnake
		}
		if g.at(ObjDragon) && g.Prop[ObjDragon] == 0 {
			object = object*100 + ObjDragon
		}
		if g.at(ObjTroll) {
			object = object*100 + ObjTroll
		}
		if g.here(ObjBear) && g.Prop[ObjBear] == 0 {
			object = object*100 + ObjBear
		}
		if object > MaxObjects {
			return g.actionWhat()
		}
		if object == 0 {
			// A thrown axe is not allowed to hit the bird.
			if g.here(ObjBird) && verb != VerbThrow {
				object = ObjBird
			}
			if g.here(ObjClam) || g.here(ObjOyster) {
				object = object*100 + ObjClam
			}
			if object > MaxObjects {
				return g.actionWhat()
			}
		}
	}

	if object == ObjBird {
		spk = 137
		if g.Closed {
			g.rspeak(spk)
			return actionResult{NewLoc: g.Loc}
		}
		g.dstroy(ObjBird)
		g.Prop[ObjBird] = 0
		if g.Place[ObjSnake] == g.DB.Objects[ObjSnake].InitialPlace {
			g.Tally2++
		}
		spk = 45
	}

	if object == 0 {
		spk = 44
	}
	if object == ObjClam || object == ObjOyster {
		spk = 150
	}
	if object == ObjSnake {
		spk = 46
	}
	if object == ObjDwarf {
		spk = 49
		// Ref: advent.for label 9125 - an attack on a dwarf in the closing
		// repository ends the game at label 19000.
		if g.Closed {
			g.rspeak(136)
			return actionResult{NewLoc: g.Loc, Ended: true}
		}
	}
	if object == ObjDragon {
		spk = 167
	}
	if object == ObjTroll {
		spk = 157
	}
	if object == ObjBear {
		spk = 165 + (g.Prop[ObjBear]+1)/2
	}
	if object != ObjDragon || g.Prop[ObjDragon] != 0 {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for labels 9125-9126 - the bare-handed dragon easter egg.
	g.rspeak(49)
	answer, err := g.getIn()
	if err != nil || (answer.Word1 != "Y" && answer.Word1 != "YES") {
		g.FooBar = 0
		return actionResult{NewLoc: g.Loc}
	}

	g.pspeak(ObjDragon, 1)
	g.Prop[ObjDragon] = 2
	g.Prop[ObjRug] = 0
	room := (g.DB.Objects[ObjDragon].InitialPlace + g.DB.Objects[ObjDragon].InitialFixed) / 2
	initialPlace := g.DB.Objects[ObjDragon].InitialPlace
	initialFixed := g.DB.Objects[ObjDragon].InitialFixed

	g.move(ObjDragon+MaxObjects, -1)
	g.move(ObjRug+MaxObjects, 0)
	g.move(ObjDragon, room)
	g.move(ObjRug, room)
	for obj := 1; obj <= MaxObjects; obj++ {
		if g.Place[obj] == initialPlace || g.Place[obj] == initialFixed {
			g.move(obj, room)
		}
	}

	g.Loc = room
	g.NewLoc = room
	return actionResult{NewLoc: room, Moved: true, Redescribe: true}
}

// actionPour implements POUR. It assumes the bottle contents when no object or
// the bottle itself is named, waters the beanstalk, and oils the rusty door.
//
// Ref: advent.for labels 9130-9132.
func (g *Game) actionPour(object int) actionResult {
	if object == ObjBottle || object == 0 {
		object = g.liq()
	}
	if object == 0 {
		return g.actionWhat()
	}
	if !g.toting(object) {
		g.rspeak(g.actionDefault(VerbPour))
		return actionResult{NewLoc: g.Loc}
	}

	spk := 78
	if object != ObjOil && object != ObjWater {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjBottle] = 1
	g.Place[object] = 0
	spk = 77
	if !g.at(ObjPlant) && !g.at(ObjDoor) {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 9132 - the rusty door responds to oil.
	if g.at(ObjDoor) {
		g.Prop[ObjDoor] = 0
		if object == ObjOil {
			g.Prop[ObjDoor] = 1
		}
		g.rspeak(113 + g.Prop[ObjDoor])
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 9130 - only water affects the beanstalk. The
	// PSPEAK call uses the old property value before the plant advances.
	spk = 112
	if object != ObjWater {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}
	g.pspeak(ObjPlant, g.Prop[ObjPlant]+1)
	g.Prop[ObjPlant] = (g.Prop[ObjPlant] + 2) % 6
	g.Prop[ObjPlant2] = g.Prop[ObjPlant] / 2

	// K=NULL at label 9130 requests a fresh room description.
	return actionResult{NewLoc: g.Loc, Redescribe: true}
}

// actionEat implements EAT/DEVOUR, both the intransitive food guess and the
// transitive list of implausible meals.
//
// Ref: advent.for labels 8140-8142 and 9140.
func (g *Game) actionEat(object int) actionResult {
	if object == 0 {
		if !g.here(ObjFood) {
			return g.actionWhat()
		}
		return g.eatFood()
	}
	if object == ObjFood {
		return g.eatFood()
	}

	spk := g.actionDefault(VerbEat)
	switch object {
	case ObjBird, ObjSnake, ObjClam, ObjOyster, ObjDwarf, ObjDragon, ObjTroll, ObjBear:
		spk = 71
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// eatFood is the common EAT FOOD tail at label 8142.
func (g *Game) eatFood() actionResult {
	g.dstroy(ObjFood)
	g.rspeak(72)
	return actionResult{NewLoc: g.Loc}
}

// actionDrink implements DRINK. With no object it prefers water in the bottle,
// then a stream or other water feature in the room.
//
// Ref: advent.for label 9150.
func (g *Game) actionDrink(object int) actionResult {
	spk := g.actionDefault(VerbDrink)
	if object == 0 && g.liqLoc(g.Loc) != ObjWater && (g.liq() != ObjWater || !g.here(ObjBottle)) {
		return g.actionWhat()
	}
	if object != 0 && object != ObjWater {
		spk = 110
	}
	if spk == 110 || g.liq() != ObjWater || !g.here(ObjBottle) {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjBottle] = 1
	g.Place[ObjWater] = 0
	g.rspeak(74)
	return actionResult{NewLoc: g.Loc}
}

// actionRub implements RUB, whose only near-sensible target is the lamp.
//
// Ref: advent.for label 9160.
func (g *Game) actionRub(object int) actionResult {
	if object == 0 {
		// RUB is an intransitive verb that points at label 8000.
		return g.actionWhat()
	}
	spk := g.actionDefault(VerbRub)
	if object != ObjLamp {
		spk = 76
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionFeed implements FEED. Food calms the bear, a bird distracts the snake,
// and dwarves react badly to being fed coal.
//
// Ref: advent.for labels 9210-9215.
func (g *Game) actionFeed(object int) actionResult {
	if object == 0 {
		// FEED has no intransitive handler in the original dispatch table.
		return g.actionWhat()
	}

	spk := g.actionDefault(VerbFeed)
	switch object {
	case ObjBird:
		spk = 100
	case ObjSnake, ObjDragon, ObjTroll:
		spk = 102
		if object == ObjDragon && g.Prop[ObjDragon] != 0 {
			spk = 110
		}
		if object == ObjTroll {
			spk = 182
		}
		if object == ObjSnake && !g.Closed && g.here(ObjBird) {
			spk = 101
			g.dstroy(ObjBird)
			g.Prop[ObjBird] = 0
			g.Tally2++
		}
	case ObjDwarf:
		if g.here(ObjFood) {
			spk = 103
			g.DFlag++
		}
	case ObjBear:
		if g.Prop[ObjBear] == 0 {
			spk = 102
		}
		if g.Prop[ObjBear] == 3 {
			spk = 110
		}
		if g.here(ObjFood) {
			g.dstroy(ObjFood)
			g.Prop[ObjBear] = 1
			g.Fixed[ObjAxe] = 0
			g.Prop[ObjAxe] = 0
			spk = 168
		}
	default:
		spk = 14
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionFill implements FILL. It fills the bottle from the current room and
// reproduces the Ming vase's unpleasant reaction to water.
//
// Ref: advent.for labels 9220-9222.
func (g *Game) actionFill(object int) actionResult {
	if object == ObjVase {
		// Ref: advent.for label 9222 - the temperature change shatters the
		// vase. Label 9024 then runs the ordinary vase-drop behaviour.
		spk := g.actionDefault(VerbPour)
		if g.liqLoc(g.Loc) == 0 {
			spk = 144
		}
		if g.liqLoc(g.Loc) == 0 || !g.toting(ObjVase) {
			g.rspeak(spk)
			return actionResult{NewLoc: g.Loc}
		}
		g.rspeak(145)
		return g.actionDrop(ObjVase)
	}

	if object != 0 && object != ObjBottle {
		g.rspeak(g.actionDefault(VerbFill))
		return actionResult{NewLoc: g.Loc}
	}
	if object == 0 && !g.here(ObjBottle) {
		return g.actionWhat()
	}
	return g.fillBottleAtLoc()
}

// actionSay implements SAY and the magic words. A magic word restarts the
// normal command analysis in the original; here the equivalent motion or FEE
// FIE FOE FOO handler is called directly.
//
// Ref: advent.for labels 9030-9035.
func (g *Game) actionSay(object int, words []string) actionResult {
	_ = object

	word := firstActionWord(words)
	if len(words) > 1 && words[1] != "" {
		word = words[1]
	}

	code := g.vocab(word, -1)
	switch code {
	case MotionXyzzy, MotionPlugh, MotionPlover:
		result := g.motion(code)
		return actionResult{
			NewLoc: result.NewLoc,
			Moved:  result.Moved,
			Died:   result.Died,
		}
	case 2025:
		// FEE, FIE, FOE, FOO and FUM share action verb 25.
		return g.actionFoo(word)
	}

	g.printDynamic("Okay, \"", word, "\".")
	return actionResult{NewLoc: g.Loc}
}

// actionFoo implements FEE FIE FOE FOO. The four words must be spoken in order;
// FOO teleports the golden eggs back to the giant room.
//
// Ref: advent.for labels 8250-8252.
func (g *Game) actionFoo(word string) actionResult {
	k := g.vocab(word, int(VocabSpecial))
	spk := 42
	// FOOBAR holds the previous word's 1-based ID. The original flips its sign
	// between commands, so its test FOOBAR == 1-K is equivalent to requiring
	// the next positive ID here.
	if g.FooBar != k-1 {
		if g.FooBar != 0 {
			spk = 151
		}
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.FooBar = k
	if k != 4 {
		g.rspeak(54)
		return actionResult{NewLoc: g.Loc}
	}

	g.FooBar = 0
	initialPlace := g.DB.Objects[ObjEggs].InitialPlace
	if g.Place[ObjEggs] == initialPlace ||
		(g.toting(ObjEggs) && g.Loc == initialPlace) {
		return actionResult{NewLoc: g.Loc}
	}

	// If the eggs were stolen from the troll before the bridge crossing, bring
	// the troll back as well.
	if g.Place[ObjEggs] == 0 && g.Place[ObjTroll] == 0 && g.Prop[ObjTroll] == 0 {
		g.Prop[ObjTroll] = 1
	}

	state := 2
	if g.here(ObjEggs) {
		state = 1
	}
	if g.Loc == initialPlace {
		state = 0
	}
	g.move(ObjEggs, initialPlace)
	g.pspeak(ObjEggs, state)
	return actionResult{NewLoc: g.Loc}
}

// actionFind implements FIND/WHERE. It reports whether the named object is
// carried, here, present as a room liquid, or visible as an active dwarf.
//
// Ref: advent.for label 9190.
func (g *Game) actionFind(object int) actionResult {
	spk := g.actionDefault(VerbFind)
	if g.at(object) ||
		(g.liq() == object && g.at(ObjBottle)) ||
		object == g.liqLoc(g.Loc) {
		spk = 94
	}
	for i := 1; i <= DwarfCount; i++ {
		if g.DLoc[i] == g.Loc && g.DFlag >= 2 && object == ObjDwarf {
			spk = 94
		}
	}
	if g.Closed {
		spk = 138
	}
	if g.toting(object) {
		spk = 24
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionInventory implements INVENTORY. With an object it behaves as FIND;
// otherwise it lists every carried item except the bear, which is reported by
// its own trailing message.
//
// Ref: advent.for labels 8200-8201.
func (g *Game) actionInventory(object int) actionResult {
	if object != 0 {
		return g.actionFind(object)
	}

	spk := 98
	for obj := 1; obj <= MaxObjects; obj++ {
		if obj == ObjBear || !g.toting(obj) {
			continue
		}
		if spk == 98 {
			g.rspeak(99)
		}
		g.BlankLine = false
		g.pspeak(obj, -1)
		g.BlankLine = true
		spk = 0
	}
	if g.toting(ObjBear) {
		spk = 141
	}
	if spk != 0 {
		g.rspeak(spk)
	}
	return actionResult{NewLoc: g.Loc}
}

// actionBrief implements BRIEF, which suppresses repeated long descriptions.
//
// Ref: advent.for label 8260.
func (g *Game) actionBrief() actionResult {
	g.AbbNum = 10000
	g.Detail = 3
	g.rspeak(156)
	return actionResult{NewLoc: g.Loc}
}

// actionRead implements READ/PERUSE. The intransitive form infers a single
// readable object; the transitive form checks its own target. Reading the
// oyster during the repository endgame offers the ten-point clue.
//
// Ref: advent.for labels 8270-9270.
func (g *Game) actionRead(object int, words []string) actionResult {
	transitive := object != 0
	if !transitive {
		if g.here(ObjMagazine) {
			object = ObjMagazine
		}
		if g.here(ObjTablet) {
			object = object*100 + ObjTablet
		}
		if g.here(ObjMessage) {
			object = object*100 + ObjMessage
		}
		if g.Closed && g.toting(ObjOyster) {
			object = ObjOyster
		}
		if object > MaxObjects || object == 0 || g.dark() {
			return g.actionWhat()
		}
	} else if g.dark() {
		// Ref: advent.for label 9270 - the dark-room path reuses the label 5190
		// "I see no ... here." feedback.
		g.printDynamic("I see no ", lastActionWord(words), " here.")
		return actionResult{NewLoc: g.Loc}
	}

	spk := g.actionDefault(VerbRead)
	switch object {
	case ObjMagazine:
		spk = 190
	case ObjTablet:
		spk = 196
	case ObjMessage:
		spk = 191
	case ObjOyster:
		if g.HintUsed[2] && g.toting(ObjOyster) {
			spk = 194
		}
		if !g.HintUsed[2] && g.toting(ObjOyster) && g.Closed {
			accepted, err := g.yes(192, 193, 54)
			if err == nil {
				g.HintUsed[2] = accepted
			}
			return actionResult{NewLoc: g.Loc}
		}
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionBreak implements BREAK/SHATTER. Vases and the repository mirror are
// the only things that respond.
//
// Ref: advent.for labels 9280-9282.
func (g *Game) actionBreak(object int) actionResult {
	spk := g.actionDefault(VerbBreak)
	if object == ObjMirror {
		spk = 148
	}
	if object == ObjVase && g.Prop[ObjVase] == 0 {
		// Ref: advent.for label 9282.
		if g.toting(ObjVase) {
			g.drop(ObjVase, g.Loc)
		}
		g.Prop[ObjVase] = 2
		g.Fixed[ObjVase] = -1
		g.rspeak(198)
		return actionResult{NewLoc: g.Loc}
	}
	if object == ObjMirror && g.Closed {
		g.rspeak(197)
		return actionResult{NewLoc: g.Loc, Ended: true}
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionWake implements WAKE/DISTURB. It only does anything to the sleeping
// dwarves in the closing repository, where it ends the game.
//
// Ref: advent.for label 9290.
func (g *Game) actionWake(object int) actionResult {
	if object != ObjDwarf || !g.Closed {
		g.rspeak(g.actionDefault(VerbWake))
		return actionResult{NewLoc: g.Loc}
	}
	g.rspeak(199)
	return actionResult{NewLoc: g.Loc, Ended: true}
}

// actionQuit implements QUIT. The confirmation uses YES; a positive answer
// marks the game as given up and hands control to the scoring section.
//
// Ref: advent.for labels 8180-8185.
func (g *Game) actionQuit() actionResult {
	gaveUp, err := g.yes(22, 54, 54)
	if err != nil {
		return actionResult{NewLoc: g.Loc}
	}
	if !gaveUp {
		return actionResult{NewLoc: g.Loc}
	}
	g.GaveUp = true
	return actionResult{NewLoc: g.Loc, Ended: true}
}

// actionScore implements SCORE. The original jumps to the scoring section with
// SCORNG set so that label 8241 can print the provisional total. The complete
// 350-point calculation is supplied by the scoring layer; this handler records
// the request for the caller.
//
// Ref: advent.for labels 8240-8243 and 20000.
func (g *Game) actionScore() actionResult {
	g.Scoring = true
	return actionResult{NewLoc: g.Loc, Score: true}
}

// actionHours implements HOURS. The current schedule is announced by magic
// message 6; the configurable wizard-hours table is supplied by the startup
// layer.
//
// Ref: advent.for label 8310 and subroutine HOURS.
func (g *Game) actionHours() actionResult {
	g.mspeak(6)
	return actionResult{NewLoc: g.Loc}
}
