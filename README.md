# Colossal Cave Adventure (1977) — Go Port

- **Title:** Colossal Cave Adventure (1977) — Go Port
- **Original Year:** 1977
- **Original Language:** FORTRAN IV
- **Original Copyright:** Copyright (c) 1977, Willie Crowther and Don Woods (Original Colossal Cave Adventure)
- **Port Copyright:** Copyright (c) 2026, Stefano Peris (Go port)

## Historical Background

*Colossal Cave Adventure* began as a cave-exploration game written by Will
Crowther in the mid-1970s. Don Woods expanded it at Stanford in 1976 and 1977,
adding the scoring system, the fantasy setting, the dwarves and pirate, and many
of the puzzles that became part of the classic adventure-game vocabulary. The
350-point release preserved in this repository is the Crowther and Woods version
written in FORTRAN IV for the PDP-10. The original 1977 source code and data
files are included in the `legacy/` folder for reference, as described below.

This project is a faithful Go port of that release. The original database keeps
its complete message text, room numbers, object numbers, travel table, hints,
and scoring tiers. The Go code preserves the original numeric identifiers rather
than translating them into zero-based indexes, because many rules in
`advent.for` refer directly to room and object numbers.

## Original 1977 Source Code

The `legacy/` folder now contains the original Crowther and Woods Colossal Cave
Adventure project from 1977 (the 350-point version), preserved for historical
reference. It is the PDP-10 FORTRAN source from which this Go port derives, and
it is included in its original form:

| File | Description |
| --- | --- |
| `legacy/advent.for` | Original FORTRAN IV source for the PDP-10 |
| `legacy/advent.dat` | Original 350-point game database |
| `legacy/advent.mic` | Original auxiliary data file |
| `legacy/advent.readme` | Original readme distributed with the source |

These files are kept as documentation of the game's origins and for
cross-checking behavior. They are **not** used by the Go build and are not part
of the executable; the Go port uses its own embedded copy of the database
(`advent.dat` in the repository root).

## Behavioral Fidelity

The port targets 1:1 behavior with the FORTRAN source:

- Messages, room descriptions, object descriptions, and scoring text come from
  the embedded 350-point `advent.dat` database.
- Rooms and objects keep the original 1-based IDs. Room `0` means nowhere and
  object place `-1` means carried.
- Travel conditions and destinations retain the original `M`/`N` encoding.
- Forced-motion rooms, darkness, liquid types, pirate restrictions, hints, and
  the cave-closing sequence follow the `advent.for` labels referenced in the
  source comments.
- The parser evaluates only the first five letters of each input word, while
  retaining the full word for error feedback.
- Randomness and time are injected through `Game` fields so tests can run
  deterministically with fixed values.
- The original FORTRAN labels and subroutine names are cited in comments to make
  each rule auditable against the source.

## Requirements

- **Go 1.27 or newer**
- The Go standard library only; `go.mod` has zero external dependencies
- No runtime data files are required: the game database is embedded in the
  executable

## Build and Run

From the repository root:

```bash
go build -o advent .
./advent
```

To resume a saved game:

```bash
./advent -resume
```

A saved game is stored locally in `savegame.json`. The database itself is always
read from the embedded copy, so a save file contains only mutable game state.

## How to Play

Commands are entered as one or two words. Only the first five letters of each
word are significant, so `NORTHEAST` and `NE` are different words, while
`INVENTORY` and `INVEN` are the same command.

Useful commands include:

| Command | Purpose |
| --- | --- |
| `LOOK` | Print the full description of the current location |
| `INVENTORY` | List the objects you are carrying |
| `SCORE` | Show your current score and classification |
| `SAVE` | Save the current game to `savegame.json` |
| `QUIT` | End the adventure |
| `BRIEF` | Suppress repeated long room descriptions |
| `HELP` | Show general hints |
| `INFO` | Show information about the adventure and available commands |

Movement words such as `NORTH`, `SOUTH`, `EAST`, `WEST`, `UP`, `DOWN`, and
`ENTER` are understood, along with the special words and object names defined by
the original database. The game responds with the same messages and puzzle
behavior as the 1977 release.

## Project Architecture

The port is organized into focused files. The database parser and output engine
are the foundation for the remaining gameplay modules:

| File | Responsibility |
| --- | --- |
| `main.go` | Program entry point, embedded database loading, and startup table summary |
| `models.go` | Core data structures, constants, and mutable `Game` state |
| `parser_dat.go` | Parser for all 12 sections of `advent.dat` and initial object setup |
| `io.go` | Output engine: `speak`, `rspeak`, `pspeak`, `mspeak`, and room description selection |
| `command.go` | Input scanner, vocabulary lookup, YES prompt, and command parser |
| `inventory.go` | Object queries and placement helpers (`toting`, `here`, `at`, `carry`, `drop`, `move`, `juggle`, `dstroy`) |
| `travel.go` | Room-to-room movement, conditional exits, `BACK`/`LOOK`/`CAVE`, and special travel rules 301–303 |
| `verbs_objects.go` | Core object and mechanism verbs: `TAKE`, `DROP`, `THROW`, `OPEN`, `LOCK`, `LIGHT`, `EXTINGUISH`, and `WAVE` |
| `ai.go` | Dwarf and pirate AI: activation, wandering, pursuit, knife combat, theft, and retreat blocking |
| `lamp_hints.go` | Brass lantern lifecycle, darkness pit-fall hazards, and the progressive hint system |
| `endgame.go` | Death and reincarnation, cave-closing countdown, repository setup, and the `BLAST` endgame |
| `advent.dat` | Embedded 350-point Crowther and Woods database |
| `legacy/` | Original 1977 Crowther and Woods 350-point project (FORTRAN source and data); historical reference only, not used by the build |

The remaining gameplay layers follow the same incremental organization: the
`verbs_*.go` files for the remaining action verbs, `ai.go` for dwarves and the
pirate, `lamp_hints.go` for the lamp and hints, `endgame.go` for the closing
sequence, and `scoring_save.go` for scoring and save/resume.

### Self-Contained Binary Design

The original database is embedded at compile time:

```go
//go:embed advent.dat
var adventData []byte
```

`ParseDatabase` reads that byte slice and builds the `Database` tables once at
startup. This keeps the executable self-contained and avoids any dependence on
the working directory or on a separately distributed data file.

## Testing

The project uses only the Go standard library test framework:

```bash
go test ./...
```

Parser tests verify the section counts, room and object descriptions, travel
encoding, forced-motion rooms, two-sided objects, hints, player classes, and the
initial treasure count. Output tests verify message layout, blank-line handling,
silent messages, random and magic messages, object property messages, and the
long/short room-description selection rule. Command and inventory tests cover
vocabulary parsing, object lists, carrying limits, liquids, and darkness.
Travel tests cover conditional exits, `BACK` history, and the special Plover
passage and troll-bridge rules. Object-verb tests cover bird/cage/rod
interactions, liquids, the Ming vase and pillow, grate and chain locking, the
clam and pearl, the lamp, the fissure bridge, and throwing the axe or a
treasure. AI tests cover dwarf activation and movement, knife combat, retreat
blocking, and pirate theft, while lamp-and-hint tests cover battery depletion,
replacement, darkness pit falls, and hint thresholds. Endgame tests cover
reincarnation item placement, the `CLOCK1`/`CLOCK2` transitions, repository
construction, and the three `BLAST` outcomes.

## Biography

- **Author:** Stefano Peris
- **Email:** stefanoperis.github@gmail.com
- **GitHub:** [@Kernal77](https://github.com/Kernal77)

Passionate about computing since 1984, I took my first steps with my very first computer, a Commodore 64 that my father gave me for Christmas that year. That is where I started writing my first BASIC listings, copying them from the specialized magazines of the time and discovering the thrill of bringing a machine to life line by line. I later moved on to the Commodore Amiga 500 and then to my first 80386 PC, where I learned QBasic included in MS-DOS and, later on, Pascal. Around 2002, I began studying the C language (starting with C99) to experiment with small educational projects and gain a deeper understanding of how programs and systems truly work.

Over the years, I have broadened my technical background through continuous study, hands-on experimentation, and research into Unix and Linux systems, pairing C with the regular use of languages such as Python, Lua, Go, C#, and JavaScript. I enjoy dedicating my time to game development, retrogaming, and retrocomputing, exploring open-source libraries and frameworks to recreate classic atmospheres, mechanics, and sensations using modern tools.

For years, GitHub has been my second home: I pour passion, attention to detail, and constant dedication into my repositories, sharing experiments, tools, and projects born from the desire to build and keep learning without ever stopping. For me, programming remains first and foremost a journey of discovery, where every project is an opportunity to dive deeper, organize ideas, and leave behind something useful and well-crafted.

## License

This project is distributed under the **BSD-2-Clause license**. See the [LICENSE](LICENSE) file for the full text.
