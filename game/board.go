package game

import "fmt"

type Board struct {
	Rows int
	Cols int
	Grid [][]Disc
}

// Board constructor
// Key idea: Row 0 ist the top and Row Rows-1 is the bottom.
// Discs fall downward (We will scan bottom-up)
func NewBoard(rows, cols int) *Board {
	grid := make([][]Disc, rows)
	for i := 0; i < rows; i++ {
		grid[i] = make([]Disc, cols)
		for j := 0; j < cols; j++ {
			grid[i][j] = Empty
		}

	}
	return &Board{
		Rows: rows,
		Cols: cols,
		Grid: grid,
	}
}

// Drop a disc into a column. Returns the row where the disc lands, or -1 if the column is full.
func (b *Board) DropDisc(col int, disc Disc) (int, error) {
	if col < 0 || col >= b.Cols {
		return -1, fmt.Errorf("Invalid column: %d", col)
	}
	// Start from the bottom row
	for row := b.Rows - 1; row >= 0; row-- {
		if b.Grid[row][col] == Empty {
			b.Grid[row][col] = disc
			return row, nil

		}
	}
	return -1, fmt.Errorf("Column %d is full", col)
}

func (b *Board) IsFull() bool {
	for col := 0; col < b.Cols; col++ {
		if b.Grid[0][col] == Empty {
			return false
		}
	}
	return true
}

func (b *Board) countDirection(startRow, startCol int,
	rowDelta, colDelta int,
	disc Disc) int {
	count := 0
	r, c := startRow+rowDelta, startCol+colDelta

	for r >= 0 && r < b.Rows && c >= 0 && c < b.Cols {
		if b.Grid[r][c] != disc {
			break
		}
		count++
		r += rowDelta
		c += colDelta
	}
	return count
}

func (b *Board) CheckWin(row, col int, disc Disc) bool {
	directions := [][]int{
		{0, 1},  // Horizontal
		{1, 0},  // Vertical
		{1, 1},  // Diagonal down-right
		{1, -1}, // Diagonal down-left
	}

	for _, d := range directions {
		count := 1 //include the current disc

		//forward direction
		count += b.countDirection(row, col, d[0], d[1], disc)
		//backwards direction
		count += b.countDirection(row, col, -d[0], -d[1], disc)

		if count >= 4 {
			return true
		}
	}
	return false
}

func (b *Board) Print() {
	fmt.Println()
	for i := 0; i < b.Rows; i++ {
		for j := 0; j < b.Cols; j++ {
			fmt.Print(b.Grid[i][j].String(), " ")
		}
		fmt.Println()
	}
	for i := 0; i < b.Cols; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("\n")
}
