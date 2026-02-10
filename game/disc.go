package game

type Disc int

const (
	Empty Disc = iota
	Red
	Yellow
)

func (d Disc) String() string {
	switch d {
	case Red:
		return "R"
	case Yellow:
		return "Y"
	default:
		return "."
	}
}
