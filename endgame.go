// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the death/reincarnation cycle, the cave-closing
// countdown, the repository endgame, and the BLAST verb from advent.for. The
// original ties these pieces together in the main turn loop: label 2608 ages
// CLOCK1 and CLOCK2, label 2 prevents the player from leaving while the cave is
// closing, labels 90-99 handle death, and labels 10000-11000 build the final
// repository. This port exposes each step as a method so the turn loop added by
// a later layer can call them in the same order.

// Initial countdown values from advent.for label 1750.
const (
	// initialClock1 is the number of turns after the last treasure is found
	// before the cave starts closing.
	initialClock1 = 30

	// initialClock2 is the number of turns from the first warning until the
	// repository endgame starts.
	initialClock2 = 50

	// panicClock2 is the shortened countdown used after the player tries to
	// leave through a sealed exit.
	panicClock2 = 15

	// repositoryNE and repositorySW are the hard-wired repository rooms from
	// labels 11000-11010.
	repositoryNE = 115 // LOC 115, northeast end
	repositorySW = 116 // LOC 116, southwest end
)

// InitEndgame restores the countdown, death counters, and endgame flags that the
// original sets during startup. MAXDIE is derived from the available obituary
// messages, exactly as at label 1800.
//
// Ref: advent.for labels 1750-1800.
func (g *Game) InitEndgame() {
	g.Clock1 = initialClock1
	g.Clock2 = initialClock2
	g.Closing = false
	g.Panic = false
	g.Closed = false
	g.GaveUp = false
	g.Scoring = false
	g.NumDie = 0
	g.Bonus = 0

	// Ref: advent.for label 1800 - MAXDIE counts the obituary questions
	// RTEXT(81), RTEXT(83), ... that are actually present.
	g.MaxDie = 0
	if g.DB != nil {
		for i := 0; i < 5; i++ {
			message := 81 + 2*i
			if message < len(g.DB.RandomMessages) && len(g.DB.RandomMessages[message]) > 0 {
				g.MaxDie = i + 1
			}
		}
	}
}

// ClockResult reports the countdown transitions that happened during one turn.
type ClockResult struct {
	// ClosingStarted reports that CLOCK1 reached zero and label 10000 ran.
	ClosingStarted bool

	// RepositoryStarted reports that CLOCK2 reached zero and label 11000 ran.
	RepositoryStarted bool
}

// tickClocks advances the cave-closing countdowns. The original calls this
// block after every input, before the action is executed.
//
// Ref: advent.for labels 2608 and 10000-11000.
func (g *Game) tickClocks() ClockResult {
	var result ClockResult

	// Ref: advent.for label 2608 - CLOCK1 only ticks once every treasure has
	// been located, while the player is inside the cave and not at Y2.
	if g.Tally == 0 && g.Loc >= LocHallOfMists && g.Loc != LocY2 {
		g.Clock1--
	}
	if g.Clock1 == 0 {
		g.startClosing()
		result.ClosingStarted = true
		return result
	}
	if g.Clock1 < 0 {
		g.Clock2--
	}
	if g.Clock2 == 0 {
		g.enterRepository()
		result.RepositoryStarted = true
	}

	return result
}

// checkClosingExit implements label 2: once the cave is closing, an attempt to
// move to any of the surface rooms 1-8 is refused. The first such attempt also
// shortens CLOCK2 to the panic countdown.
//
// Ref: advent.for labels 2 and 630-634.
func (g *Game) checkClosingExit(result MotionResult) MotionResult {
	if result.Died || result.NewLoc >= 9 || result.NewLoc == 0 || !g.Closing {
		return result
	}

	g.rspeak(130)
	result.NewLoc = g.Loc
	result.Moved = false
	g.NewLoc = g.Loc
	if !g.Panic {
		g.Clock2 = panicClock2
	}
	g.Panic = true
	return result
}

// startClosing implements label 10000. It locks the grate, destroys the bridge,
// removes the dwarves and pirate, clears the troll and bear, and starts the
// panic countdown.
//
// Ref: advent.for labels 10000-10010.
func (g *Game) startClosing() {
	g.Prop[ObjGrate] = 0
	g.Prop[ObjFissure] = 0

	for i := 1; i <= MaxDwarves; i++ {
		g.DSeen[i] = false
		g.DLoc[i] = 0
	}

	g.move(ObjTroll, 0)
	g.move(ObjTroll+MaxObjects, 0)
	g.move(ObjTroll2, g.Place[ObjTroll])
	g.move(ObjTroll2+MaxObjects, g.Fixed[ObjTroll])
	g.juggle(ObjChasm)

	if g.Prop[ObjBear] != 3 {
		g.dstroy(ObjBear)
	}
	g.Prop[ObjChain] = 0
	g.Fixed[ObjChain] = 0
	g.Prop[ObjAxe] = 0
	g.Fixed[ObjAxe] = 0

	g.rspeak(129)
	g.Clock1 = -1
	g.Closing = true
}

// enterRepository implements label 11000. It builds the two-room repository,
// moves the player to the northeast end, and destroys every object still in the
// player's hands.
//
// Ref: advent.for labels 11000-11010.
func (g *Game) enterRepository() {
	g.Prop[ObjBottle] = g.put(ObjBottle, repositoryNE, 1)
	g.Prop[ObjPlant] = g.put(ObjPlant, repositoryNE, 0)
	g.Prop[ObjOyster] = g.put(ObjOyster, repositoryNE, 0)
	g.Prop[ObjLamp] = g.put(ObjLamp, repositoryNE, 0)
	g.Prop[ObjRod] = g.put(ObjRod, repositoryNE, 0)
	g.Prop[ObjDwarf] = g.put(ObjDwarf, repositoryNE, 0)
	g.Loc = repositoryNE
	g.OldLoc = repositoryNE
	g.NewLoc = repositoryNE

	g.Prop[ObjGrate] = g.put(ObjGrate, repositorySW, 0)
	g.Prop[ObjSnake] = g.put(ObjSnake, repositorySW, 1)
	g.Prop[ObjBird] = g.put(ObjBird, repositorySW, 1)
	g.Prop[ObjCage] = g.put(ObjCage, repositorySW, 0)
	g.Prop[ObjRod2] = g.put(ObjRod2, repositorySW, 0)
	g.Prop[ObjPillow] = g.put(ObjPillow, repositorySW, 0)

	g.Prop[ObjMirror] = g.put(ObjMirror, repositoryNE, 0)
	g.Fixed[ObjMirror] = repositorySW

	// Ref: advent.for labels 11010 - drop anything else the player is carrying.
	for object := MaxObjects; object >= 1; object-- {
		if g.toting(object) {
			g.dstroy(object)
		}
	}

	g.rspeak(132)
	g.Closed = true
}

// DeathResult reports the outcome of the label 99 death routine.
type DeathResult struct {
	// Reincarnated reports that the player accepted another chance and was
	// moved back into the building.
	Reincarnated bool

	// Ended reports that the adventure must proceed to scoring and exit.
	Ended bool
}

// die implements labels 99-98. The caller enters here after a fatal pit fall,
// bridge collapse, or dwarf attack. Label 90's message and OLDLC2 update are
// performed by checkDarkness and the travel/dwarf code before this method runs.
//
// Ref: advent.for labels 90-99.
func (g *Game) die() (DeathResult, error) {
	// Ref: advent.for label 95 - no resurrection once the cave is closing.
	if g.Closing {
		g.rspeak(131)
		g.NumDie++
		return DeathResult{Ended: true}, nil
	}

	question := 81 + g.NumDie*2
	answer := 82 + g.NumDie*2
	reincarnate, err := g.yes(question, answer, 54)
	if err != nil {
		return DeathResult{}, err
	}
	g.NumDie++
	if g.NumDie == g.MaxDie || !reincarnate {
		return DeathResult{Ended: true}, nil
	}

	// Ref: advent.for label 99 - liquids simply vanish. The lamp is turned off
	// before the inventory is dropped, and the drop loop runs backwards so the
	// bird leaves the player's hands before the cage.
	g.Place[ObjWater] = 0
	g.Place[ObjOil] = 0
	if g.toting(ObjLamp) {
		g.Prop[ObjLamp] = 0
	}

	for object := MaxObjects; object >= 1; object-- {
		if !g.toting(object) {
			continue
		}
		where := g.OldLC2
		if object == ObjLamp {
			where = LocEndOfRoad
		}
		g.drop(object, where)
	}

	g.Loc = LocBuilding
	g.OldLoc = g.Loc
	g.NewLoc = g.Loc
	return DeathResult{Reincarnated: true}, nil
}

// actionBlast implements BLAST/DETONATE at label 9230. The rod must have been
// discovered and the repository must be active; otherwise the verb falls back
// to its ACTSPK message.
//
// Ref: advent.for label 9230.
func (g *Game) actionBlast(_ int) actionResult {
	if g.Prop[ObjRod2] < 0 || !g.Closed {
		g.rspeak(g.actionDefault(VerbBlast))
		return actionResult{NewLoc: g.Loc}
	}

	g.Bonus = 133
	if g.Loc == repositoryNE {
		g.Bonus = 134
	}
	if g.here(ObjRod2) {
		g.Bonus = 135
	}
	g.rspeak(g.Bonus)
	return actionResult{NewLoc: g.Loc, Ended: true}
}
