package main

import (
	"bufio"
	"connect-four/game"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	player1 := &game.Player{ID: 1, Name: "Player 1", Disc: game.Red}
	player2 := &game.Player{ID: 2, Name: "Player 2", Disc: game.Yellow}

	g := game.NewGame(player1, player2)

	fmt.Println("Welcome to Connect Four!")
	fmt.Println("Players take turns entering a column number  (0-6) to drop their disc.")

	for !g.IsOver() {
		g.Board.Print()
		currentPlayer := g.GetCurrentPlayer()
		fmt.Printf("%s (%s), choose column: ",
			currentPlayer.Name,
			currentPlayer.Disc.String(),
		)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		col, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Invalid input. Enter a number between 0 and 6.")
			continue
		}
		err = g.PlayMove(col)
		if err != nil {
			fmt.Println("", err)
			continue
		}
	}
	// Game over
	g.Board.Print()
	switch g.Status {
	case game.Won:
		fmt.Printf("Congratulations %s! You win!\n", g.Winner.Name)
	case game.Draw:
		fmt.Println("It's a draw! No more moves possible.")
	}
}
