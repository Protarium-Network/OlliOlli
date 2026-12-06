package globals

import (
	"testing"
	"time"
)

// Observed on hardware on 2026-12-05 (UTC evening): the game used ranking
// category 105 and listed the tabs 5, 4, 3, 2 Dec for 105..102.
func TestDailyDayMatchesConsole(t *testing.T) {
	day := DailyDay(time.Date(2026, 12, 5, 23, 45, 0, 0, time.UTC))
	if got := DailyCategory(day); got != 105 {
		t.Fatalf("category = %d, want 105", got)
	}
	// Before 03:00 UTC it is still the previous game day.
	early := DailyDay(time.Date(2026, 12, 6, 2, 59, 0, 0, time.UTC))
	late := DailyDay(time.Date(2026, 12, 6, 3, 0, 1, 0, time.UTC))
	if early != day || late != day+1 {
		t.Fatalf("rollover: early=%d late=%d day=%d", early, late, day)
	}
	if DailyCategory(day+1) != 106 || DailyCategory(day+3) != 101 {
		t.Fatalf("category rotation wrong")
	}
}
