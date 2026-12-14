// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the core object-manipulation verbs from advent.for:
// TAKE/CARRY, DROP/THROW, OPEN/UNLOCK/LOCK, LIGHT/ON, EXTINGUISH/OFF, and WAVE.
// It covers the intransitive handlers 8010 and 8040, together with the
// transitive handlers 9010, 9020, 9040, 9070, 9080, 9090, and 9170. The
// remaining action verbs are added by later layers.
//
// The original action routines rely on shared VERB, OBJ, and SPK variables and
// jump to labels 2009-2012 to print the final message. This port keeps the same
// control flow locally: each action either prints its message as it runs or
// returns an ActionResult that the turn loop can use for room descriptions,
// death, or endgame transitions.

// actionResult reports state changes that belong to the turn loop rather than to
// the action routine itself.
type actionResult struct {
	// NewLoc is the destination requested by an action that performs a null
	// motion after changing object state, such as throwing the axe.
	NewLoc int

	// Moved reports that the action changed the player's room.
	Moved bool

	// Redescribe asks the caller to run the label 2000 room description, for
	// example after lighting the lamp in a dark room.
	Redescribe bool

	// Died reports that the action entered the death path at label 99.
	Died bool

	// Ended reports that the action reached the endgame exit at label 19000 or
	// asked the scoring routine to finish the adventure.
	Ended bool

	// Score reports that the action reached label 8240 and the caller must run
	// the scoring section before resuming play.
	Score bool
}

// performAction executes one action command. The optional words carry the
// complete input words from the command parser; they are needed by SAY, FOO and
// the read-in-the-dark feedback, which all echo or look up the original text.
// Verbs implemented by later prompts fall back to their ACTSPK default message,
// which keeps unsupported commands harmless while the port is assembled
// incrementally.
//
// Ref: advent.for labels 4000, 4080, and 4090.
func (g *Game) performAction(verb, object int, words ...string) actionResult {
	if g.DB == nil || verb < 1 || verb > MaxActionVerbs {
		return actionResult{NewLoc: g.Loc}
	}

	g.Verb = verb

	switch verb {
	case VerbTake:
		return g.actionTake(object)
	case VerbDrop:
		return g.actionDrop(object)
	case VerbOpen, VerbLock:
		return g.actionOpen(verb, object)
	case VerbLight:
		return g.actionLightOn(object)
	case VerbExtinguish:
		return g.actionLightOff(object)
	case VerbWave:
		return g.actionWave(object)
	case VerbThrow:
		return g.actionThrow(object)
	case VerbSay:
		return g.actionSay(object, words)
	case VerbKill:
		return g.actionAttack(verb, object, words)
	case VerbPour:
		return g.actionPour(object)
	case VerbEat:
		return g.actionEat(object)
	case VerbDrink:
		return g.actionDrink(object)
	case VerbRub:
		return g.actionRub(object)
	case VerbQuit:
		return g.actionQuit()
	case VerbFind:
		return g.actionFind(object)
	case VerbInventory:
		return g.actionInventory(object)
	case VerbFeed:
		return g.actionFeed(object)
	case VerbFill:
		return g.actionFill(object)
	case VerbBlast:
		return g.actionBlast(object)
	case VerbFoo:
		return g.actionFoo(firstActionWord(words))
	case VerbBrief:
		return g.actionBrief()
	case VerbRead:
		return g.actionRead(object, words)
	case VerbBreak:
		return g.actionBreak(object)
	case VerbWake:
		return g.actionWake(object)
	case VerbScore:
		return g.actionScore()
	case VerbHours:
		return g.actionHours()
	}

	g.rspeak(g.actionDefault(verb))
	return actionResult{NewLoc: g.Loc}
}

// actionDefault returns ACTSPK[verb], or zero when the database or verb is
// invalid.
//
// Ref: advent.for label 4000 - SPK=ACTSPK(VERB).
func (g *Game) actionDefault(verb int) int {
	if g.DB == nil || verb < 1 || verb > MaxActionVerbs {
		return 0
	}
	return g.DB.ActionDefaults[verb]
}

// actionWhat prints the shared "What?" response used by the intransitive
// handlers when the command is ambiguous.
//
// Ref: advent.for labels 8000 and 8002.
func (g *Game) actionWhat() actionResult {
	g.speak(Message{"What?"})
	return actionResult{NewLoc: g.Loc}
}

// actionTake implements TAKE/CARRY.
//
// Ref: advent.for labels 8010 and 9010-9018.
func (g *Game) actionTake(object int) actionResult {
	if object == 0 {
		return g.actionTakeAutomatic()
	}
	if !g.objectInRange(object) {
		return g.actionWhat()
	}

	// Ref: advent.for label 9010 - already carrying the object.
	if g.toting(object) {
		g.rspeak(g.actionDefault(VerbTake))
		return actionResult{NewLoc: g.Loc}
	}

	spk := 25
	if object == ObjPlant && g.Prop[ObjPlant] <= 0 {
		spk = 115
	}
	if object == ObjBear && g.Prop[ObjBear] == 1 {
		spk = 169
	}
	if object == ObjChain && g.Prop[ObjChain] != 0 {
		spk = 170
	}

	// Fixed and two-sided objects cannot be carried.
	if g.Fixed[object] != 0 {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	if object != ObjWater && object != ObjOil {
		return g.takeMovable(object)
	}

	// Ref: advent.for label 9010 - water and oil live inside the bottle.
	if g.here(ObjBottle) && g.liq() == object {
		return g.takeMovable(ObjBottle)
	}

	// Taking a liquid with an empty bottle fills it through label 9220.
	object = ObjBottle
	if g.toting(ObjBottle) && g.Prop[ObjBottle] == 1 {
		return g.fillBottleAtLoc()
	}

	if g.Prop[ObjBottle] != 1 {
		spk = 105
	}
	if !g.toting(ObjBottle) {
		spk = 104
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionTakeAutomatic implements the intransitive TAKE handler. It succeeds
// only when exactly one object is present and no active dwarf is in the room.
//
// Ref: advent.for label 8010.
func (g *Game) actionTakeAutomatic() actionResult {
	if g.Loc < 1 || g.Loc > MaxRooms {
		return g.actionWhat()
	}
	list := g.RoomObjects[g.Loc]
	if len(list) != 1 {
		return g.actionWhat()
	}
	for i := 1; i <= DwarfCount; i++ {
		if g.DLoc[i] == g.Loc && g.DFlag >= 2 {
			return g.actionWhat()
		}
	}

	object := list[0]
	if object > MaxObjects {
		object -= MaxObjects
	}
	return g.actionTake(object)
}

// takeMovable performs the common pickup path after the fixed/liquid checks.
// The carrying-limit test happens before the bird-and-cage special case, as in
// the original source.
//
// Ref: advent.for labels 9016-9014.
func (g *Game) takeMovable(object int) actionResult {
	if g.carryingFull() {
		g.rspeak(92)
		return actionResult{NewLoc: g.Loc}
	}

	if object == ObjBird {
		switch {
		case g.Prop[ObjBird] != 0:
			// The bird is already caged.
		case g.toting(ObjRod):
			g.rspeak(26)
			return actionResult{NewLoc: g.Loc}
		case !g.toting(ObjCage):
			g.rspeak(27)
			return actionResult{NewLoc: g.Loc}
		default:
			g.Prop[ObjBird] = 1
		}
	}

	// Bird and cage travel together once the bird has been caught.
	if (object == ObjBird || object == ObjCage) && g.Prop[ObjBird] != 0 {
		g.carry(ObjBird+ObjCage-object, g.Loc)
	}
	g.carry(object, g.Loc)

	// The liquid inside the bottle follows the bottle.
	if object == ObjBottle {
		if liquid := g.liq(); liquid != 0 {
			g.Place[liquid] = -1
		}
	}

	// Ref: advent.for label 2009 - GOTO 2009 sets SPK=54 ("OK").
	g.rspeak(54)
	return actionResult{NewLoc: g.Loc}
}

// fillBottleAtLoc implements the bottle-filling part of label 9220 used when
// the player tries to TAKE WATER or TAKE OIL with an empty carried bottle.
//
// Ref: advent.for label 9220.
func (g *Game) fillBottleAtLoc() actionResult {
	if !g.here(ObjBottle) {
		return g.actionWhat()
	}

	spk := 107
	if g.liqLoc(g.Loc) == 0 {
		spk = 106
	}
	if g.liq() != 0 {
		spk = 105
	}
	if spk != 107 {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjBottle] = (g.DB.Locations[g.Loc].Conditions % 4) / 2 * 2
	liquid := g.liq()
	if g.toting(ObjBottle) {
		g.Place[liquid] = -1
	}
	if liquid == ObjOil {
		spk = 108
	}
	g.rspeak(spk)
	return actionResult{NewLoc: g.Loc}
}

// actionDrop implements DROP/RELEASE and the ordinary-object path shared with
// THROW.
//
// Ref: advent.for labels 9020-9028.
func (g *Game) actionDrop(object int) actionResult {
	if object == 0 {
		return g.actionWhat()
	}
	if !g.objectInRange(object) {
		return g.actionWhat()
	}

	// Ref: advent.for label 9020 - the phony rod can stand in for the real rod.
	if g.toting(ObjRod2) && object == ObjRod && !g.toting(ObjRod) {
		object = ObjRod2
	}
	if !g.toting(object) {
		g.rspeak(g.actionDefault(VerbDrop))
		return actionResult{NewLoc: g.Loc}
	}

	switch {
	case object == ObjBird && g.here(ObjSnake):
		g.rspeak(30)
		if g.Closed {
			g.rspeak(136)
			return actionResult{NewLoc: g.Loc, Ended: true}
		}
		g.dstroy(ObjSnake)
		g.Prop[ObjSnake] = 1

	case object == ObjCoins && g.here(ObjVending):
		g.dstroy(ObjCoins)
		g.drop(ObjBatteries, g.Loc)
		g.pspeak(ObjBatteries, 0)
		return actionResult{NewLoc: g.Loc}

	case object == ObjBird && g.at(ObjDragon) && g.Prop[ObjDragon] == 0:
		g.rspeak(154)
		g.dstroy(ObjBird)
		g.Prop[ObjBird] = 0
		if g.Place[ObjSnake] == g.DB.Objects[ObjSnake].InitialPlace {
			g.Tally2++
		}
		return actionResult{NewLoc: g.Loc}

	case object == ObjBear && g.at(ObjTroll):
		g.rspeak(163)
		g.move(ObjTroll, 0)
		g.move(ObjTroll+MaxObjects, 0)
		g.move(ObjTroll2, g.DB.Objects[ObjTroll].InitialPlace)
		g.move(ObjTroll2+MaxObjects, g.DB.Objects[ObjTroll].InitialFixed)
		g.juggle(ObjChasm)
		g.Prop[ObjTroll] = 2

	case object == ObjVase && g.Loc != g.DB.Objects[ObjPillow].InitialPlace:
		// Ref: advent.for label 9028 - the Ming vase shatters unless it is
		// dropped in the room where the velvet pillow starts.
		g.Prop[ObjVase] = 2
		if g.at(ObjPillow) {
			g.Prop[ObjVase] = 0
		}
		g.pspeak(ObjVase, g.Prop[ObjVase]+1)
		if g.Prop[ObjVase] != 0 {
			g.Fixed[ObjVase] = -1
		}

	case object == ObjVase:
		g.rspeak(54)
	}

	g.finishDrop(object)
	return actionResult{NewLoc: g.Loc}
}

// finishDrop implements label 9021, the common tail for every DROP path.
//
// Ref: advent.for label 9021.
func (g *Game) finishDrop(object int) {
	liquid := g.liq()
	if liquid == object {
		object = ObjBottle
	}
	if object == ObjBottle && liquid != 0 {
		g.Place[liquid] = 0
	}
	if object == ObjCage && g.Prop[ObjBird] != 0 {
		g.drop(ObjBird, g.Loc)
	}
	if object == ObjBird {
		g.Prop[ObjBird] = 0
	}
	g.drop(object, g.Loc)
}

// actionThrow implements THROW/TOSS. Most objects fall through to DROP, while
// the axe and food have special combat paths.
//
// Ref: advent.for labels 9170-9178.
func (g *Game) actionThrow(object int) actionResult {
	if object == 0 {
		return g.actionWhat()
	}
	if !g.objectInRange(object) {
		return g.actionWhat()
	}

	if g.toting(ObjRod2) && object == ObjRod && !g.toting(ObjRod) {
		object = ObjRod2
	}
	if !g.toting(object) {
		g.rspeak(g.actionDefault(VerbThrow))
		return actionResult{NewLoc: g.Loc}
	}

	// Treasures satisfy the troll's demand.
	if object >= FirstTreasure && object <= MaxTreasures && g.at(ObjTroll) {
		return g.throwTreasureToTroll(object)
	}

	// Throwing food to the bear is the same as FEED BEAR.
	if object == ObjFood && g.here(ObjBear) {
		return g.throwFoodToBear()
	}

	if object != ObjAxe {
		return g.actionDrop(object)
	}

	// Ref: advent.for labels 9171-9175 - an axe can hit a dwarf.
	for i := 1; i <= DwarfCount; i++ {
		if g.DLoc[i] != g.Loc {
			continue
		}

		spk := 48
		roll := 0
		if g.Rand != nil {
			roll = g.Rand.IntN(3)
		}
		if roll != 0 {
			g.DSeen[i] = false
			g.DLoc[i] = 0
			spk = 47
			g.DKill++
			if g.DKill == 1 {
				spk = 149
			}
		}
		g.rspeak(spk)
		g.drop(ObjAxe, g.Loc)
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 9175 - axe versus dragon or troll.
	if g.at(ObjDragon) && g.Prop[ObjDragon] == 0 {
		g.rspeak(152)
		g.drop(ObjAxe, g.Loc)
		return actionResult{NewLoc: g.Loc}
	}
	if g.at(ObjTroll) {
		g.rspeak(158)
		g.drop(ObjAxe, g.Loc)
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 9176 - throwing the axe at the bear loses it.
	if g.here(ObjBear) && g.Prop[ObjBear] == 0 {
		g.rspeak(164)
		g.drop(ObjAxe, g.Loc)
		g.Fixed[ObjAxe] = -1
		g.Prop[ObjAxe] = 1
		g.juggle(ObjBear)
		return actionResult{NewLoc: g.Loc}
	}

	// With no target the original falls into ATTACK at label 9120 with the
	// current verb still set to THROW. The bird special case there checks
	// VERB to avoid attacking a bird with a thrown axe.
	return g.actionAttack(VerbThrow, 0, nil)
}

// throwTreasureToTroll implements label 9178: the troll accepts the treasure
// and disappears with it, leaving the phony troll in the bridge room.
//
// Ref: advent.for label 9178.
func (g *Game) throwTreasureToTroll(object int) actionResult {
	g.rspeak(159)
	g.drop(object, 0)
	g.move(ObjTroll, 0)
	g.move(ObjTroll+MaxObjects, 0)
	g.drop(ObjTroll2, g.DB.Objects[ObjTroll].InitialPlace)
	g.drop(ObjTroll2+MaxObjects, g.DB.Objects[ObjTroll].InitialFixed)
	g.juggle(ObjChasm)
	return actionResult{NewLoc: g.Loc}
}

// throwFoodToBear implements the FEED BEAR branch reached from THROW FOOD.
//
// Ref: advent.for labels 9177 and 9214.
func (g *Game) throwFoodToBear() actionResult {
	spk := 102
	if g.Prop[ObjBear] == 3 {
		spk = 110
	}
	if !g.here(ObjFood) {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.dstroy(ObjFood)
	g.Prop[ObjBear] = 1
	g.Fixed[ObjAxe] = 0
	g.Prop[ObjAxe] = 0
	g.rspeak(168)
	return actionResult{NewLoc: g.Loc}
}

// actionOpen implements OPEN/UNLOCK/LOCK, including the intransitive object
// guess at label 8040.
//
// Ref: advent.for labels 8040-9049.
func (g *Game) actionOpen(verb, object int) actionResult {
	spk := 28
	if object == 0 {
		// Ref: advent.for label 8040 - infer the lockable object in the room.
		if g.here(ObjClam) {
			object = ObjClam
		}
		if g.here(ObjOyster) {
			object = ObjOyster
		}
		if g.at(ObjDoor) {
			object = ObjDoor
		}
		if g.at(ObjGrate) {
			object = ObjGrate
		}
		if object != 0 && g.here(ObjChain) {
			return g.actionWhat()
		}
		if g.here(ObjChain) {
			object = ObjChain
		}
		if object == 0 {
			g.rspeak(spk)
			return actionResult{NewLoc: g.Loc}
		}
	} else {
		spk = g.actionDefault(verb)
	}

	if !g.objectInRange(object) {
		return g.actionWhat()
	}

	// Ref: advent.for label 9046 - clams and oysters.
	if object == ObjClam || object == ObjOyster {
		return g.openShell(object, verb)
	}

	// Ref: advent.for labels 9040-9043 - lockable objects.
	if object == ObjDoor {
		spk = 111
		if g.Prop[ObjDoor] == 1 {
			spk = 54
		}
	}
	if object == ObjCage {
		spk = 32
	}
	if object == ObjKeys {
		spk = 55
	}
	if object == ObjGrate || object == ObjChain {
		spk = 31
	}
	if spk != 31 || !g.here(ObjKeys) {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	if object == ObjChain {
		return g.openChain(verb)
	}

	// Ref: advent.for label 9040 - opening the grate during the closing
	// sequence triggers the panic warning.
	if g.Closing {
		if !g.Panic {
			g.Clock2 = 15
		}
		g.Panic = true
		g.rspeak(130)
		return actionResult{NewLoc: g.Loc}
	}

	// Ref: advent.for label 9043.
	message := 34 + g.Prop[ObjGrate]
	g.Prop[ObjGrate] = 1
	if verb == VerbLock {
		g.Prop[ObjGrate] = 0
	}
	message += 2 * g.Prop[ObjGrate]
	g.rspeak(message)
	return actionResult{NewLoc: g.Loc}
}

// openShell implements the clam/oyster branch at label 9046. Only the giant
// clam opens and releases the pearl.
//
// Ref: advent.for label 9046.
func (g *Game) openShell(object, verb int) actionResult {
	k := 0
	if object == ObjOyster {
		k = 1
	}

	spk := 124 + k
	if g.toting(object) {
		spk = 120 + k
	}
	if !g.toting(ObjTrident) {
		spk = 122 + k
	}
	if verb == VerbLock {
		spk = 61
	}
	if spk != 124 {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.rspeak(124)
	g.dstroy(ObjClam)
	g.drop(ObjOyster, g.Loc)
	g.drop(ObjPearl, LocShellRoom)
	return actionResult{NewLoc: g.Loc}
}

// openChain implements unlocking and locking the bear's golden chain.
//
// Ref: advent.for labels 9048-9049.
func (g *Game) openChain(verb int) actionResult {
	if verb == VerbLock {
		spk := 172
		if g.Prop[ObjChain] != 0 {
			spk = 34
		}
		if g.Loc != g.DB.Objects[ObjChain].InitialPlace {
			spk = 173
		}
		if spk != 172 {
			g.rspeak(spk)
			return actionResult{NewLoc: g.Loc}
		}

		g.Prop[ObjChain] = 2
		if g.toting(ObjChain) {
			g.drop(ObjChain, g.Loc)
		}
		g.Fixed[ObjChain] = -1
		g.rspeak(172)
		return actionResult{NewLoc: g.Loc}
	}

	spk := 171
	if g.Prop[ObjBear] == 0 {
		spk = 41
	}
	if g.Prop[ObjChain] == 0 {
		spk = 37
	}
	if spk != 171 {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjChain] = 0
	g.Fixed[ObjChain] = 0
	if g.Prop[ObjBear] != 3 {
		g.Prop[ObjBear] = 2
	}
	g.Fixed[ObjBear] = 2 - g.Prop[ObjBear]
	g.rspeak(171)
	return actionResult{NewLoc: g.Loc}
}

// actionLightOn implements LIGHT/ON.
//
// Ref: advent.for label 9070.
func (g *Game) actionLightOn(object int) actionResult {
	if !g.here(ObjLamp) {
		g.rspeak(g.actionDefault(VerbLight))
		return actionResult{NewLoc: g.Loc}
	}
	if g.Limit < 0 {
		g.rspeak(184)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjLamp] = 1
	g.rspeak(39)
	if g.WZDark {
		return actionResult{NewLoc: g.Loc, Redescribe: true}
	}
	return actionResult{NewLoc: g.Loc}
}

// actionLightOff implements EXTINGUISH/OFF.
//
// Ref: advent.for label 9080.
func (g *Game) actionLightOff(object int) actionResult {
	if !g.here(ObjLamp) {
		g.rspeak(g.actionDefault(VerbExtinguish))
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjLamp] = 0
	g.rspeak(40)
	if g.dark() {
		g.rspeak(16)
	}
	return actionResult{NewLoc: g.Loc}
}

// actionWave implements WAVE/SHAKE/SWING. Only waving the black rod at the
// fissure has an effect.
//
// Ref: advent.for label 9090.
func (g *Game) actionWave(object int) actionResult {
	if object == 0 {
		return g.actionWhat()
	}
	if !g.objectInRange(object) {
		return g.actionWhat()
	}

	spk := g.actionDefault(VerbWave)
	if !g.toting(object) && (object != ObjRod || !g.toting(ObjRod2)) {
		spk = 29
	}
	if object != ObjRod || !g.at(ObjFissure) || !g.toting(object) || g.Closing {
		g.rspeak(spk)
		return actionResult{NewLoc: g.Loc}
	}

	g.Prop[ObjFissure] = 1 - g.Prop[ObjFissure]
	g.pspeak(ObjFissure, 2-g.Prop[ObjFissure])
	return actionResult{NewLoc: g.Loc}
}
