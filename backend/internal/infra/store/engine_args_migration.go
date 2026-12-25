package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/infra/model"
)

const (
	engineArgsGlobalKey    = "engine_args_global"
	engineModelsGlobalKey  = "engine_models_global"
	engineEffortsGlobalKey = "engine_efforts_global"
)

type engineArgsMove struct {
	column  string
	configs [][2]string
	move    func(args, values map[string]string) bool
}

func moveModelArgs(tx *sql.Tx) error {
	return moveEngineArgs(tx, engineArgsMove{
		column: "engine_models",
		configs: [][2]string{
			{engineArgsGlobalKey, engineModelsGlobalKey},
			{model.SystemConfigKeyEngineArgsBee, model.SystemConfigKeyEngineModelsBee},
		},
		move: ai.MoveModelArgs,
	})
}

func moveEffortArgs(tx *sql.Tx) error {
	return moveEngineArgs(tx, engineArgsMove{
		column: "engine_efforts",
		configs: [][2]string{
			{engineArgsGlobalKey, engineEffortsGlobalKey},
			{model.SystemConfigKeyEngineArgsBee, model.SystemConfigKeyEngineEffortsBee},
		},
		move: ai.MoveEffortArgs,
	})
}

func moveEngineArgs(tx *sql.Tx, m engineArgsMove) error {
	if err := moveWorkerEngineArgs(tx, m); err != nil {
		return err
	}
	for _, pair := range m.configs {
		if err := moveConfigEngineArgs(tx, m, pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

type workerEngineMaps struct {
	id, args, values string
}

func moveWorkerEngineArgs(tx *sql.Tx, m engineArgsMove) error {
	rows, err := tx.Query(fmt.Sprintf(`SELECT id, engine_args, %s FROM bee_workers`, m.column))
	if err != nil {
		return err
	}
	var workers []workerEngineMaps
	for rows.Next() {
		var w workerEngineMaps
		if err := rows.Scan(&w.id, &w.args, &w.values); err != nil {
			rows.Close()
			return err
		}
		workers = append(workers, w)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	update := fmt.Sprintf(`UPDATE bee_workers SET engine_args = ?, %s = ? WHERE id = ?`, m.column)
	for _, w := range workers {
		args, values, ok := decodeEngineMaps(w.args, w.values)
		if !ok || !m.move(args, values) {
			continue
		}
		if _, err := tx.Exec(update, encodeEngineMap(args), encodeEngineMap(values), w.id); err != nil {
			return err
		}
	}
	return nil
}

func moveConfigEngineArgs(tx *sql.Tx, m engineArgsMove, argsKey, valuesKey string) error {
	argsValue, err := systemConfigValue(tx, argsKey)
	if err != nil {
		return err
	}
	valuesValue, err := systemConfigValue(tx, valuesKey)
	if err != nil {
		return err
	}
	args, values, ok := decodeEngineMaps(argsValue, valuesValue)
	if !ok || !m.move(args, values) {
		return nil
	}
	if err := setSystemConfigValue(tx, argsKey, encodeEngineMap(args)); err != nil {
		return err
	}
	return setSystemConfigValue(tx, valuesKey, encodeEngineMap(values))
}

type globalEngineFold struct {
	column, globalKey, beeKey string
	prepare                   func(map[string]string) map[string]string
	fold                      func(own, global map[string]string) bool
}

var globalEngineFolds = []globalEngineFold{
	{"engine_args", engineArgsGlobalKey, model.SystemConfigKeyEngineArgsBee, globalEngineArgs, foldEngineArgs},
	{"engine_models", engineModelsGlobalKey, model.SystemConfigKeyEngineModelsBee, ai.CleanEngineValues, foldEngineValues},
	{"engine_efforts", engineEffortsGlobalKey, model.SystemConfigKeyEngineEffortsBee, ai.CleanEngineValues, foldEngineValues},
}

func foldGlobalEngineSettings(tx *sql.Tx) error {
	for _, f := range globalEngineFolds {
		if err := foldGlobalEngineMap(tx, f); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`DELETE FROM bee_system_configs WHERE key IN (?, ?, ?)`,
		engineArgsGlobalKey, engineModelsGlobalKey, engineEffortsGlobalKey)
	return err
}

func foldGlobalEngineMap(tx *sql.Tx, f globalEngineFold) error {
	raw, err := systemConfigValue(tx, f.globalKey)
	if err != nil {
		return err
	}
	stored := map[string]string{}
	if !decodeEngineMap(raw, stored) {
		return nil
	}
	global := f.prepare(stored)
	if len(global) == 0 {
		return nil
	}
	if err := foldWorkerEngineMaps(tx, f, global); err != nil {
		return err
	}
	beeRaw, err := systemConfigValue(tx, f.beeKey)
	if err != nil {
		return err
	}
	bee := map[string]string{}
	if !decodeEngineMap(beeRaw, bee) || !f.fold(bee, global) {
		return nil
	}
	return setSystemConfigValue(tx, f.beeKey, encodeEngineMap(bee))
}

func foldWorkerEngineMaps(tx *sql.Tx, f globalEngineFold, global map[string]string) error {
	rows, err := tx.Query(fmt.Sprintf(`SELECT id, %s FROM bee_workers`, f.column))
	if err != nil {
		return err
	}
	var workers [][2]string
	for rows.Next() {
		var id, value string
		if err := rows.Scan(&id, &value); err != nil {
			rows.Close()
			return err
		}
		workers = append(workers, [2]string{id, value})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	update := fmt.Sprintf(`UPDATE bee_workers SET %s = ? WHERE id = ?`, f.column)
	for _, w := range workers {
		own := map[string]string{}
		if !decodeEngineMap(w[1], own) || !f.fold(own, global) {
			continue
		}
		if _, err := tx.Exec(update, encodeEngineMap(own), w[0]); err != nil {
			return err
		}
	}
	return nil
}

func globalEngineArgs(stored map[string]string) map[string]string {
	if _, err := ai.ParseEngineArgs(stored); err != nil {
		return nil
	}
	args := make(map[string]string, len(stored))
	for engine, value := range stored {
		if engine != "" && strings.TrimSpace(value) != "" {
			args[engine] = value
		}
	}
	return args
}

func foldEngineArgs(own, global map[string]string) bool {
	for engine, args := range global {
		if rest := own[engine]; strings.TrimSpace(rest) != "" {
			args += " " + rest
		}
		own[engine] = args
	}
	return len(global) > 0
}

func foldEngineValues(own, global map[string]string) bool {
	changed := false
	for engine, value := range global {
		if strings.TrimSpace(own[engine]) == "" {
			own[engine] = value
			changed = true
		}
	}
	return changed
}

func setSystemConfigValue(tx *sql.Tx, key, value string) error {
	_, err := tx.Exec(`INSERT INTO bee_system_configs (key, value, updated_at) VALUES (?, ?, ?)
         ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, time.Now().UnixMilli())
	return err
}

func systemConfigValue(tx *sql.Tx, key string) (string, error) {
	var value string
	err := tx.QueryRow(`SELECT value FROM bee_system_configs WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

func decodeEngineMaps(argsJSON, valuesJSON string) (args, values map[string]string, ok bool) {
	args, values = map[string]string{}, map[string]string{}
	if !decodeEngineMap(argsJSON, args) || !decodeEngineMap(valuesJSON, values) {
		return nil, nil, false
	}
	return args, values, len(args) > 0
}

func decodeEngineMap(raw string, into map[string]string) bool {
	if raw == "" {
		return true
	}
	return json.Unmarshal([]byte(raw), &into) == nil
}

func encodeEngineMap(entries map[string]string) string {
	b, _ := json.Marshal(entries)
	return string(b)
}
