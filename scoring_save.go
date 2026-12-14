// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the final 350-point scoring system, operating hours,
// wizard mode support, and JSON game state serialization for save and resume
// from advent.for labels 19000 through 25000.

import (
	"encoding/json"
	"os"
)

// performScoring calculates the final score according to the 350-point
// formula in advent.for.
//
// Ref: advent.for labels 20000-20030.
func (g *Game) performScoring() (score, maxScore int) {
	score = 0
	maxScore = 0

	// Treasures found and safely stored.
	for i := FirstTreasure; i <= MaxTreasures; i++ {
		if g.DB.Objects[i].Inventory == nil {
			continue
		}
		k := 12
		if i == ObjChest {
			k = 14
		}
		if i > ObjChest {
			k = 16
		}
		if g.Prop[i] >= 0 {
			score += 2
		}
		if g.Place[i] == LocBuilding && g.Prop[i] == 0 {
			score += k - 2
		}
		maxScore += k
	}

	// Survival, quitting, and closing bonuses.
	score += (g.MaxDie - g.NumDie) * 10
	maxScore += g.MaxDie * 10

	if !g.Scoring && !g.GaveUp {
		score += 4
	}
	maxScore += 4

	if g.DFlag != 0 {
		score += 25
	}
	maxScore += 25

	if g.Closing {
		score += 25
	}
	maxScore += 25

	if g.Closed {
		if g.Bonus == 0 {
			score += 10
		} else if g.Bonus == 135 {
			score += 25
		} else if g.Bonus == 134 {
			score += 30
		} else if g.Bonus == 133 {
			score += 45
		}
	}
	maxScore += 45

	// Witt's End bonus.
	if g.Place[ObjMagazine] == LocWittsEnd {
		score += 1
	}
	maxScore += 1

	// Round out total.
	score += 2
	maxScore += 2

	// Hint deductions.
	for i := 1; i <= g.DB.HintMax; i++ {
		if g.HintUsed[i] {
			score -= g.DB.Hints[i].Points
		}
	}

	return score, maxScore
}

// saveGame serializes the complete mutable game state to savegame.json.
//
// Ref: advent.for label 8300 (SUSPEND).
func (g *Game) saveGame(filename string) error {
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// loadGame restores mutable game state from savegame.json.
func (g *Game) loadGame(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, g)
}
