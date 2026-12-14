// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

import (
	"flag"
	"fmt"
	"log"
)

const expectedInitialTally = 15
const saveFile = "savegame.json"

func main() {
	resumeFlag := flag.Bool("resume", false, "Resume a saved game from savegame.json")
	flag.Parse()

	db, err := ParseEmbeddedDatabase()
	if err != nil {
		log.Fatalf("adventure: %v", err)
	}

	game := NewGame(db)
	game.InitObjects()

	if *resumeFlag {
		if err := game.loadGame(saveFile); err != nil {
			log.Fatalf("adventure: failed to resume game: %v", err)
		}
		fmt.Println(" Resumed saved game.")
	} else {
		fmt.Println(" Initializing...")
		game.Loc = LocEndOfRoad
	}

	if game.Tally != expectedInitialTally && !*resumeFlag {
		log.Fatalf("adventure: initial treasure count = %d, want %d", game.Tally, expectedInitialTally)
	}

	// Main game turn loop skeleton
	game.describeLocation()
	for {
		cmd, err := game.parseCommand()
		if err != nil {
			break
		}
		if cmd.Kind == CommandMotion {
			res := game.motion(cmd.Motion)
			if res.Moved {
				game.Loc = res.NewLoc
				game.describeLocation()
			}
		} else {
			res := game.performAction(cmd.Verb, cmd.Object, cmd.FirstWord, cmd.SecondWord)
			if res.Ended {
				score, maxScore := game.performScoring()
				fmt.Printf("\n You scored %d out of a possible %d, using %d turns.\n", score, maxScore, game.Turns)
				break
			}
		}
	}
}
