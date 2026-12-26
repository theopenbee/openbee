package store

import (
	"database/sql"

	"github.com/google/uuid"
)

const (
	envScopeGlobal = "global"
	envScopeBee    = "bee"
	envScopeWorker = "worker"
	envBeeID       = "default"
)

type globalEnv struct {
	key, encValue, masked string
	createdAt, updatedAt  int64
}

func foldGlobalEnvs(tx *sql.Tx) error {
	envs, err := globalEnvs(tx)
	if err != nil || len(envs) == 0 {
		return err
	}
	targets, err := envTargets(tx)
	if err != nil {
		return err
	}
	for _, target := range targets {
		for _, e := range envs {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO bee_env_configs (id, scope, scope_id, key, enc_value, masked, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid.New().String(), target[0], target[1], e.key, e.encValue, e.masked, e.createdAt, e.updatedAt); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(`DELETE FROM bee_env_configs WHERE scope = ?`, envScopeGlobal)
	return err
}

func globalEnvs(tx *sql.Tx) ([]globalEnv, error) {
	rows, err := tx.Query(`SELECT key, enc_value, masked, created_at, updated_at FROM bee_env_configs WHERE scope = ? ORDER BY created_at ASC`, envScopeGlobal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var envs []globalEnv
	for rows.Next() {
		var e globalEnv
		if err := rows.Scan(&e.key, &e.encValue, &e.masked, &e.createdAt, &e.updatedAt); err != nil {
			return nil, err
		}
		envs = append(envs, e)
	}
	return envs, rows.Err()
}

func envTargets(tx *sql.Tx) ([][2]string, error) {
	targets := [][2]string{{envScopeBee, envBeeID}}
	rows, err := tx.Query(`SELECT id FROM bee_workers ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		targets = append(targets, [2]string{envScopeWorker, id})
	}
	return targets, rows.Err()
}
