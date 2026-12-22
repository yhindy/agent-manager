package ui

import (
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestHeaderClockShowsPacific(t *testing.T) {
	now := time.Date(2026, 12, 22, 6, 16, 0, 0, time.UTC)
	if got, want := ansi.Strip(headerClock(now)), "PT 10:16 PM"; got != want {
		t.Fatalf("headerClock = %q, want %q", got, want)
	}
}
