package term

import (
	"bufio"
	"os"
)

// Key represents high-level input actions we care about.
type Key int

const (
	KeyNone Key = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyQuit
)

// ReadKeys starts a goroutine that reads from stdin and sends Keys to the returned channel.
// It expects terminal to be in raw mode (set up externally).
func ReadKeys() <-chan Key {
	out := make(chan Key, 8)
	go func() {
		defer close(out)
		reader := bufio.NewReader(os.Stdin)
		for {
			b, err := reader.ReadByte()
			if err != nil {
				return
			}
			switch b {
			case 'q', 'Q', 3: // Ctrl-C
				out <- KeyQuit
			case 'w', 'W':
				out <- KeyUp
			case 's', 'S':
				out <- KeyDown
			case 'a', 'A':
				out <- KeyLeft
			case 'd', 'D':
				out <- KeyRight
			case 27: // ESC, possibly arrow sequence
				// Try read next two bytes for arrows: ESC [ A/B/C/D
				reader.ReadByte() // skip '[' (best-effort)
				b2, _ := reader.ReadByte()
				switch b2 {
				case 'A':
					out <- KeyUp
				case 'B':
					out <- KeyDown
				case 'C':
					out <- KeyRight
				case 'D':
					out <- KeyLeft
				}
			default:
				// ignore
			}
		}
	}()
	return out
}
