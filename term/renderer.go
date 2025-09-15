package term

import (
	"fmt"
	"strings"

	"gusanito/game"
)

// Renderer draws the game state using ANSI escape codes.
type Renderer struct{}

func (r *Renderer) Clear() {
	// Clear screen and move cursor to top-left
	fmt.Print("\x1b[2J\x1b[H")
}

func (r *Renderer) Draw(g *game.Game) {
	b := g.Board()

	// Prepare a grid of spaces
	grid := make([][]rune, b.Height)
	for y := 0; y < b.Height; y++ {
		row := make([]rune, b.Width)
		for x := 0; x < b.Width; x++ {
			row[x] = ' '
		}
		grid[y] = row
	}

	// Draw borders in output separately
	// Draw food
	f := g.Food()
	if f.Y >= 0 && f.Y < b.Height && f.X >= 0 && f.X < b.Width {
		grid[f.Y][f.X] = '*'
	}

	// Draw snake
	snake := g.Snake()
	if len(snake) > 0 {
		head := snake[0]
		grid[head.Y][head.X] = 'O'
		for i := 1; i < len(snake); i++ {
			s := snake[i]
			grid[s.Y][s.X] = 'o'
		}
	}

	// Compose output with borders
	var sb strings.Builder
	top := "+" + strings.Repeat("-", b.Width) + "+\r\n"
	sb.WriteString(top)
	for y := 0; y < b.Height; y++ {
		sb.WriteString("|")
		for x := 0; x < b.Width; x++ {
			sb.WriteRune(grid[y][x])
		}
		sb.WriteString("|\r\n")
	}
	sb.WriteString(top)
	sb.WriteString(fmt.Sprintf("Score: %d\r\n", g.Score()))
	if g.IsGameOver() {
		sb.WriteString("Game Over - press q to quit\r\n")
	}

	fmt.Print(sb.String())
}
