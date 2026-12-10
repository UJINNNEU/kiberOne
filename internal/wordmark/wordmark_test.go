package wordmark

import "testing"

func TestWordmark(t *testing.T) {
	if want := 15; Width() != want {
		t.Fatalf("Width() = %d, want %d", Width(), want)
	}
	if want := 1; Height() != want {
		t.Fatalf("Height() = %d, want %d", Height(), want)
	}
	if got := len(Lines()); got != 1 {
		t.Fatalf("len(Lines()) = %d, want 1", got)
	}
	if got, want := Plain()[0], "К И Б Е Р В А Н"; got != want {
		t.Fatalf("Plain() = %q, want %q", got, want)
	}
}

