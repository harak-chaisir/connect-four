package game

import "errors"

type Game struct {
	Board         *Board
	Players       [2]Player
	CurrentPlayer int
	Status        GameStatus
	Winner        *Player
}

func NewGame(player1, player2 *Player) *Game {
	board := NewBoard(6, 7) // Standard Connect Four dimensions
	return &Game{
		Board:         board,
		Players:       [2]Player{*player1, *player2},
		CurrentPlayer: 0,
		Status:        InProgress,
	}
}

func (g *Game) GetCurrentPlayer() *Player {
	return &g.Players[g.CurrentPlayer]
}

func (g *Game) switchTurn() {
	g.CurrentPlayer = 1 - g.CurrentPlayer
}

// Play move
func (g *Game) PlayMove(col int) error {
	if g.Status != InProgress {
		return errors.New("game is already over")
	}

	player := g.GetCurrentPlayer()
	row, err := g.Board.DropDisc(col, player.Disc)
	if err != nil {
		return err
	}
	//Check for win
	if g.Board.CheckWin(row, col, player.Disc) {
		g.Status = Won
		g.Winner = player
		return nil
	}
	//Check for draw
	if g.Board.IsFull() {
		g.Status = Draw
		return nil
	}
	// Switch turn
	g.switchTurn()
	return nil
}

// Is game over
func (g *Game) IsOver() bool {
	return g.Status != InProgress
}
