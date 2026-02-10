package game

type GameStatus int

const (
	InProgress GameStatus = iota
	Won
	Draw
)

func (s GameStatus) String() string {
	switch s {
	case InProgress:
		return "In Progress"
	case Won:
		return "Won"
	case Draw:
		return "Draw"
	default:
		return "Unknown"
	}
}
