// Command adventure is a self-contained Go port of the 1977 Colossal Cave
// Adventure by Willie Crowther and Don Woods (350-point release).
//
// The executable is assembled incrementally by the porting workflow. At this
// stage it loads and validates the embedded database and prints the table
// summary from advent.for label 1999.
package main

import (
	"fmt"
	"log"
)

// expectedInitialTally is the number of treasures with a PTEXT description in
// the 350-point database. Ref: advent.for label 1200.
const expectedInitialTally = 15

func main() {
	fmt.Println(" Initializing...")

	db, err := ParseEmbeddedDatabase()
	if err != nil {
		log.Fatalf("adventure: %v", err)
	}
	printTableSummary(db)

	game := NewGame(db)
	game.InitObjects()
	if game.Tally != expectedInitialTally {
		log.Fatalf("adventure: initial treasure count = %d, want %d", game.Tally, expectedInitialTally)
	}
	fmt.Printf(" Initial treasure count: %d\n", game.Tally)
}

// printTableSummary reports the same table usage figures as advent.for label
// 1999, with the same layout and six-column integer widths.
func printTableSummary(db *Database) {
	fmt.Println(" Table space used:")
	fmt.Printf(" %6d OF %6d words of messages\n", db.MessageWords, MaxMessageWords)
	fmt.Printf(" %6d OF %6d travel options\n", len(db.Travel), MaxTravel)
	fmt.Printf(" %6d OF %6d vocabulary words\n", len(db.Vocabulary)+1, MaxVocabulary)
	fmt.Printf(" %6d OF %6d locations\n", highestLocation(db), MaxRooms)
	fmt.Printf(" %6d OF %6d objects\n", objectDescriptionCount(db), MaxObjects)
	fmt.Printf(" %6d OF %6d action verbs\n", highestActionVerb(db), MaxActionVerbs)
	fmt.Printf(" %6d OF %6d RTEXT messages\n", highestRandomMessage(db), MaxRandomMessages)
	fmt.Printf(" %6d OF %6d CLASS messages\n", len(db.Classes), MaxClasses)
	fmt.Printf(" %6d OF %6d hints\n", db.HintMax, MaxHints)
	fmt.Printf(" %6d OF %6d MAGIC messages\n", highestMagicMessage(db), MaxMagicMessages)
}

// highestLocation returns the largest room number with a long description,
// matching the backwards scan at advent.for label 1998.
func highestLocation(db *Database) int {
	for room := MaxRooms; room >= 1; room-- {
		if len(db.Locations[room].LongDescription) > 0 {
			return room
		}
	}
	return 0
}

// objectDescriptionCount returns how many objects have an inventory message,
// matching the PTEXT scan at advent.for label 1997.
func objectDescriptionCount(db *Database) int {
	count := 0
	for object := 1; object <= MaxObjects; object++ {
		if len(db.Objects[object].Inventory) > 0 {
			count++
		}
	}
	return count
}

// highestActionVerb returns the largest action verb number in the vocabulary,
// matching the KTAB scan at advent.for label 1995.
func highestActionVerb(db *Database) int {
	highest := 0
	for _, entry := range db.Vocabulary {
		if entry.Class() == VocabAction && entry.ID() > highest {
			highest = entry.ID()
		}
	}
	return highest
}

// highestRandomMessage returns the largest non-empty RTEXT index.
func highestRandomMessage(db *Database) int {
	for message := MaxRandomMessages; message >= 1; message-- {
		if len(db.RandomMessages[message]) > 0 {
			return message
		}
	}
	return 0
}

// highestMagicMessage returns the largest non-empty MTEXT index.
func highestMagicMessage(db *Database) int {
	for message := MaxMagicMessages; message >= 1; message-- {
		if len(db.MagicMessages[message]) > 0 {
			return message
		}
	}
	return 0
}
