# Colossal Cave Adventure (1977) - Go Port

## About

A faithful Go port of the 350-point Crowther and Woods version of *Colossal
Cave Adventure*, preserving the original database, message text, numeric
identifiers, puzzles, and scoring rules.

- **Title:** Colossal Cave Adventure (1977) - Go Port
- **Original Year:** 1977
- **Original Language:** FORTRAN IV
- **Original Copyright:** Copyright (c) 1977, Willie Crowther and Don Woods
  (Original Colossal Cave Adventure)
- **Port Copyright:** Copyright (c) 2026, Stefano Peris (Go port)
- **License:** BSD 2-Clause

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Historical Background](#historical-background)
- [Original 1977 Source Code](#original-1977-source-code)
- [Behavioral Fidelity](#behavioral-fidelity)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [How to Play](#how-to-play)
- [Save and Resume](#save-and-resume)
- [Project Architecture](#project-architecture)
- [Testing](#testing)
- [Development Notes](#development-notes)
- [Project Status](#project-status)
- [Contributing](#contributing)
- [Biography](#biography)
- [Acknowledgments](#acknowledgments)
- [License](#license)

## Overview

*Colossal Cave Adventure* is one of the founding works of interactive fiction.
The player explores a vast underground cave, collects treasures, solves puzzles,
avoids dwarves and the pirate, and tries to escape with the maximum score.

This repository ports the complete 350-point release to Go. The port keeps the
original game database intact and implements the rules in Go modules organized
around the same responsibilities as the FORTRAN source.

## Features

- **Faithful 350-point behavior:** messages, room descriptions, object
  descriptions, hints, and scoring text come from the original `advent.dat`.
- **Original identifiers:** rooms and objects keep their 1-based numbers because
  many rules in `advent.for` refer directly to them.
- **Self-contained executable:** the database is embedded with `//go:embed`, so
  no external data file is needed at runtime.
- **Complete game systems:** parser, movement, inventory, object verbs, dwarf and
  pirate AI, lantern battery, progressive hints, cave closing, endgame,
  reincarnation, scoring, and JSON save/resume.
- **Deterministic tests:** randomness and time are injected through `Game`
  fields, allowing repeatable tests with fixed values.
- **Zero external dependencies:** only the Go standard library is used.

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

The `legacy/` folder contains the original Crowther and Woods *Colossal Cave
Adventure* project from 1977 (the 350-point version), preserved for historical
reference. It is the PDP-10 FORTRAN source from which this Go port derives:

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
- A terminal or console for interactive play

## Quick Start

Clone the repository and run the game directly:

```bash
git clone https://github.com/Kernal77/advent.git
cd advent
go run .
```

Or build a standalone executable:

```bash
go build -o advent .
./advent
```

On Windows:

```powershell
go build -o advent.exe .
.\advent.exe
```

To resume a saved game:

```bash
./advent -resume
```

## How to Play

Commands are entered as one or two words. Only the first five letters of each
word are significant, so `NORTHEAST` is read as `NORTH`, while `NE` is a
separate word; `INVENTORY` and `INVEN` are the same command.

### Command Syntax

```text
VERB
VERB OBJECT
```

Examples:

```text
TAKE LAMP
OPEN GRATE
THROW AXE
SAY XYZZY
ATTACK DWARF
```

Uppercase input is conventional but not required.

### Common Commands

| Category | Commands |
| --- | --- |
| Exploration | `LOOK`, `BRIEF`, `FIND`, `HOURS` |
| Inventory | `TAKE`/`CARRY`, `DROP`, `INVENTORY`, `FILL` |
| Mechanisms | `OPEN`/`UNLOCK`, `LOCK`/`CLOSE`, `LIGHT`/`ON`, `EXTINGUISH`/`OFF`, `WAVE` |
| Interaction | `ATTACK`/`KILL`, `POUR`, `EAT`, `DRINK`, `RUB`, `THROW`, `FEED`, `BREAK`, `WAKE`, `READ` |
| Magic | `SAY`, `FEE`, `FIE`, `FOE`, `FOO` |
| Game control | `SCORE`, `HELP`, `INFO`, `QUIT` |

Movement words such as `NORTH`, `SOUTH`, `EAST`, `WEST`, `UP`, `DOWN`, and
`ENTER` are understood, along with the special words and object names defined by
the original database. The game responds with the same messages and puzzle
behavior as the 1977 release.

### Nice to Know

- `LOOK` prints the full description of the current location.
- `INVENTORY` lists the objects you are carrying.
- `SCORE` shows your current score and classification.
- `BRIEF` suppresses repeated long room descriptions.
- `HELP` prints general hints, while `INFO` explains how to end or suspend the
  adventure.
- The parser keeps the full word for error messages even though vocabulary
  matching uses only the first five letters.

## Save and Resume

The resume flag loads `savegame.json` from the current directory:

```bash
./advent -resume
```

A save file is a plain JSON snapshot of the mutable `Game` state. The immutable
database tables are always rebuilt from the embedded `advent.dat`, so saves do
not duplicate the original game data. Persistence is implemented by
`saveGame`/`loadGame` in `scoring_save.go`; the original `SUSPEND`, `PAUSE`, and
`SAVE` vocabulary entries are preserved in the game database.

The save file is written with readable indentation, which makes it convenient
for debugging and inspection.

## Project Architecture

The port is organized into focused files. The database parser and output engine
are the foundation for the gameplay modules:

| File | Responsibility |
| --- | --- |
| `main.go` | Program entry point, command-line flags, embedded database loading, and the interactive turn loop |
| `models.go` | Core data structures, constants, and mutable `Game` state |
| `parser_dat.go` | Parser for all 12 sections of `advent.dat` and initial object setup |
| `io.go` | Output engine: `speak`, `rspeak`, `pspeak`, `mspeak`, and room description selection |
| `command.go` | Input scanner, vocabulary lookup, YES prompt, and command parser |
| `inventory.go` | Object queries and placement helpers (`toting`, `here`, `at`, `carry`, `drop`, `move`, `juggle`, `dstroy`) |
| `travel.go` | Room-to-room movement, conditional exits, `BACK`/`LOOK`/`CAVE`, and special travel rules 301–303 |
| `verbs_objects.go` | Core object and mechanism verbs: `TAKE`, `DROP`, `THROW`, `OPEN`, `LOCK`, `LIGHT`, `EXTINGUISH`, and `WAVE` |
| `verbs_world.go` | Environmental, informational, and magic verbs: `ATTACK`, `POUR`, `EAT`, `DRINK`, `RUB`, `FEED`, `FILL`, `SAY`, `FEE`/`FIE`/`FOE`/`FOO`, `FIND`, `INVENTORY`, `BRIEF`, `READ`, `BREAK`, `WAKE`, `QUIT`, `SCORE`, and `HOURS` |
| `ai.go` | Dwarf and pirate AI: activation, wandering, pursuit, knife combat, theft, and retreat blocking |
| `lamp_hints.go` | Brass lantern lifecycle, darkness pit-fall hazards, and the progressive hint system |
| `endgame.go` | Death and reincarnation, cave-closing countdown, repository setup, and the `BLAST` endgame |
| `scoring_save.go` | Final 350-point scoring, closing bonuses, and JSON save/resume |
| `advent.dat` | Embedded 350-point Crowther and Woods database |
| `advent_test.go` | Consolidated test suite with all game tests and test helpers |
| `dev/` | Development artifacts: exported database JSON and original credits |
| `legacy/` | Original 1977 Crowther and Woods 350-point project (FORTRAN source and data); historical reference only, not used by the build |

The gameplay layers follow the same incremental organization as the original
program: parsing, travel, inventory, object manipulation, environmental verbs,
AI, lamp and hints, endgame, and scoring.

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

The project uses only the Go standard library test framework. All tests are
consolidated in the single file `advent_test.go`, which contains 125 test
functions plus shared helpers.

Run the complete suite:

```bash
go test ./...
```

Useful variants:

```bash
go test -v ./...                 # verbose output
go test -run TestTake ./...      # run matching tests
go test -cover ./...             # coverage summary
go vet ./...                     # static checks
gofmt -l .                       # list unformatted files
```

The suite covers:

- database section counts, room and object descriptions, travel encoding,
  forced-motion rooms, two-sided objects, hints, player classes, and the initial
  treasure count;
- message layout, blank-line handling, silent messages, random and magic
  messages, object property messages, and long/short room-description selection;
- vocabulary parsing, object lists, carrying limits, liquids, darkness, and
  parser feedback;
- conditional exits, `BACK` history, the Plover passage, and troll-bridge rules;
- bird/cage/rod interactions, liquids, the Ming vase and pillow, grate and chain
  locking, the clam and pearl, the lamp, the fissure bridge, and throwing the
  axe or a treasure;
- dwarf activation and movement, knife combat, retreat blocking, and pirate
  theft;
- lantern battery depletion, replacement, darkness pit falls, and hint
  thresholds;
- reincarnation item placement, the `CLOCK1`/`CLOCK2` transitions, repository
  construction, and the three `BLAST` outcomes;
- scoring calculation and save/resume round trips.

## Development Notes

- Room and object numbers intentionally remain 1-based. Do not "normalize" them
  to Go slice indexes unless the corresponding rule is also rewritten.
- Original FORTRAN labels and subroutine names are cited in comments wherever a
  rule is ported. This makes each behavior auditable against
  `legacy/advent.for`.
- Randomness and time are provided through `Game` fields so tests can inject
  deterministic values instead of relying on wall-clock time.
- The embedded database is parsed into typed tables at startup; gameplay code
  reads those tables instead of reparsing text.
- The project has no external dependencies. Keep it that way unless there is a
  compelling reason to add one.

Before submitting changes, run:

```bash
gofmt -w .
go vet ./...
go test ./...
```

## Project Status

- The project builds successfully with Go 1.27.
- `go vet ./...` reports no issues.
- `gofmt -l .` reports no unformatted files.
- All 125 tests pass.
- The core systems of the original 350-point adventure are implemented:
  parsing, travel, inventory, object verbs, world verbs, AI, lamp and hints,
  endgame, scoring, and save/resume.
- The CLI in `main.go` is deliberately small: it delegates parsing, movement,
  actions, and scoring to the same functions exercised by the test suite.

## Contributing

Contributions that improve fidelity to the 1977 FORTRAN source are welcome.

1. Fork the repository.
2. Create a focused branch for your change.
3. Add or update tests in `advent_test.go`.
4. Run `gofmt -w .`, `go vet ./...`, and `go test ./...`.
5. Open a pull request describing the original behavior or FORTRAN label being
   ported.

When changing game behavior, cite the relevant `advent.for` label or the
corresponding `advent.dat` entry in the commit message or pull request.

## Biography

```text
+-----------------------------------------+
|  Author: Stefano Peris                  |
|  Email:  stefanoperis.github@gmail.com  |
|  GitHub: https://github.com/Kernal77    |
+-----------------------------------------+
```

Passionate about computing since 1984, I took my first steps with my very first
computer, a Commodore 64 that my father gave me for Christmas that year. That is
where I started writing my first BASIC listings, copying them from the
specialized magazines of the time and discovering the thrill of bringing a
machine to life line by line. I later moved on to the Commodore Amiga 500 and
then to my first 80386 PC, where I learned QBasic included in MS-DOS and, later
on, Pascal. Around 2002, I began studying the C language (starting with C99) to
experiment with small educational projects and gain a deeper understanding of
how programs and systems truly work.

Over the years, I have broadened my technical background through continuous
study, hands-on experimentation, and research into Unix and Linux systems,
pairing C with the regular use of languages such as Python, Lua, Go, C#, and
JavaScript. I enjoy dedicating my time to game development, retrogaming, and
retrocomputing, exploring open-source libraries and frameworks to recreate
classic atmospheres, mechanics, and sensations using modern tools.

For years, GitHub has been my second home: I pour passion, attention to detail,
and constant dedication into my repositories, sharing experiments, tools, and
projects born from the desire to build and keep learning without ever stopping.
For me, programming remains first and foremost a journey of discovery, where
every project is an opportunity to dive deeper, organize ideas, and leave behind
something useful and well-crafted.

## Acknowledgments

- **Willie Crowther** and **Don Woods** for creating *Colossal Cave Adventure*
  and preserving one of the most influential works in interactive fiction.
- The original 1977 FORTRAN IV source and data files, kept in `legacy/` for
  historical reference and behavioral cross-checking.
- The retrogaming and interactive-fiction communities that continue to study,
  document, and celebrate these early games.

## License

This project is distributed under the **BSD-2-Clause license**. See the
[LICENSE](LICENSE) file for the full text.
