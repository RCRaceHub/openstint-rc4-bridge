package rc4

import (
	"strings"
	"testing"
)

func TestPassingFormat(t *testing.T) {
	e := NewEncoder()
	got := e.Passing(596126, 8533156, -30, 400)
	want := "\x01@\t20\t1\t8533156\t596.126\t400\t179\t2\tx0000\r\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSequenceSharedWithStatus(t *testing.T) {
	e := NewEncoder()
	e.Status(-50)
	if got := e.Passing(1000, 1, -10, 5); !strings.Contains(got, "\t20\t2\t1\t") {
		t.Fatalf("seq not shared: %q", got)
	}
}

func TestTimeNeverGoesBackAcrossOpenStintRestart(t *testing.T) {
	e := NewEncoder()
	e.Passing(10000, 1, -10, 5)
	e.Passing(20000, 1, -10, 5)
	got := e.Passing(500, 1, -10, 5) // OpenStint restarted
	if !strings.Contains(got, "\t20.000\t") {
		t.Fatalf("time went backwards: %q", got)
	}
	if next := e.Passing(1500, 1, -10, 5); !strings.Contains(next, "\t21.000\t") {
		t.Fatalf("time did not advance after restart: %q", next)
	}
}

func TestScaleClamps(t *testing.T) {
	if Scale(-500, -100) != 0 || Scale(5, -100) != 255 || Scale(-30, -60) != 128 {
		t.Fatal("not clamped")
	}
}
