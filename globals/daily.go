package globals

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Daily Grind, as read from game.rpx v16 (EUR):
//
//   - The game takes its "now" from the NEX game server time, i.e. the Time
//     field of RVConnectionData in the Login/LoginEx response
//     (NetworkManager::RetriveNetworkTime -> RendezVous::GetGameServerTime).
//   - It subtracts 3 hours (0x2A30 s), so the day changes at 03:00 UTC.
//   - day = whole days since 2013-10-01 00:00 (constant in the
//     NetworkManager constructor).
//   - Level = DailyGrindSpots[day % 51] (MenuDailyGrind::onActivate).
//   - Ranking category = 101 + day % 7 (NetworkManager::getDailyGrindIndex),
//     so categories 101..107 are reused every week.
var dailyLaunch = time.Date(2013, time.October, 1, 0, 0, 0, 0, time.UTC)

const dailyRollover = 3 * time.Hour

// DailyGrindSpots is the 51-entry table at 0x1000A068 in .rodata. A spot
// number s is world (s-1)/10+1, level (s-1)%10+1.
var DailyGrindSpots = [51]int{
	42, 5, 19, 36, 40, 10, 28, 33, 45, 12, 46, 23, 6, 38, 15, 30, 9, 5, 1, 13,
	4, 24, 32, 44, 3, 18, 37, 27, 16, 8, 47, 41, 14, 35, 49, 25, 7, 11, 22, 39,
	48, 29, 34, 50, 20, 2, 17, 26, 43, 21, 31,
}

// DailyOffsetDays shifts the time sent to consoles by whole days, which
// changes the Daily Grind level (PN_OLLI_DAILY_OFFSET_DAYS). Only move it
// forward: a console that already played a later day refuses an earlier one.
var DailyOffsetDays int

func init() {
	if v := strings.TrimSpace(os.Getenv("PN_OLLI_DAILY_OFFSET_DAYS")); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			DailyOffsetDays = n
		}
	}
}

// GameNow is the time handed to consoles.
func GameNow() time.Time {
	return time.Now().UTC().Add(time.Duration(DailyOffsetDays) * 24 * time.Hour)
}

// DailyDay is the game's day number for a given game time.
func DailyDay(t time.Time) int {
	return int(t.Sub(dailyLaunch.Add(dailyRollover)).Hours() / 24)
}

// DailySpot returns the level played on a given day number.
func DailySpot(day int) int {
	return DailyGrindSpots[((day%51)+51)%51]
}

// DailyCategory returns the ranking category of a given day number.
func DailyCategory(day int) uint32 {
	return uint32(101 + ((day%7)+7)%7)
}

// IsDailyCategory tells whether a ranking category is a Daily Grind one.
func IsDailyCategory(category uint32) bool {
	return category >= 101 && category <= 107
}

// DailyCategoryStart returns the real (server clock) Unix time at which the
// current use of a daily category began. Scores older than that belong to a
// previous week and must be ignored.
func DailyCategoryStart(category uint32) int64 {
	today := DailyDay(GameNow())
	back := (today - int(category-101)) % 7
	if back < 0 {
		back += 7
	}
	day := today - back
	gameStart := dailyLaunch.Add(dailyRollover).Add(time.Duration(day) * 24 * time.Hour)
	realStart := gameStart.Add(-time.Duration(DailyOffsetDays) * 24 * time.Hour)
	return realStart.Unix()
}

// SpotName formats a spot as "monde W, niveau L".
func SpotName(spot int) string {
	return fmt.Sprintf("spot %d (monde %d, niveau %d)", spot, (spot-1)/10+1, (spot-1)%10+1)
}

// DailySummary describes today's Daily Grind and which offset gives each
// level next, for the startup log.
func DailySummary() string {
	today := DailyDay(GameNow())
	var b strings.Builder
	fmt.Fprintf(&b, "Daily Grind: offset %d jour(s), jour %d, categorie %d, %s",
		DailyOffsetDays, today, DailyCategory(today), SpotName(DailySpot(today)))
	b.WriteString(". Offset a ajouter pour chaque spot :")
	seen := map[int]bool{}
	for k := 0; k < 51; k++ {
		s := DailySpot(today + k)
		if !seen[s] {
			seen[s] = true
			fmt.Fprintf(&b, " %d=+%d", s, k)
		}
	}
	return b.String()
}
