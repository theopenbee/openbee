package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_FoldsGlobalEnvsIntoWorkersAndBee(t *testing.T) {
	db := openPreMigrationDB(t, 72)

	for _, id := range []string{"w1", "w2"} {
		_, err := db.Exec(seedWorkerSQL(id))
		require.NoError(t, err)
	}
	_, err := db.Exec(`INSERT INTO bee_env_configs (id, scope, scope_id, key, enc_value, masked, created_at, updated_at) VALUES
		('g1', 'global', NULL, 'API_KEY', 'enc-global-key', 'glob****', 10, 11),
		('g2', 'global', NULL, 'REGION', 'enc-global-region', 'eu-w****', 20, 21),
		('b1', 'bee', 'default', 'API_KEY', 'enc-bee-key', 'bee-****', 30, 31),
		('w1', 'worker', 'w1', 'REGION', 'enc-w1-region', 'us-e****', 40, 41)`)
	require.NoError(t, err)

	migrateThrough(t, db, 72)

	rows, err := db.Query(`SELECT scope, scope_id, key, enc_value, masked, created_at, updated_at FROM bee_env_configs ORDER BY scope, scope_id, key`)
	require.NoError(t, err)
	defer rows.Close()
	type row struct {
		scope, scopeID, key, encValue, masked string
		createdAt, updatedAt                  int64
	}
	var got []row
	for rows.Next() {
		var r row
		require.NoError(t, rows.Scan(&r.scope, &r.scopeID, &r.key, &r.encValue, &r.masked, &r.createdAt, &r.updatedAt))
		got = append(got, r)
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, []row{
		{"bee", "default", "API_KEY", "enc-bee-key", "bee-****", 30, 31},
		{"bee", "default", "REGION", "enc-global-region", "eu-w****", 20, 21},
		{"worker", "w1", "API_KEY", "enc-global-key", "glob****", 10, 11},
		{"worker", "w1", "REGION", "enc-w1-region", "us-e****", 40, 41},
		{"worker", "w2", "API_KEY", "enc-global-key", "glob****", 10, 11},
		{"worker", "w2", "REGION", "enc-global-region", "eu-w****", 20, 21},
	}, got)
}

func TestMigration_FoldGlobalEnvsWithoutGlobals(t *testing.T) {
	db := openPreMigrationDB(t, 72)
	_, err := db.Exec(seedWorkerSQL("w1"))
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO bee_env_configs (id, scope, scope_id, key, enc_value, masked, created_at, updated_at) VALUES
		('w1', 'worker', 'w1', 'REGION', 'enc-w1-region', 'us-e****', 40, 41)`)
	require.NoError(t, err)

	migrateThrough(t, db, 72)

	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM bee_env_configs`).Scan(&n))
	assert.Equal(t, 1, n)
}
