package term

// Key is a semantic key press understood by the menu.
type Key int

const (
	KeyUnknown Key = iota
	KeyUp
	KeyDown
	KeyEnter
	KeyEscape
	KeyCtrlC
)
