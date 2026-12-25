package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/theopenbee/openbee/internal/infra/model"
)

type WorkerStore struct {
	db *sql.DB
}

func NewWorkerStore(db *sql.DB) *WorkerStore {
	return &WorkerStore{db: db}
}

func (s *WorkerStore) Create(w model.Worker) (model.Worker, error) {
	if w.ID == "" {
		w.ID = uuid.New().String()
	}
	w.Status = model.WorkerStatusIdle
	w.CreatedAt = time.Now().UnixMilli()
	w.UpdatedAt = w.CreatedAt

	if w.EngineArgs == "" {
		w.EngineArgs = "{}"
	}
	if w.EngineModels == "" {
		w.EngineModels = "{}"
	}
	if w.EngineEfforts == "" {
		w.EngineEfforts = "{}"
	}
	_, err := s.db.Exec(
		`INSERT INTO bee_workers (id, name, description, constraints, work_dir, engine, engine_args, engine_models, engine_efforts, status, permission_scopes, avatar, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		w.ID, w.Name, w.Description, w.Constraints, w.WorkDir, w.Engine,
		w.EngineArgs, w.EngineModels, w.EngineEfforts, w.Status, w.PermissionScopes, w.Avatar, w.CreatedAt, w.UpdatedAt,
	)
	if err != nil {
		return model.Worker{}, fmt.Errorf("insert worker: %w", err)
	}
	return w, nil
}

const workerColumns = `id, name, description, constraints, work_dir, engine, engine_args, engine_models, engine_efforts, status, permission_scopes, avatar, created_at, updated_at`

func scanWorker(scanner interface{ Scan(...any) error }) (model.Worker, error) {
	var w model.Worker
	err := scanner.Scan(
		&w.ID, &w.Name, &w.Description, &w.Constraints,
		&w.WorkDir, &w.Engine, &w.EngineArgs, &w.EngineModels, &w.EngineEfforts, &w.Status, &w.PermissionScopes, &w.Avatar, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return model.Worker{}, err
	}
	return w, nil
}

func (s *WorkerStore) ListByName(name string) ([]model.Worker, error) {
	rows, err := s.db.Query(
		`SELECT `+workerColumns+` FROM bee_workers
		 WHERE LOWER(name) = LOWER(?)
		 ORDER BY created_at ASC, ROWID ASC`,
		name,
	)
	if err != nil {
		return nil, fmt.Errorf("list workers by name: %w", err)
	}
	defer rows.Close()
	return scanWorkers(rows)
}

func (s *WorkerStore) ExistsByName(name, excludeID string) (bool, error) {
	var exists int
	err := s.db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM bee_workers WHERE LOWER(name) = LOWER(?) AND id != ?)`,
		name, excludeID,
	).Scan(&exists)
	return exists == 1, err
}

// When names collide, the earliest-created worker is returned.
func (s *WorkerStore) GetByName(name string) (model.Worker, error) {
	row := s.db.QueryRow(
		`SELECT `+workerColumns+` FROM bee_workers
		 WHERE LOWER(name) = LOWER(?)
		 ORDER BY created_at ASC, ROWID ASC
		 LIMIT 1`,
		name,
	)
	w, err := scanWorker(row)
	if err != nil {
		return model.Worker{}, fmt.Errorf("get worker by name: %w", err)
	}
	return w, nil
}

func (s *WorkerStore) GetByID(id string) (model.Worker, error) {
	row := s.db.QueryRow(`SELECT `+workerColumns+` FROM bee_workers WHERE id = ?`, id)
	w, err := scanWorker(row)
	if err != nil {
		return model.Worker{}, fmt.Errorf("get worker: %w", err)
	}
	return w, nil
}

func scanWorkers(rows *sql.Rows) ([]model.Worker, error) {
	var workers []model.Worker
	for rows.Next() {
		w, err := scanWorker(rows)
		if err != nil {
			return nil, err
		}
		workers = append(workers, w)
	}
	return workers, rows.Err()
}

func (s *WorkerStore) GetByIDs(ids []string) ([]model.Worker, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.db.Query(
		`SELECT `+workerColumns+` FROM bee_workers WHERE id IN (`+inPlaceholders(len(ids))+`)`,
		stringsToArgs(ids)...,
	)
	if err != nil {
		return nil, fmt.Errorf("get workers by ids: %w", err)
	}
	defer rows.Close()
	return scanWorkers(rows)
}

func (s *WorkerStore) List() ([]model.Worker, error) {
	rows, err := s.db.Query(`SELECT ` + workerColumns + ` FROM bee_workers ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list workers: %w", err)
	}
	defer rows.Close()
	return scanWorkers(rows)
}

func (s *WorkerStore) ListNames() ([]string, error) {
	rows, err := s.db.Query(`SELECT name FROM bee_workers`)
	if err != nil {
		return nil, fmt.Errorf("list worker names: %w", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

func (s *WorkerStore) ListAvatars() ([]string, error) {
	rows, err := s.db.Query(`SELECT avatar FROM bee_workers WHERE avatar != ''`)
	if err != nil {
		return nil, fmt.Errorf("list worker avatars: %w", err)
	}
	defer rows.Close()
	var avatars []string
	for rows.Next() {
		var avatar string
		if err := rows.Scan(&avatar); err != nil {
			return nil, err
		}
		avatars = append(avatars, avatar)
	}
	return avatars, rows.Err()
}

// WorkerFilter holds optional filter criteria for listing workers.
type WorkerFilter struct {
	Name string // case-insensitive partial match; empty means no filter
	ID   string // exact match; empty means no filter
}

// ListFiltered returns workers matching the filter with pagination, plus the total count.
func (s *WorkerStore) ListFiltered(ctx context.Context, filter WorkerFilter, limit, offset int) ([]model.Worker, int, error) {
	var b whereBuilder
	if filter.ID != "" {
		b.add("id = ?", filter.ID)
	}
	if filter.Name != "" {
		b.add("LOWER(name) LIKE LOWER(?)", "%"+filter.Name+"%")
	}
	where, args := b.build()

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bee_workers"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count workers: %w", err)
	}

	rows, err := s.db.QueryContext(ctx,
		"SELECT "+workerColumns+" FROM bee_workers"+where+" ORDER BY created_at DESC, rowid DESC LIMIT ? OFFSET ?",
		appendPaginationArgs(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list workers filtered: %w", err)
	}
	defer rows.Close()
	workers, err := scanWorkers(rows)
	return workers, total, err
}

func (s *WorkerStore) Update(w model.Worker) (model.Worker, error) {
	w.UpdatedAt = time.Now().UnixMilli()
	_, err := s.db.Exec(
		`UPDATE bee_workers SET name=?, description=?, constraints=?, work_dir=?, engine=?, engine_args=?, engine_models=?, engine_efforts=?, status=?, permission_scopes=?, avatar=?, updated_at=?
		 WHERE id=?`,
		w.Name, w.Description, w.Constraints, w.WorkDir, w.Engine,
		w.EngineArgs, w.EngineModels, w.EngineEfforts, w.Status, w.PermissionScopes, w.Avatar, w.UpdatedAt, w.ID,
	)
	if err != nil {
		return model.Worker{}, fmt.Errorf("update worker: %w", err)
	}
	return w, nil
}

func (s *WorkerStore) UpdateStatus(id string, status model.WorkerStatus) error {
	_, err := s.db.Exec(`UPDATE bee_workers SET status=?, updated_at=? WHERE id=?`, status, time.Now().UnixMilli(), id)
	return err
}

func (s *WorkerStore) UpdateEngine(id, engine string) error {
	_, err := s.db.Exec(`UPDATE bee_workers SET engine=?, updated_at=? WHERE id=?`, engine, time.Now().UnixMilli(), id)
	if err != nil {
		return fmt.Errorf("update worker engine: %w", err)
	}
	return nil
}

func (s *WorkerStore) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM bee_workers WHERE id=?`, id)
	return err
}

func (s *WorkerStore) CountByStatus() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT status, COUNT(*) FROM bee_workers GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
	}
	return counts, rows.Err()
}
