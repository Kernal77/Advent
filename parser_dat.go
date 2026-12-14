// Author: Stefano Peris
// Email: stefanoperis.github@gmail.com
// GitHub: @Kernal77
//
// Original Creators: Willie Crowther and Don Woods (Colossal Cave Adventure, 1977)

package main

// This file parses the 12-section advent.dat database. It mirrors the
// database-reading code in advent.for labels 1000 through 1300 and then
// performs the small amount of derived setup needed before play: initial
// object placement, PROP initialization, and the initial treasure count.

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

// adventData is the original Crowther and Woods 350-point database. It is
// embedded so the compiled game is self-contained.
//
//go:embed advent.dat
var adventData []byte

// dataRecord is one non-marker line from advent.dat together with its
// 1-based source line number, which is used in parse errors.
type dataRecord struct {
	line int
	text string
}

// messageGroup is a run of consecutive lines sharing the same numeric ID.
type messageGroup struct {
	id    int
	lines Message
}

// ParseEmbeddedDatabase parses the advent.dat copy embedded in the executable.
func ParseEmbeddedDatabase() (*Database, error) {
	return ParseDatabase(adventData)
}

// ParseDatabase parses the complete 12-section adventure database.
//
// Ref: advent.for labels 1000-1300. Sections are read in the same order as the
// original: room descriptions, travel, vocabulary, object descriptions,
// random messages, object locations, action defaults, conditions, classes,
// hints, and magic messages.
func ParseDatabase(data []byte) (*Database, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("advent.dat is empty")
	}

	sections, err := splitSections(data)
	if err != nil {
		return nil, err
	}
	for section := 1; section <= 12; section++ {
		if len(sections[section]) == 0 {
			return nil, fmt.Errorf("advent.dat: section %d is missing or empty", section)
		}
	}

	db := newDatabase()
	db.MessageWords = countMessageWords(sections)
	if db.MessageWords > MaxMessageWords {
		return nil, fmt.Errorf("advent.dat: %d message words exceed the limit of %d", db.MessageWords, MaxMessageWords)
	}
	for section := 1; section <= 12; section++ {
		db.SectionCounts[section] = len(sections[section])
	}

	if err := parseLongDescriptions(sections[1], db); err != nil {
		return nil, err
	}
	if err := parseShortDescriptions(sections[2], db); err != nil {
		return nil, err
	}
	if err := parseTravel(sections[3], db); err != nil {
		return nil, err
	}
	if err := parseVocabulary(sections[4], db); err != nil {
		return nil, err
	}
	if err := parseObjectDescriptions(sections[5], db); err != nil {
		return nil, err
	}
	if err := parseRandomMessages(sections[6], db); err != nil {
		return nil, err
	}
	if err := parseObjectLocations(sections[7], db); err != nil {
		return nil, err
	}
	if err := parseActionDefaults(sections[8], db); err != nil {
		return nil, err
	}
	if err := parseConditions(sections[9], db); err != nil {
		return nil, err
	}
	applyForcedMotion(db)
	if err := parseClasses(sections[10], db); err != nil {
		return nil, err
	}
	if err := parseHints(sections[11], db); err != nil {
		return nil, err
	}
	if err := parseMagicMessages(sections[12], db); err != nil {
		return nil, err
	}

	return db, nil
}

// InitObjects initializes the mutable object state from the parsed database.
// It rebuilds the room object lists in the same order as the setup loop in
// advent.for, copies PLAC/FIXD into PLACE/FIXED, marks unseen treasures with
// PROP = -1, and computes TALLY.
//
// Ref: advent.for labels 1100-1200.
func (g *Game) InitObjects() {
	if g.DB == nil {
		return
	}

	g.Tally = 0
	g.Tally2 = 0
	g.Holding = 0
	for room := range g.RoomObjects {
		g.RoomObjects[room] = nil
	}
	for obj := 0; obj <= MaxObjects; obj++ {
		g.Place[obj] = 0
		g.Fixed[obj] = 0
		g.Prop[obj] = 0
	}

	// Ref: advent.for labels 1103-1106. The loop runs backwards and DROP
	// prefixes each object, so the final room order is ascending. Two-sided
	// objects are dropped first: the fixed side is prefixed before the primary
	// side, leaving the primary side at the head of the list.
	for i := 1; i <= MaxObjects; i++ {
		obj := MaxObjects + 1 - i
		data := &g.DB.Objects[obj]
		if data.InitialFixed <= 0 {
			continue
		}
		g.drop(obj+MaxObjects, data.InitialFixed)
		g.drop(obj, data.InitialPlace)
	}

	// Ref: advent.for label 1107.
	for i := 1; i <= MaxObjects; i++ {
		obj := MaxObjects + 1 - i
		data := &g.DB.Objects[obj]
		g.Fixed[obj] = data.InitialFixed
		if data.InitialPlace != 0 && data.InitialFixed <= 0 {
			g.drop(obj, data.InitialPlace)
		}
	}

	// Ref: advent.for label 1200 - treasures are initially unseen.
	for obj := FirstTreasure; obj <= MaxTreasures; obj++ {
		if len(g.DB.Objects[obj].Inventory) > 0 {
			g.Prop[obj] = -1
			g.Tally++
		}
	}
}

// newDatabase allocates a Database with the same 1-based tables as the
// original. Element 0 of Travel, RandomMessages, MagicMessages, and Classes is
// a sentinel so the source's 1-based indices remain valid.
func newDatabase() *Database {
	db := &Database{
		Travel:         make([]TravelEntry, 1),
		Vocabulary:     make([]VocabEntry, 0, MaxVocabulary),
		RandomMessages: make([]Message, MaxRandomMessages+1),
		MagicMessages:  make([]Message, MaxMagicMessages+1),
		Classes:        make([]PlayerClass, 1),
	}
	for room := 1; room <= MaxRooms; room++ {
		db.Locations[room].Number = room
	}
	for obj := 1; obj <= MaxObjects; obj++ {
		db.Objects[obj].Number = obj
	}
	return db
}

// splitSections reads the database into per-section record lists. Section
// marker lines contain only the section number. A record whose first field is
// -1 terminates the current section; section 0 ends the file.
func splitSections(data []byte) ([][]dataRecord, error) {
	sections := make([][]dataRecord, 13)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	current := -1
	ended := false
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSuffix(scanner.Text(), "\r")
		trimmed := strings.TrimSpace(line)

		if !strings.ContainsRune(line, '\t') {
			if number, err := strconv.Atoi(trimmed); err == nil && number >= 0 && number <= 12 {
				if number == 0 {
					break
				}
				current = number
				ended = false
				continue
			}
		}
		if current <= 0 || ended {
			continue
		}

		first := line
		if tab := strings.IndexByte(line, '\t'); tab >= 0 {
			first = line[:tab]
		}
		if strings.TrimSpace(first) == "-1" {
			ended = true
			continue
		}
		sections[current] = append(sections[current], dataRecord{line: lineNumber, text: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read advent.dat: %w", err)
	}
	return sections, nil
}

// splitRecord parses the numeric field before the first tab.
func splitRecord(record dataRecord) (int, string, error) {
	tab := strings.IndexByte(record.text, '\t')
	if tab < 0 {
		return 0, "", fmt.Errorf("line %d: expected a tab after the numeric field", record.line)
	}
	field := strings.TrimSpace(record.text[:tab])
	number, err := strconv.Atoi(field)
	if err != nil {
		return 0, "", fmt.Errorf("line %d: invalid number %q", record.line, field)
	}
	return number, record.text[tab+1:], nil
}

// groupMessages joins consecutive lines that share the same numeric ID.
func groupMessages(records []dataRecord) ([]messageGroup, error) {
	groups := make([]messageGroup, 0, len(records))
	for _, record := range records {
		id, text, err := splitRecord(record)
		if err != nil {
			return nil, err
		}
		if len(groups) == 0 || groups[len(groups)-1].id != id {
			groups = append(groups, messageGroup{id: id})
		}
		group := &groups[len(groups)-1]
		group.lines = append(group.lines, text)
	}
	return groups, nil
}

// parseLongDescriptions reads section 1 into LTEXT.
func parseLongDescriptions(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 1: %w", err)
	}
	for _, group := range groups {
		if group.id < 1 || group.id > MaxRooms {
			return fmt.Errorf("section 1: room %d is out of range", group.id)
		}
		db.Locations[group.id].LongDescription = group.lines
	}
	return nil
}

// parseShortDescriptions reads section 2 into STEXT.
func parseShortDescriptions(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 2: %w", err)
	}
	for _, group := range groups {
		if group.id < 1 || group.id > MaxRooms {
			return fmt.Errorf("section 2: room %d is out of range", group.id)
		}
		db.Locations[group.id].ShortDescription = group.lines
	}
	return nil
}

// parseTravel reads section 3 into the decoded travel table.
func parseTravel(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Fields(record.text)
		if len(fields) < 2 {
			return fmt.Errorf("section 3 line %d: expected a source room and destination", record.line)
		}

		room, err := strconv.Atoi(fields[0])
		if err != nil {
			return fmt.Errorf("section 3 line %d: invalid source room %q", record.line, fields[0])
		}
		if room == 0 {
			// Ref: advent.for label 1030 - skip the FORTRAN record-boundary kludge.
			continue
		}
		if room < 1 || room > MaxRooms {
			return fmt.Errorf("section 3 line %d: source room %d is out of range", record.line, room)
		}

		packed, err := strconv.Atoi(fields[1])
		if err != nil {
			return fmt.Errorf("section 3 line %d: invalid destination %q", record.line, fields[1])
		}
		if db.Locations[room].TravelStart == 0 {
			db.Locations[room].TravelStart = len(db.Travel)
		}

		for _, field := range fields[2:] {
			verb, err := strconv.Atoi(field)
			if err != nil {
				return fmt.Errorf("section 3 line %d: invalid motion keyword %q", record.line, field)
			}
			if verb == 0 {
				break
			}
			if len(db.Travel) >= MaxTravel {
				return fmt.Errorf("section 3: travel table exceeds %d entries", MaxTravel-1)
			}
			db.Travel = append(db.Travel, TravelEntry{
				From:        room,
				Verb:        verb,
				Condition:   packed / 1000,
				Destination: packed % 1000,
			})
		}
	}
	return nil
}

// parseVocabulary reads section 4 into KTAB/ATAB.
func parseVocabulary(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Split(record.text, "\t")
		if len(fields) < 2 {
			return fmt.Errorf("section 4 line %d: expected a code and a word", record.line)
		}

		code, err := strconv.Atoi(strings.TrimSpace(fields[0]))
		if err != nil {
			return fmt.Errorf("section 4 line %d: invalid vocabulary code %q", record.line, fields[0])
		}
		if code == 0 {
			// Ref: advent.for label 1043 - skip the FORTRAN blank-line kludge.
			continue
		}
		class := code / 1000
		if class < 0 || class > 3 {
			return fmt.Errorf("section 4 line %d: vocabulary class %d is out of range", record.line, class)
		}

		word := strings.TrimSpace(fields[1])
		if word == "" {
			return fmt.Errorf("section 4 line %d: empty vocabulary word", record.line)
		}
		if len(word) > 5 {
			word = word[:5]
		}
		if len(db.Vocabulary) >= MaxVocabulary {
			return fmt.Errorf("section 4: vocabulary table exceeds %d words", MaxVocabulary)
		}
		db.Vocabulary = append(db.Vocabulary, VocabEntry{Word: word, Code: code})
	}
	return nil
}

// parseObjectDescriptions reads section 5 into PTEXT. Inventory messages use
// object IDs 1 through 99; state descriptions use 0, 100, 200, ... and belong
// to the preceding object. This mirrors the pointer chain built by advent.for.
func parseObjectDescriptions(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 5: %w", err)
	}

	current := 0
	for _, group := range groups {
		switch {
		case group.id >= 1 && group.id <= MaxObjects && group.id%100 != 0:
			current = group.id
			db.Objects[group.id].Inventory = group.lines
		case group.id >= 0 && group.id%100 == 0:
			if current == 0 {
				return fmt.Errorf("section 5: state description %d has no preceding object", group.id)
			}
			state := group.id / 100
			object := &db.Objects[current]
			for len(object.States) <= state {
				object.States = append(object.States, nil)
			}
			object.States[state] = group.lines
		default:
			return fmt.Errorf("section 5: invalid object or state number %d", group.id)
		}
	}
	return nil
}

// parseRandomMessages reads section 6 into RTEXT.
func parseRandomMessages(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 6: %w", err)
	}
	for _, group := range groups {
		if group.id < 1 || group.id > MaxRandomMessages {
			return fmt.Errorf("section 6: message %d is out of range", group.id)
		}
		db.RandomMessages[group.id] = group.lines
	}
	return nil
}

// parseObjectLocations reads section 7 into PLAC/FIXD.
func parseObjectLocations(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Fields(record.text)
		if len(fields) < 2 {
			return fmt.Errorf("section 7 line %d: expected an object and its location", record.line)
		}

		object, err := strconv.Atoi(fields[0])
		if err != nil {
			return fmt.Errorf("section 7 line %d: invalid object %q", record.line, fields[0])
		}
		if object < 1 || object > MaxObjects {
			return fmt.Errorf("section 7 line %d: object %d is out of range", record.line, object)
		}

		place, err := strconv.Atoi(fields[1])
		if err != nil {
			return fmt.Errorf("section 7 line %d: invalid initial location %q", record.line, fields[1])
		}
		if place < 0 || place > MaxRooms {
			return fmt.Errorf("section 7 line %d: initial location %d is out of range", record.line, place)
		}

		fixed := 0
		if len(fields) >= 3 {
			fixed, err = strconv.Atoi(fields[2])
			if err != nil {
				return fmt.Errorf("section 7 line %d: invalid fixed location %q", record.line, fields[2])
			}
			if fixed < -1 || fixed > MaxRooms {
				return fmt.Errorf("section 7 line %d: fixed location %d is out of range", record.line, fixed)
			}
		}

		db.Objects[object].InitialPlace = place
		db.Objects[object].InitialFixed = fixed
	}
	return nil
}

// parseActionDefaults reads section 8 into ACTSPK.
func parseActionDefaults(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Fields(record.text)
		if len(fields) < 2 {
			return fmt.Errorf("section 8 line %d: expected a verb and a message number", record.line)
		}

		verb, err := strconv.Atoi(fields[0])
		if err != nil {
			return fmt.Errorf("section 8 line %d: invalid action verb %q", record.line, fields[0])
		}
		if verb < 1 || verb > MaxActionVerbs {
			return fmt.Errorf("section 8 line %d: action verb %d is out of range", record.line, verb)
		}

		message, err := strconv.Atoi(fields[1])
		if err != nil {
			return fmt.Errorf("section 8 line %d: invalid message number %q", record.line, fields[1])
		}
		if message < 0 || message > MaxRandomMessages {
			return fmt.Errorf("section 8 line %d: message %d is out of range", record.line, message)
		}
		db.ActionDefaults[verb] = message
	}
	return nil
}

// parseConditions reads section 9 into COND. Bit N is set in every listed
// room; the source permits multiple lines for the same bit with different
// rooms.
func parseConditions(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Fields(record.text)
		if len(fields) < 1 {
			return fmt.Errorf("section 9 line %d: expected a bit number", record.line)
		}

		bit, err := strconv.Atoi(fields[0])
		if err != nil {
			return fmt.Errorf("section 9 line %d: invalid bit number %q", record.line, fields[0])
		}
		if bit < 0 || bit > 19 {
			return fmt.Errorf("section 9 line %d: bit %d is out of range", record.line, bit)
		}
		mask := 1 << uint(bit)

		for _, field := range fields[1:] {
			room, err := strconv.Atoi(field)
			if err != nil {
				return fmt.Errorf("section 9 line %d: invalid room %q", record.line, field)
			}
			if room == 0 {
				break
			}
			if room < 1 || room > MaxRooms {
				return fmt.Errorf("section 9 line %d: room %d is out of range", record.line, room)
			}
			if db.Locations[room].Conditions&mask != 0 {
				return fmt.Errorf("section 9 line %d: bit %d is set twice for room %d", record.line, bit, room)
			}
			db.Locations[room].Conditions |= mask
		}
	}
	return nil
}

// applyForcedMotion marks rooms that move the player without asking for a
// command. The original checks whether the first travel entry's motion keyword
// is 1 and replaces every condition bit with the value 2.
//
// Ref: advent.for label 1102 - FORCED(LOC) = COND(LOC) == 2.
func applyForcedMotion(db *Database) {
	for room := 1; room <= MaxRooms; room++ {
		location := &db.Locations[room]
		if len(location.LongDescription) == 0 || location.TravelStart == 0 {
			continue
		}
		if db.Travel[location.TravelStart].Verb == 1 {
			location.Conditions = 2
		}
	}
}

// parseClasses reads section 10 into CTEXT/CVAL.
func parseClasses(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 10: %w", err)
	}
	for _, group := range groups {
		if len(db.Classes)-1 >= MaxClasses {
			return fmt.Errorf("section 10: more than %d player classes", MaxClasses)
		}
		db.Classes = append(db.Classes, PlayerClass{Threshold: group.id, Message: group.lines})
	}
	return nil
}

// parseHints reads section 11 into HINTS and records HNTMAX.
func parseHints(records []dataRecord, db *Database) error {
	for _, record := range records {
		fields := strings.Fields(record.text)
		if len(fields) < 5 {
			return fmt.Errorf("section 11 line %d: expected five hint fields", record.line)
		}

		values := make([]int, 5)
		for i := 0; i < 5; i++ {
			value, err := strconv.Atoi(fields[i])
			if err != nil {
				return fmt.Errorf("section 11 line %d: invalid field %q", record.line, fields[i])
			}
			values[i] = value
		}

		number := values[0]
		if number == 0 {
			// Ref: advent.for label 1081 - hint 0 is a skip marker.
			continue
		}
		if number < 1 || number > MaxHints {
			return fmt.Errorf("section 11 line %d: hint %d is out of range", record.line, number)
		}
		if values[3] < 0 || values[3] > MaxRandomMessages || values[4] < 0 || values[4] > MaxRandomMessages {
			return fmt.Errorf("section 11 line %d: hint message number is out of range", record.line)
		}

		db.Hints[number] = Hint{
			Number:        number,
			TurnThreshold: values[1],
			Points:        values[2],
			Question:      values[3],
			Answer:        values[4],
		}
		if number > db.HintMax {
			db.HintMax = number
		}
	}
	return nil
}

// parseMagicMessages reads section 12 into MTEXT.
func parseMagicMessages(records []dataRecord, db *Database) error {
	groups, err := groupMessages(records)
	if err != nil {
		return fmt.Errorf("section 12: %w", err)
	}
	for _, group := range groups {
		if group.id < 1 || group.id > MaxMagicMessages {
			return fmt.Errorf("section 12: message %d is out of range", group.id)
		}
		db.MagicMessages[group.id] = group.lines
	}
	return nil
}

// countMessageWords reproduces LINUSE: one pointer word plus one word per five
// characters of text for every message line. This is the figure printed by
// advent.for label 1999.
func countMessageWords(sections [][]dataRecord) int {
	words := 1
	for _, section := range []int{1, 2, 5, 6, 10, 12} {
		for _, record := range sections[section] {
			text := ""
			if tab := strings.IndexByte(record.text, '\t'); tab >= 0 {
				text = record.text[tab+1:]
			}
			words += 1 + (len(text)+4)/5
		}
	}
	return words
}
