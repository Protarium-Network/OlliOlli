package database

import (
	"os"

	"github.com/Protarium-Network/olliolli-nex/globals"
)

// initPostgres creates the olli_* leaderboard tables. Every statement is
// idempotent, so it is safe to run on every start.
func initPostgres() {
	mustExec := func(label, query string) {
		if _, err := Postgres.Exec(query); err != nil {
			globals.Logger.Criticalf("%s: %s", label, err.Error())
			os.Exit(1)
		}
	}

	// --- Ranking (leaderboards) --------------------------------------------
	mustExec("olli_rankings", `CREATE TABLE IF NOT EXISTS olli_rankings (
		owner_pid   bigint,
		unique_id   bigint,
		category    bigint,
		score       bigint,
		order_by    smallint,
		update_mode smallint,
		groups      bytea,
		param       bigint,
		updated_at  bigint,
		PRIMARY KEY (unique_id, owner_pid, category)
	)`)

	mustExec("olli_ranking_categories", `CREATE TABLE IF NOT EXISTS olli_ranking_categories (
		category   bigint PRIMARY KEY,
		order_by   smallint NOT NULL CHECK (order_by IN (0, 1)),
		created_at bigint NOT NULL
	)`)

	mustExec("olli_common_datas", `CREATE TABLE IF NOT EXISTS olli_common_datas (
		unique_id   bigint,
		owner_pid   bigint,
		common_data bytea,
		updated_at  bigint,
		PRIMARY KEY (unique_id, owner_pid)
	)`)

	mustExec("olli ranking indexes", `
		CREATE INDEX IF NOT EXISTS olli_rankings_category_score_idx
			ON olli_rankings (category, score, updated_at);
		CREATE INDEX IF NOT EXISTS olli_rankings_owner_category_idx
			ON olli_rankings (owner_pid, category);
		CREATE INDEX IF NOT EXISTS olli_common_datas_owner_updated_idx
			ON olli_common_datas (owner_pid, updated_at DESC)
	`)

	globals.Logger.Success("Postgres schema ready (ranking only)")
}
