package main

import (
	"fmt"
	"time"

	"gusanito/game"
	"gusanito/term"
)

func main() {
	g, err := game.New(game.Config{BoardWidth: 30, BoardHeight: 16, InitialLen: 4})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var rt term.RawTerminal
	if err := rt.EnterRawMode(); err != nil {
		fmt.Println("failed to enter raw mode:", err)
		return
	}
	defer rt.Restore()

	keys := term.ReadKeys()
	renderer := &term.Renderer{}
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()

	renderer.Clear()
	renderer.Draw(g)

	for {
		select {
		case k, ok := <-keys:
			if !ok {
				return
			}
			switch k {
			case term.KeyQuit:
				return
			case term.KeyUp:
				g.SetDirection(game.DirUp)
			case term.KeyDown:
				g.SetDirection(game.DirDown)
			case term.KeyLeft:
				g.SetDirection(game.DirLeft)
			case term.KeyRight:
				g.SetDirection(game.DirRight)
			}
		case <-tick.C:
			if !g.IsGameOver() {
				g.Step()
			}
			renderer.Clear()
			renderer.Draw(g)
		}
	}
}
