package game

import (
	"errors"
	"math/rand"
	"time"
)

// Game contains the full snake state and exposes the step logic.
type Game struct {
	board      Board
	snake      []Point // head at index 0
	direction  Direction
	pendingDir Direction
	food       Point
	score      int
	rng        *rand.Rand
	gameOver   bool
}

// New creates a new Game with the provided config.
func New(cfg Config) (*Game, error) {
	if cfg.BoardWidth <= 4 || cfg.BoardHeight <= 4 {
		return nil, errors.New("board too small")
	}
	if cfg.InitialLen < 2 {
		cfg.InitialLen = 3
	}

	g := &Game{
		board: Board{Width: cfg.BoardWidth, Height: cfg.BoardHeight},
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	// Start snake centered horizontally, moving right
	startY := g.board.Height / 2
	startX := g.board.Width / 2
	g.direction = DirRight
	g.pendingDir = g.direction
	g.snake = make([]Point, cfg.InitialLen)
	for i := 0; i < cfg.InitialLen; i++ {
		g.snake[i] = Point{X: startX - i, Y: startY}
	}

	g.placeFood()
	return g, nil
}

// SetDirection queues a new direction if it is not opposite to current.
func (g *Game) SetDirection(d Direction) {
	if g.gameOver {
		return
	}
	if isOpposite(g.direction, d) {
		return
	}
	g.pendingDir = d
}

// Step advances the game by one tick.
func (g *Game) Step() {
	if g.gameOver {
		return
	}
	g.direction = g.pendingDir

	head := g.snake[0]
	next := head
	switch g.direction {
	case DirUp:
		next.Y -= 1
	case DirDown:
		next.Y += 1
	case DirLeft:
		next.X -= 1
	case DirRight:
		next.X += 1
	}

	// Wall collision
	if next.X < 0 || next.Y < 0 || next.X >= g.board.Width || next.Y >= g.board.Height {
		g.gameOver = true
		return
	}

	// Self collision
	for _, s := range g.snake {
		if s == next {
			g.gameOver = true
			return
		}
	}

	ateFood := next == g.food

	// Move: add head
	g.snake = append([]Point{next}, g.snake...)
	// Remove tail unless ate food
	if !ateFood {
		g.snake = g.snake[:len(g.snake)-1]
	} else {
		g.score += 1
		g.placeFood()
	}
}

func (g *Game) placeFood() {
	// naive placement; retry until empty cell found
	for {
		x := g.rng.Intn(g.board.Width)
		y := g.rng.Intn(g.board.Height)
		p := Point{X: x, Y: y}
		occupied := false
		for _, s := range g.snake {
			if s == p {
				occupied = true
				break
			}
		}
		if !occupied {
			g.food = p
			return
		}
	}
}

func isOpposite(a, b Direction) bool {
	return (a == DirUp && b == DirDown) ||
		(a == DirDown && b == DirUp) ||
		(a == DirLeft && b == DirRight) ||
		(a == DirRight && b == DirLeft)
}

// Exported accessors for rendering/input
func (g *Game) Board() Board     { return g.board }
func (g *Game) Snake() []Point   { return g.snake }
func (g *Game) Food() Point      { return g.food }
func (g *Game) Score() int       { return g.score }
func (g *Game) IsGameOver() bool { return g.gameOver }
