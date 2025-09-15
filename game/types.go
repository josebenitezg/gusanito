package game

// Point represents a coordinate on the board.
type Point struct {
	X int
	Y int
}

// Direction represents the movement direction of the snake.
type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

// Board holds the dimensions of the playfield.
type Board struct {
	Width  int
	Height int
}

// Config defines configurable parameters for a new Game.
type Config struct {
	BoardWidth  int
	BoardHeight int
	InitialLen  int
}
