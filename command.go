// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file implements the player input half of the original I/O layer and the
// syntactic command analyser. It covers GETIN, YES and VOCAB together with the
// parsing labels 2600-5199 of advent.for: word swapping, special idioms,
// vocabulary classification, motion detection and object disambiguation.
//
// The parser deliberately stops at the point where a motion or action command
// has been recognised. Travel resolution (label 8) and the verb routines are
// implemented by later layers; this file only decides what the player asked
// for and prints the parser's own feedback messages.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// inputWords is the decoded form of one GETIN call. The original packs each
// word into two 5-character fields so that words longer than five letters can
// still be echoed whole in error messages, even though only the first five are
// significant to VOCAB.
type inputWords struct {
	Word1  string // first five characters of the first word
	Word1X string // characters 6-10 of the first word
	Word2  string // first five characters of the second word
	Word2X string // characters 6-10 of the second word
}

// firstFull returns the complete first word, as used by error feedback.
func (w inputWords) firstFull() string {
	return w.Word1 + w.Word1X
}

// secondFull returns the complete second word, as used by SAY and feedback.
func (w inputWords) secondFull() string {
	return w.Word2 + w.Word2X
}

// CommandKind identifies the layer that must execute a parsed command.
type CommandKind int

const (
	// CommandMotion is a motion keyword that the travel engine must resolve.
	CommandMotion CommandKind = iota + 1

	// CommandAction is an action verb with an optional object.
	CommandAction
)

// Command is one accepted player instruction. Motion holds the motion keyword
// K when Kind is CommandMotion. Verb and Object hold the transitive or
// intransitive verb and its object when Kind is CommandAction. Object is zero
// when the player supplied no object, leaving default-object rules to the verb
// routines. FirstWord and SecondWord retain the complete input words for SAY
// and for future error messages.
type Command struct {
	Kind       CommandKind
	Motion     int
	Verb       int
	Object     int
	FirstWord  string
	SecondWord string
}

// inputScanner returns the scanner bound to Game.In, creating it on first use.
// The scanner is kept so that buffered look-ahead is not lost between calls.
func (g *Game) inputScanner() *bufio.Scanner {
	if g.input == nil {
		reader := g.In
		if reader == nil {
			reader = os.Stdin
		}
		g.input = bufio.NewScanner(reader)
	}
	return g.input
}

// getIn reads one command line, normalises it to upper case, and splits it into
// at most two words. Only the first ten characters of each word are retained,
// matching the WORD1/WORD1X/WORD2/WORD2X packing of GETIN. A blank line is
// consumed silently while BLKLIN is set, exactly like the original ACCEPT loop.
//
// Ref: advent.for subroutine GETIN.
func (g *Game) getIn() (inputWords, error) {
	if g.BlankLine {
		fmt.Fprintln(g.outputWriter())
	}

	scanner := g.inputScanner()
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" && g.BlankLine {
			continue
		}
		return splitInputWords(line), nil
	}
	if err := scanner.Err(); err != nil {
		return inputWords{}, err
	}
	return inputWords{}, fmt.Errorf("end of input")
}

// splitInputWords uppercases a line and decodes its first two whitespace-
// separated words into the four fields returned by GETIN.
func splitInputWords(line string) inputWords {
	fields := strings.Fields(strings.ToUpper(line))
	if len(fields) == 0 {
		return inputWords{}
	}

	first := truncateWord(fields[0])
	second := ""
	if len(fields) > 1 {
		second = truncateWord(fields[1])
	}

	return inputWords{
		Word1:  firstFive(first),
		Word1X: remainderAfterFive(first),
		Word2:  firstFive(second),
		Word2X: remainderAfterFive(second),
	}
}

// truncateWord limits a word to the ten characters carried by WORD/WORDX.
func truncateWord(word string) string {
	if len(word) > 10 {
		return word[:10]
	}
	return word
}

// firstFive returns the part of word that VOCAB compares.
func firstFive(word string) string {
	if len(word) > 5 {
		return word[:5]
	}
	return word
}

// remainderAfterFive returns characters 6-10 of word.
func remainderAfterFive(word string) string {
	if len(word) > 5 {
		return word[5:]
	}
	return ""
}

// vocab looks up a word in the section 4 vocabulary. When init is zero or
// positive, only entries whose class equals init are considered, and the
// returned value is the ID inside that class. When init is negative, the raw
// KTAB code is returned. A missing word yields -1.
//
// Ref: advent.for subroutine VOCAB.
func (g *Game) vocab(word string, init int) int {
	if g.DB == nil {
		return -1
	}

	key := firstFive(strings.ToUpper(word))
	for _, entry := range g.DB.Vocabulary {
		if entry.Word != key {
			continue
		}
		if init >= 0 && int(entry.Class()) != init {
			continue
		}
		if init >= 0 {
			return entry.ID()
		}
		return entry.Code
	}
	return -1
}

// yes prints question X, reads a YES/NO answer, and prints Y for yes or Z for
// no. Invalid answers repeat the question after the original prompt.
//
// Ref: advent.for subroutines YES/YESX.
func (g *Game) yes(x, y, z int) (bool, error) {
	for {
		if x != 0 {
			g.rspeak(x)
		}

		words, err := g.getIn()
		if err != nil {
			return false, err
		}

		switch words.Word1 {
		case "Y", "YES":
			if y != 0 {
				g.rspeak(y)
			}
			return true, nil
		case "N", "NO":
			if z != 0 {
				g.rspeak(z)
			}
			return false, nil
		}

		fmt.Fprintln(g.outputWriter())
		fmt.Fprintln(g.outputWriter(), " Please answer the question.")
	}
}

// parseCommand reads and analyses input until a complete motion or action
// command is available. Parser-only outcomes (unknown words, special words,
// object prompts and "I see no ..." feedback) print their message and read the
// next line, preserving the pending verb and object exactly where the original
// returns to label 2600.
//
// Ref: advent.for labels 2600-5199.
func (g *Game) parseCommand() (Command, error) {
	verb := 0
	object := 0

	for {
		words, err := g.getIn()
		if err != nil {
			return Command{}, err
		}

		word1, word1X := words.Word1, words.Word1X
		word2, word2X := words.Word2, words.Word2X
		firstWord := words.firstFull()
		secondWord := words.secondFull()

	analysisLoop:
		for {
			// ENTER STREAM/WATER is a canned response, while ENTER followed
			// by any other word simply re-analyses the second word.
			//
			// Ref: advent.for label 19999.
			reply := 43
			if g.liqLoc(g.Loc) == ObjWater {
				reply = 70
			}
			if word1 == "ENTER" && (word2 == "STREA" || word2 == "WATER") {
				g.rspeak(reply)
				verb, object = 0, 0
				break analysisLoop
			}
			if word1 == "ENTER" && word2 != "" {
				word1, word1X = word2, word2X
				word2, word2X = "", ""
				continue analysisLoop
			}

			// WATER PLANT and OIL DOOR become POUR when the named object is
			// actually present, matching the original idiom.
			//
			// Ref: advent.for label 19999.
			if (word1 == "WATER" || word1 == "OIL") &&
				(word2 == "PLANT" || word2 == "DOOR") {
				if id := g.vocab(word2, int(VocabObject)); id >= 0 && g.at(id) {
					word2, word2X = "POUR", ""
				}
			}

			// Ten WESTs in a row earn a gentle suggestion to use W.
			//
			// Ref: advent.for label 2610.
			if word1 == "WEST" {
				g.IWest++
				if g.IWest == 10 {
					g.rspeak(17)
				}
			}

			code := g.vocab(word1, -1)
			if code < 0 {
				// Ref: advent.for label 3000.
				message := 60
				if g.pct(20) {
					message = 61
				}
				if g.pct(20) {
					message = 13
				}
				g.rspeak(message)
				break analysisLoop
			}

			k := code % 1000
			switch VocabClass(code / 1000) {
			case VocabMotion:
				// Ref: advent.for label 8 - motion dispatch while retaining the
				// pending action verb for the label 50 feedback messages.
				g.Verb = verb
				return Command{
					Kind:       CommandMotion,
					Motion:     k,
					FirstWord:  firstWord,
					SecondWord: secondWord,
				}, nil

			case VocabObject:
				object = k
				if g.Fixed[k] == g.Loc || g.here(k) {
					// The object is present: either use the pending verb or
					// turn the next word into the verb.
					//
					// Ref: advent.for label 5010.
					if word2 != "" {
						word1, word1X = word2, word2X
						word2, word2X = "", ""
						continue analysisLoop
					}
					if verb != 0 {
						g.Verb = verb
						return Command{
							Kind:       CommandAction,
							Verb:       verb,
							Object:     object,
							FirstWord:  firstWord,
							SecondWord: secondWord,
						}, nil
					}
					g.printDynamic("What do you want to do with the ", word1+word1X, "?")
					break analysisLoop
				}

				// The object is not immediately present. Apply the original
				// aliases and special cases before rejecting the word.
				//
				// Ref: advent.for labels 5100-5199.
				if k == ObjGrate {
					switch {
					case g.Loc == LocEndOfRoad || g.Loc == LocValley || g.Loc == LocSlit:
						k = g.vocab("DEPRE", int(VocabMotion))
					case g.Loc > 9 && g.Loc < 15:
						k = g.vocab("ENTRA", int(VocabMotion))
					}
					if k != ObjGrate {
						g.Verb = verb
						return Command{
							Kind:       CommandMotion,
							Motion:     k,
							FirstWord:  firstWord,
							SecondWord: secondWord,
						}, nil
					}
				}

				if k == ObjDwarf {
					for i := 1; i <= DwarfCount; i++ {
						if g.DLoc[i] == g.Loc && g.DFlag >= 2 {
							goto present
						}
					}
				}

				if (g.liq() == k && g.here(ObjBottle)) || k == g.liqLoc(g.Loc) {
					goto present
				}

				if object == ObjPlant && g.at(ObjPlant2) && g.Prop[ObjPlant2] != 0 {
					object = ObjPlant2
					goto present
				}

				if object == ObjKnife && g.KnfLoc == g.Loc {
					g.KnfLoc = -1
					g.rspeak(116)
					verb, object = 0, 0
					break analysisLoop
				}

				if object == ObjRod && g.here(ObjRod2) {
					object = ObjRod2
					goto present
				}

				if (verb == VerbFind || verb == VerbInventory) && word2 == "" {
					goto present
				}

				g.printDynamic("I see no ", word1+word1X, " here.")
				verb, object = 0, 0
				break analysisLoop

			present:
				if word2 != "" {
					word1, word1X = word2, word2X
					word2, word2X = "", ""
					continue analysisLoop
				}
				if verb != 0 {
					g.Verb = verb
					return Command{
						Kind:       CommandAction,
						Verb:       verb,
						Object:     object,
						FirstWord:  firstWord,
						SecondWord: secondWord,
					}, nil
				}
				g.printDynamic("What do you want to do with the ", word1+word1X, "?")
				break analysisLoop

			case VocabAction:
				verb = k
				if word2 != "" && verb != VerbSay {
					// Verb first, object second: re-analyse the second word.
					//
					// Ref: advent.for label 4000 and label 2800.
					word1, word1X = word2, word2X
					word2, word2X = "", ""
					continue analysisLoop
				}
				g.Verb = verb
				return Command{
					Kind:       CommandAction,
					Verb:       verb,
					Object:     object,
					FirstWord:  firstWord,
					SecondWord: secondWord,
				}, nil

			case VocabSpecial:
				// Special words are canned messages in section 6.
				//
				// Ref: advent.for label 2010.
				g.rspeak(k)
				verb, object = 0, 0
				break analysisLoop
			}

			// The switch above always returns, breaks, or continues.
		}
	}
}

// printDynamic writes a parser message that interpolates the player's word.
// These formats in advent.for all begin with a blank line, independently of
// BLKLIN.
//
// Ref: advent.for FORMAT statements 5015 and 5199.
func (g *Game) printDynamic(prefix, word, suffix string) {
	out := g.outputWriter()
	fmt.Fprintln(out)
	fmt.Fprintf(out, " %s%s%s\n", prefix, word, suffix)
}

// pct reports whether an n-percent chance has succeeded.
//
// Ref: advent.for statement function PCT.
func (g *Game) pct(n int) bool {
	if g.Rand == nil {
		return false
	}
	return g.Rand.IntN(100) < n
}
