package term

import (
	"fmt"
	"os"

	xt "golang.org/x/term"
)

// RawTerminal manages switching stdin into raw mode.
type RawTerminal struct {
	oldState *xt.State
}

func (r *RawTerminal) EnterRawMode() error {
	if !xt.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("stdin is not a terminal")
	}
	state, err := xt.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	r.oldState = state
	return nil
}

func (r *RawTerminal) Restore() error {
	if r.oldState == nil {
		return nil
	}
	return xt.Restore(int(os.Stdin.Fd()), r.oldState)
}
