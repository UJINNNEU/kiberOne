// Package wordmark renders the KIBERVAN wordmark in the K1BER ONE palette.
package wordmark

import (
	"fmt"
	"strings"
)

// RGB is a true-colour terminal colour.
type RGB struct{ R, G, B uint8 }

type letter struct {
	ch    rune
	color RGB
}

// КИБЕРВАН, each letter in a logo colour.
var letters = []letter{
	{'К', RGB{62, 181, 212}},
	{'И', RGB{221, 178, 22}},
	{'Б', RGB{180, 35, 58}},
	{'Е', RGB{175, 182, 190}},
	{'Р', RGB{75, 145, 175}},
	{'В', RGB{91, 200, 217}},
	{'А', RGB{239, 203, 74}},
	{'Н', RGB{200, 90, 110}},
}

// Width is the wordmark width in terminal cells.
func Width() int { return 2*len(letters) - 1 }

// Height is the wordmark height in terminal cells.
func Height() int { return 1 }

// Lines renders the wordmark as one bold ANSI true-colour line.
func Lines() []string {
	var b strings.Builder
	b.WriteString("\x1b[1m")
	for i, l := range letters {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%c", l.color.R, l.color.G, l.color.B, l.ch)
	}
	b.WriteString("\x1b[0m")
	return []string{b.String()}
}

// Plain renders the wordmark without colour.
func Plain() []string {
	var b strings.Builder
	for i, l := range letters {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(l.ch)
	}
	return []string{b.String()}
}
