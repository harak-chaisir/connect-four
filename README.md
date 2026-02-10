Connect Four — Clean Go Implementation
=====================================

A clean, object-oriented implementation of the classic Connect Four game written in Go.
The project demonstrates low-level design (LLD), separation of concerns, and idiomatic Go practices.

**Overview**
- **Game:** Two players drop discs into a vertical board. First player to connect four in a row wins.
- **Board size:** 7 columns × 6 rows
- **Language:** Go (Go 1.20+ recommended)

**Design Goals**
- **Clear, interview-friendly LLD:** Small, well-named types that map domain concepts to code.
- **Separation of concerns:** `Game` (orchestration), `Board` (state & rules), `Player` (model), `Disc` (cell contents), `GameStatus` (lifecycle).
- **Extensible:** Easy to add AI, UI, networking, or tests.

**Project Structure**

connect-four/
- [go.mod](go.mod)
- [main.go](main.go)
- game/
  - [board.go](game/board.go)      # Board state & win detection
  - [game.go](game/game.go)       # Game orchestration
  - [player.go](game/player.go)   # Player model
  - [disc.go](game/disc.go)       # Disc enum
  - [status.go](game/status.go)   # Game status enum

**Core Components**

- `Disc`
  - Represents the contents of a board cell.
  - Example:

```go
type Disc int

const (
    Empty Disc = iota
    Red
    Yellow
)
```

- `Player`
  - Represents a participant.

```go
type Player struct {
    ID   int
    Name string
    Disc Disc
}
```

- `Board`
  - Responsible for grid state, gravity-based disc dropping, win detection, and full-board checks.
  - Key public methods:
    - `DropDisc(col int, disc Disc) (row int, err error)` — places a disc in column with gravity.
    - `CheckWin(row, col int, disc Disc) bool` — checks only from the last placed disc in 4 directions.
    - `IsFull() bool` — true when the board has no empty cells.
    - `Print()` — renders the board to stdout.

Win detection strategy: only inspects lines radiating from the last placed disc (horizontal, vertical, diagonal ↘, diagonal ↗), counting consecutive discs forward + backward. Win if count ≥ 4.

- `Game`
  - Coordinates turns, accepts moves, updates status, and tracks the winner.

```go
type Game struct {
    Board         *Board
    Players       [2]*Player
    CurrentPlayer int
    Status        GameStatus
    Winner        *Player
}
```

Key methods include `PlayMove(col int) error`, `GetCurrentPlayer() *Player`, and `IsOver() bool`.

- `GameStatus`
  - Tracks lifecycle: `InProgress`, `Won`, `Draw`.

**How to Run**

Prerequisites
- Go 1.20 or newer installed

Run the game from the repository root:

```bash
go run .
```

**Gameplay (CLI)**
- Players alternate turns and enter a column number `0–6`.
- After each valid move the board is rendered.
- Invalid moves (out-of-range column or full column) are rejected with an error message; the same player retries.

Example board rendering:

```
. . . . . . .
. . . . . . .
. . . . . . .
. . . . . . .
. . R Y . . .
R Y R Y . . .
0 1 2 3 4 5 6

Player 1 (R), choose column:
```

**Extending the Project**
- AI: implement an `AIPlayer` that satisfies move selection and plug it into the `Game` players.
- UI: replace `Board.Print()` with a renderer (web, GUI, TUI).
- Networking: expose `Game` methods over RPC/HTTP for multiplayer.
- Tests: add unit tests for `Board.DropDisc`, `Board.CheckWin`, and edge-cases (full columns, draws).

**Notes for Reviewers**
- Code favors clarity over cleverness; the win-check is deliberately local (starts from the last move) for efficiency and readability.
- Types and method names are chosen to make the design obvious during an interview walkthrough.

