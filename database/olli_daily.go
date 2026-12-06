package database

import "github.com/Protarium-Network/olliolli-nex/globals"

// purgeStaleDaily drops last week's scores from a Daily Grind category.
// The game reuses categories 101..107 every 7 days (see globals/daily.go),
// so without this a new day would start with the scores of 7 days ago.
func purgeStaleDaily(category uint32) {
	if !globals.IsDailyCategory(category) {
		return
	}
	start := globals.DailyCategoryStart(category)
	result, err := Postgres.Exec(`DELETE FROM olli_rankings WHERE category = $1 AND updated_at < $2`, int64(category), start)
	if err != nil {
		globals.Logger.Errorf("[OLLI DAILY] purge category %d: %v", category, err)
		return
	}
	if n, _ := result.RowsAffected(); n > 0 {
		globals.Logger.Infof("[OLLI DAILY] category %d: %d old score(s) removed (before %d)", category, n, start)
	}
}
