// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the text output half of the original I/O layer. The
// FORTRAN source stores messages in the packed LINES table and prints them
// through SPEAK, PSPEAK, RSPEAK, and MSPEAK. This port keeps each logical
// message as a Go slice of text lines, so the same routines become small,
// direct operations over Database and Game.

import (
	"fmt"
	"io"
	"os"
)

const (
	// defaultAbbNum is ABBNUM's initial value. The first visit to a room and
	// every fifth visit print the full description.
	//
	// Ref: advent.for label 1996 - ABBNUM=5.
	defaultAbbNum = 5

	// speakLineWidth is the 14A5 output width used by SPEAK's FORMAT 2.
	speakLineWidth = 70

	// silentMarker is the marker stored as the first word of messages that
	// must produce no output at all.
	silentMarker = ">$<"
)

// outputWriter returns the injected output destination, defaulting to stdout
// when a Game was not built through NewGame.
func (g *Game) outputWriter() io.Writer {
	if g.Out != nil {
		return g.Out
	}
	return os.Stdout
}

// speak prints one complete message. It reproduces SPEAK from advent.for:
// empty messages do nothing, a first line of >$< suppresses the whole block,
// and BLKLIN controls the blank line printed before the message.
//
// The original TYPE 2 format prints a leading blank and fourteen five-character
// words. Trailing padding to 70 columns is omitted here because it has no
// visible effect; lines longer than the 14A5 limit are truncated.
//
// Ref: advent.for subroutine SPEAK.
func (g *Game) speak(message Message) {
	if len(message) == 0 || isSilentMessage(message) {
		return
	}

	out := g.outputWriter()
	if g.BlankLine {
		fmt.Fprintln(out)
	}
	for _, line := range message {
		if len(line) > speakLineWidth {
			line = line[:speakLineWidth]
		}
		fmt.Fprintf(out, " %s\n", line)
	}
}

// rspeak prints the section 6 message with the given index. Index 0 is the
// sentinel used by the original for "no message".
//
// Ref: advent.for subroutine RSPEAK.
func (g *Game) rspeak(index int) {
	if g.DB == nil || index <= 0 || index >= len(g.DB.RandomMessages) {
		return
	}
	g.speak(g.DB.RandomMessages[index])
}

// mspeak prints the section 12 message with the given index. Index 0 is the
// sentinel used by the original for "no message".
//
// Ref: advent.for subroutine MSPEAK.
func (g *Game) mspeak(index int) {
	if g.DB == nil || index <= 0 || index >= len(g.DB.MagicMessages) {
		return
	}
	g.speak(g.DB.MagicMessages[index])
}

// pspeak prints an object message selected by skip. A negative skip prints the
// inventory description; skip N prints the description for property value N.
// The inventory message is the first message of an object's block and the
// property descriptions follow it consecutively.
//
// Ref: advent.for subroutine PSPEAK; the source notes that the inventory+N+1
// message is the PROP=N message.
func (g *Game) pspeak(object, skip int) {
	if g.DB == nil || object < 1 || object > MaxObjects {
		return
	}

	item := &g.DB.Objects[object]
	if skip < 0 {
		g.speak(item.Inventory)
		return
	}
	if skip < len(item.States) {
		g.speak(item.States[skip])
	}
}

// isSilentMessage reports whether the first five-character word of a message is
// the >$< marker. SPEAK tests only the first line's first word, so a comment
// after the marker (for example ">$<  (CHASED AWAY)") remains silent.
func isSilentMessage(message Message) bool {
	if len(message) == 0 {
		return false
	}
	first := message[0]
	if len(first) < len(silentMarker) || first[:len(silentMarker)] != silentMarker {
		return false
	}
	if len(first) == len(silentMarker) {
		return true
	}
	return first[len(silentMarker)] == ' '
}

// locationDescription selects the long or short description for a room using
// the same rule as the original: print the long form when the room has no short
// form or when ABB[loc] is a multiple of ABBNUM. LOOK resets ABB[loc] to zero,
// which forces the long form on the next description; BRIEF sets ABBNUM to a
// very large value so only the first visit is long.
//
// Ref: advent.for label 2000.
func (g *Game) locationDescription(loc int) Message {
	if g.DB == nil || loc < 1 || loc > MaxRooms {
		return nil
	}

	short := g.DB.Locations[loc].ShortDescription
	modulus := g.AbbNum
	if modulus <= 0 {
		modulus = defaultAbbNum
	}
	if len(short) == 0 || g.Abbrev[loc]%modulus == 0 {
		return g.DB.Locations[loc].LongDescription
	}
	return short
}

// describeLocation prints the current room's selected description and counts
// the visit in ABB. The original increments ABB after printing when the room is
// lit; darkness is layered on top of this helper by the main turn loop.
//
// Ref: advent.for label 2000.
func (g *Game) describeLocation() {
	loc := g.Loc
	if loc < 1 || loc > MaxRooms {
		return
	}
	g.speak(g.locationDescription(loc))
	g.Abbrev[loc]++
}
