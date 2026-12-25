package store

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_MovesModelArgsToEngineModels(t *testing.T) {
	db := openPreMigrationDB(t, 62)

	workers := []struct{ id, args, models string }{
		{"moved", `{"claude":"--model opus --effort high","pi":"--model=deepseek/deepseek-flash"}`, `{}`},
		{"kept", `{"claude":"--model sonnet"}`, `{"claude":"opus"}`},
		{"short", `{"codex":"-m o3"}`, `{}`},
		{"bad", `{"pi":"--model --verbose"}`, `{}`},
		{"none", `{"claude":"--effort high"}`, `{"pi":"x"}`},
		{"broken", `{`, `{}`},
	}
	for _, w := range workers {
		_, err := db.Exec(seedWorkerSQL(w.id))
		require.NoError(t, err)
		_, err = db.Exec(`UPDATE bee_workers SET engine_args = ?, engine_models = ? WHERE id = ?`, w.args, w.models, w.id)
		require.NoError(t, err)
	}
	_, err := db.Exec(`INSERT INTO bee_system_configs (key, value, updated_at) VALUES
		('engine_args_global', '{"opencode":"--model deepseek/deepseek-v4-pro --print-logs","pi":"--thinking high"}', 1),
		('engine_args_bee', '{"claude":"--model \"opus\""}', 1)`)
	require.NoError(t, err)

	migrateThrough(t, db, 62)

	want := map[string][2]string{
		"moved":  {`{"claude":"--effort high"}`, `{"claude":"opus","pi":"deepseek/deepseek-flash"}`},
		"kept":   {`{"claude":"--model sonnet"}`, `{"claude":"opus"}`},
		"short":  {`{"codex":"-m o3"}`, `{}`},
		"bad":    {`{"pi":"--model --verbose"}`, `{}`},
		"none":   {`{"claude":"--effort high"}`, `{"pi":"x"}`},
		"broken": {`{`, `{}`},
	}
	for id, pair := range want {
		var args, models string
		require.NoError(t, db.QueryRow(`SELECT engine_args, engine_models FROM bee_workers WHERE id = ?`, id).Scan(&args, &models))
		assert.Equal(t, pair[0], args, id)
		assert.Equal(t, pair[1], models, id)
	}
	assert.JSONEq(t, `{"opencode":"--print-logs","pi":"--thinking high"}`, configValueOf(t, db, "engine_args_global"))
	assert.JSONEq(t, `{"opencode":"deepseek/deepseek-v4-pro"}`, configValueOf(t, db, "engine_models_global"))
	assert.JSONEq(t, `{}`, configValueOf(t, db, "engine_args_bee"))
	assert.JSONEq(t, `{"claude":"opus"}`, configValueOf(t, db, "engine_models_bee"))
}

func TestMigration_MovesEffortArgsToEngineEfforts(t *testing.T) {
	db := openPreMigrationDB(t, 70)

	workers := []struct{ id, args, efforts string }{
		{"moved", `{"claude":"--effort high --verbose","codex":"--effort=low","pi":"--thinking xhigh"}`, `{}`},
		{"kept", `{"claude":"--effort max"}`, `{"claude":"low"}`},
		{"other", `{"opencode":"--effort high","pi":"--effort high","gemini":"--thinking high"}`, `{}`},
		{"bad", `{"claude":"--effort --verbose","codex":"--effort=` + strings.Repeat("e", 65) + `"}`, `{}`},
		{"broken", `{`, `{}`},
	}
	for _, w := range workers {
		_, err := db.Exec(seedWorkerSQL(w.id))
		require.NoError(t, err)
		_, err = db.Exec(`UPDATE bee_workers SET engine_args = ?, engine_efforts = ? WHERE id = ?`, w.args, w.efforts, w.id)
		require.NoError(t, err)
	}
	_, err := db.Exec(`INSERT INTO bee_system_configs (key, value, updated_at) VALUES
		('engine_args_global', '{"pi":"--thinking=high --no-tools","claude":"--model opus"}', 1),
		('engine_args_bee', '{"codex":"--effort \"medium\"","claude":"--effort high"}', 1),
		('engine_efforts_bee', '{"claude":"low"}', 1)`)
	require.NoError(t, err)

	migrateThrough(t, db, 70)

	want := map[string][2]string{
		"moved":  {`{"claude":"--verbose"}`, `{"claude":"high","codex":"low","pi":"xhigh"}`},
		"kept":   {`{"claude":"--effort max"}`, `{"claude":"low"}`},
		"other":  {`{"opencode":"--effort high","pi":"--effort high","gemini":"--thinking high"}`, `{}`},
		"bad":    {`{"claude":"--effort --verbose","codex":"--effort=` + strings.Repeat("e", 65) + `"}`, `{}`},
		"broken": {`{`, `{}`},
	}
	for id, pair := range want {
		var args, efforts string
		require.NoError(t, db.QueryRow(`SELECT engine_args, engine_efforts FROM bee_workers WHERE id = ?`, id).Scan(&args, &efforts))
		assert.Equal(t, pair[0], args, id)
		assert.Equal(t, pair[1], efforts, id)
	}
	assert.JSONEq(t, `{"pi":"--no-tools","claude":"--model opus"}`, configValueOf(t, db, "engine_args_global"))
	assert.JSONEq(t, `{"pi":"high"}`, configValueOf(t, db, "engine_efforts_global"))
	assert.JSONEq(t, `{"claude":"--effort high"}`, configValueOf(t, db, "engine_args_bee"))
	assert.JSONEq(t, `{"claude":"low","codex":"medium"}`, configValueOf(t, db, "engine_efforts_bee"))
}

func TestMigration_MovesModelAndEffortArgsInOrder(t *testing.T) {
	db := openPreMigrationDB(t, 62)
	_, err := db.Exec(seedWorkerSQL("w1"))
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE bee_workers SET engine_args = ? WHERE id = 'w1'`, `{"claude":"--model opus --effort=high"}`)
	require.NoError(t, err)

	require.NoError(t, migrate(db))

	var args, models, efforts string
	require.NoError(t, db.QueryRow(`SELECT engine_args, engine_models, engine_efforts FROM bee_workers WHERE id = 'w1'`).Scan(&args, &models, &efforts))
	assert.Equal(t, `{}`, args)
	assert.Equal(t, `{"claude":"opus"}`, models)
	assert.Equal(t, `{"claude":"high"}`, efforts)
}

func TestMigration_FoldsGlobalEngineSettingsIntoWorkersAndBee(t *testing.T) {
	db := openPreMigrationDB(t, 71)
	seedEngineWorkers(t, db, []engineWorkerRow{
		{"bare", `{}`, `{}`, `{}`},
		{"own", `{"claude":"--debug 'a b'"}`, `{"claude":"opus"}`, `{"pi":"low"}`},
		{"blank", `{"claude":"  "}`, `{"claude":" "}`, ``},
		{"broken", `{`, `{`, `{`},
	})
	seedSystemConfigs(t, db, map[string]string{
		"engine_args_global":    `{"claude":"--verbose","pi":"--no-tools","codex":" "}`,
		"engine_models_global":  `{"claude":"sonnet","pi":" deepseek/deepseek-flash ","codex":""}`,
		"engine_efforts_global": `{"claude":"high","pi":"medium"}`,
		"engine_args_bee":       `{"claude":"--bee"}`,
		"engine_models_bee":     `{"claude":"opus"}`,
	})

	require.NoError(t, migrate(db))

	assertEngineWorkers(t, db, []engineWorkerRow{
		{"bare", `{"claude":"--verbose","pi":"--no-tools"}`, `{"claude":"sonnet","pi":"deepseek/deepseek-flash"}`, `{"claude":"high","pi":"medium"}`},
		{"own", `{"claude":"--verbose --debug 'a b'","pi":"--no-tools"}`, `{"claude":"opus","pi":"deepseek/deepseek-flash"}`, `{"claude":"high","pi":"low"}`},
		{"blank", `{"claude":"--verbose","pi":"--no-tools"}`, `{"claude":"sonnet","pi":"deepseek/deepseek-flash"}`, `{"claude":"high","pi":"medium"}`},
		{"broken", `{`, `{`, `{`},
	})
	assert.JSONEq(t, `{"claude":"--verbose --bee","pi":"--no-tools"}`, configValueOf(t, db, "engine_args_bee"))
	assert.JSONEq(t, `{"claude":"opus","pi":"deepseek/deepseek-flash"}`, configValueOf(t, db, "engine_models_bee"))
	assert.JSONEq(t, `{"claude":"high","pi":"medium"}`, configValueOf(t, db, "engine_efforts_bee"))
	assertNoGlobalEngineConfigs(t, db)
}

func TestMigration_FoldGlobalEngineSettingsSkipsUnreadableValues(t *testing.T) {
	db := openPreMigrationDB(t, 71)
	seedEngineWorkers(t, db, []engineWorkerRow{
		{"ok", `{"pi":"--x"}`, `{}`, `{}`},
		{"broken", `{`, `{`, `[1]`},
	})
	seedSystemConfigs(t, db, map[string]string{
		"engine_args_global":    `{"pi":"--y \"open","claude":"--ok"}`,
		"engine_models_global":  `{`,
		"engine_efforts_global": `{"pi":"high"}`,
		"engine_args_bee":       `{"pi":"--bee"}`,
		"engine_efforts_bee":    `{`,
	})

	require.NoError(t, migrate(db))

	assertEngineWorkers(t, db, []engineWorkerRow{
		{"ok", `{"pi":"--x"}`, `{}`, `{"pi":"high"}`},
		{"broken", `{`, `{`, `[1]`},
	})
	assert.Equal(t, `{"pi":"--bee"}`, configValueOf(t, db, "engine_args_bee"))
	assert.Equal(t, `{`, configValueOf(t, db, "engine_efforts_bee"))
	assertNoGlobalEngineConfigs(t, db)
}

func TestMigration_FoldGlobalEngineSettingsDeletesEmptyGlobalRows(t *testing.T) {
	db := openPreMigrationDB(t, 71)
	seedEngineWorkers(t, db, []engineWorkerRow{{"w1", `{"pi":"--x"}`, `{"pi":"m"}`, `{}`}})
	seedSystemConfigs(t, db, map[string]string{
		"engine_args_global":    `{}`,
		"engine_models_global":  ``,
		"engine_efforts_global": `{"pi":""}`,
	})

	require.NoError(t, migrate(db))

	assertEngineWorkers(t, db, []engineWorkerRow{{"w1", `{"pi":"--x"}`, `{"pi":"m"}`, `{}`}})
	assertNoGlobalEngineConfigs(t, db)
	var beeRows int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM bee_system_configs WHERE key LIKE 'engine_%_bee'`).Scan(&beeRows))
	assert.Zero(t, beeRows)
}

func TestMigration_FoldGlobalEngineSettingsIsIdempotent(t *testing.T) {
	fresh := newTestDB(t, seedWorkerSQL("w1"))
	require.NoError(t, migrate(fresh))
	assertEngineWorkers(t, fresh, []engineWorkerRow{{"w1", `{}`, `{}`, `{}`}})
	assertNoGlobalEngineConfigs(t, fresh)

	db := openPreMigrationDB(t, 71)
	seedEngineWorkers(t, db, []engineWorkerRow{{"w1", `{"pi":"--x"}`, `{}`, `{}`}})
	seedSystemConfigs(t, db, map[string]string{
		"engine_args_global":    `{"pi":"--g"}`,
		"engine_models_global":  `{"pi":"m"}`,
		"engine_efforts_global": `{"pi":"high"}`,
	})
	require.NoError(t, migrate(db))
	require.NoError(t, migrate(db))
	tx, err := db.Begin()
	require.NoError(t, err)
	require.NoError(t, foldGlobalEngineSettings(tx))
	require.NoError(t, tx.Commit())

	want := []engineWorkerRow{{"w1", `{"pi":"--g --x"}`, `{"pi":"m"}`, `{"pi":"high"}`}}
	assertEngineWorkers(t, db, want)
	assert.JSONEq(t, `{"pi":"--g"}`, configValueOf(t, db, "engine_args_bee"))
	assert.JSONEq(t, `{"pi":"m"}`, configValueOf(t, db, "engine_models_bee"))
	assert.JSONEq(t, `{"pi":"high"}`, configValueOf(t, db, "engine_efforts_bee"))
	assertNoGlobalEngineConfigs(t, db)
}

func TestMigration_GlobalEffortArgMovesToEffortThenToWorkers(t *testing.T) {
	db := openPreMigrationDB(t, 70)
	seedEngineWorkers(t, db, []engineWorkerRow{
		{"plain", `{"claude":"--debug"}`, `{}`, `{}`},
		{"pinned", `{}`, `{}`, `{"claude":"low"}`},
	})
	seedSystemConfigs(t, db, map[string]string{"engine_args_global": `{"claude":"--effort high --verbose"}`})

	require.NoError(t, migrate(db))

	assertEngineWorkers(t, db, []engineWorkerRow{
		{"plain", `{"claude":"--verbose --debug"}`, `{}`, `{"claude":"high"}`},
		{"pinned", `{"claude":"--verbose"}`, `{}`, `{"claude":"low"}`},
	})
	assert.JSONEq(t, `{"claude":"--verbose"}`, configValueOf(t, db, "engine_args_bee"))
	assert.JSONEq(t, `{"claude":"high"}`, configValueOf(t, db, "engine_efforts_bee"))
	assertNoGlobalEngineConfigs(t, db)
}

type engineWorkerRow struct {
	id, args, models, efforts string
}

func seedEngineWorkers(t *testing.T, db *sql.DB, workers []engineWorkerRow) {
	t.Helper()
	for _, w := range workers {
		_, err := db.Exec(seedWorkerSQL(w.id))
		require.NoError(t, err)
		_, err = db.Exec(`UPDATE bee_workers SET engine_args = ?, engine_models = ?, engine_efforts = ? WHERE id = ?`, w.args, w.models, w.efforts, w.id)
		require.NoError(t, err)
	}
}

func seedSystemConfigs(t *testing.T, db *sql.DB, configs map[string]string) {
	t.Helper()
	for key, value := range configs {
		_, err := db.Exec(`INSERT INTO bee_system_configs (key, value, updated_at) VALUES (?, ?, 1)`, key, value)
		require.NoError(t, err)
	}
}

func assertEngineWorkers(t *testing.T, db *sql.DB, want []engineWorkerRow) {
	t.Helper()
	for _, w := range want {
		var got engineWorkerRow
		require.NoError(t, db.QueryRow(`SELECT id, engine_args, engine_models, engine_efforts FROM bee_workers WHERE id = ?`, w.id).
			Scan(&got.id, &got.args, &got.models, &got.efforts))
		assert.Equal(t, w, got)
	}
}

func assertNoGlobalEngineConfigs(t *testing.T, db *sql.DB) {
	t.Helper()
	var count int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM bee_system_configs WHERE key IN ('engine_args_global', 'engine_models_global', 'engine_efforts_global')`).Scan(&count))
	assert.Zero(t, count)
}

func migrateThrough(t *testing.T, db *sql.DB, version int) {
	t.Helper()
	var upTo []migration
	for _, m := range migrations {
		if m.version <= version {
			upTo = append(upTo, m)
		}
	}
	require.NoError(t, applyMigrations(db, upTo))
}

func configValueOf(t *testing.T, db *sql.DB, key string) string {
	t.Helper()
	var value string
	require.NoError(t, db.QueryRow(`SELECT value FROM bee_system_configs WHERE key = ?`, key).Scan(&value))
	return value
}
