package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type migration struct {
	version int
	name    string
	sql     string
	run     func(tx *sql.Tx) error
}

var migrations = []migration{
	{
		version: 1,
		name:    "create_table_bee_workers",
		sql: `CREATE TABLE IF NOT EXISTS bee_workers (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	work_dir    TEXT NOT NULL,
	status      TEXT NOT NULL DEFAULT 'idle',
	description TEXT NOT NULL DEFAULT '',
	memory      TEXT NOT NULL DEFAULT '',
	created_at  INTEGER NOT NULL,
	updated_at  INTEGER NOT NULL
)`,
	},
	{
		version: 2,
		name:    "create_table_bee_executions",
		sql: `CREATE TABLE IF NOT EXISTS bee_executions (
	id             TEXT PRIMARY KEY,
	worker_id      TEXT,
	session_id     TEXT NOT NULL,
	status         TEXT NOT NULL DEFAULT 'pending',
	ai_process_pid INTEGER NOT NULL DEFAULT 0,
	trigger_input  TEXT NOT NULL DEFAULT '',
	result         TEXT NOT NULL DEFAULT '',
	log_path       TEXT NOT NULL DEFAULT '',
	started_at     INTEGER,
	completed_at   INTEGER
)`,
	},
	{
		version: 3,
		name:    "create_table_bee_platform_messages",
		sql: `CREATE TABLE IF NOT EXISTS bee_platform_messages (
	id              TEXT PRIMARY KEY,
	session_key     TEXT NOT NULL,
	platform        TEXT NOT NULL,
	content         TEXT NOT NULL,
	status          TEXT NOT NULL DEFAULT 'received',
	merged_into     TEXT NOT NULL DEFAULT '',
	platform_msg_id TEXT NOT NULL DEFAULT '',
	raw             TEXT NOT NULL DEFAULT '',
	received_at     INTEGER NOT NULL,
	created_at      INTEGER NOT NULL,
	updated_at      INTEGER NOT NULL,
	retry_count     INTEGER NOT NULL DEFAULT 0
)`,
	},
	{
		version: 4,
		name:    "create_table_bee_tasks",
		sql: `CREATE TABLE IF NOT EXISTS bee_tasks (
	id           TEXT PRIMARY KEY,
	message_id   TEXT NOT NULL REFERENCES bee_platform_messages(id),
	worker_id    TEXT NOT NULL REFERENCES bee_workers(id),
	instruction  TEXT NOT NULL,
	type         TEXT NOT NULL CHECK(type IN ('immediate','countdown','scheduled')),
	status       TEXT NOT NULL DEFAULT 'pending'
	                 CHECK(status IN ('pending','running','completed','failed','cancelled')),
	scheduled_at INTEGER,
	cron_expr    TEXT NOT NULL DEFAULT '',
	next_run_at  INTEGER,
	execution_id TEXT NOT NULL DEFAULT '',
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL
)`,
	},
	{
		version: 5,
		name:    "create_table_bee_session_contexts",
		sql: `CREATE TABLE IF NOT EXISTS bee_session_contexts (
	session_key  TEXT    NOT NULL,
	agent_id     TEXT    NOT NULL,
	session_id   TEXT    NOT NULL,
	updated_at   INTEGER NOT NULL,
	PRIMARY KEY (session_key, agent_id)
)`,
	},
	{
		version: 6,
		name:    "create_table_bee_local_sessions",
		sql: `CREATE TABLE IF NOT EXISTS bee_local_sessions (
	id         TEXT PRIMARY KEY,
	name       TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
)`,
	},
	{
		version: 7,
		name:    "create_table_bee_local_replies",
		sql: `CREATE TABLE IF NOT EXISTS bee_local_replies (
	id          TEXT PRIMARY KEY,
	session_key TEXT NOT NULL,
	content     TEXT NOT NULL,
	created_at  INTEGER NOT NULL
)`,
	},
	{
		version: 8,
		name:    "create_table_bee_memories",
		sql: `CREATE TABLE IF NOT EXISTS bee_memories (
	id         TEXT PRIMARY KEY,
	scope      TEXT NOT NULL,
	key        TEXT NOT NULL,
	value      TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	UNIQUE(scope, key)
)`,
	},
	{
		version: 9,
		name:    "create_index_executions_worker_id",
		sql:     `CREATE INDEX IF NOT EXISTS idx_executions_worker_id ON bee_executions(worker_id)`,
	},
	{
		version: 10,
		name:    "create_index_executions_session_id",
		sql:     `CREATE INDEX IF NOT EXISTS idx_executions_session_id ON bee_executions(session_id)`,
	},
	{
		version: 11,
		name:    "create_index_platform_messages_session",
		sql:     `CREATE INDEX IF NOT EXISTS idx_platform_messages_session ON bee_platform_messages(session_key, received_at DESC)`,
	},
	{
		version: 12,
		name:    "create_index_platform_messages_platform_msg_id",
		sql:     `CREATE UNIQUE INDEX IF NOT EXISTS idx_platform_messages_platform_msg_id ON bee_platform_messages(platform_msg_id) WHERE platform_msg_id != ''`,
	},
	{
		version: 13,
		name:    "create_index_tasks_status_type",
		sql:     `CREATE INDEX IF NOT EXISTS idx_tasks_status_type ON bee_tasks(status, type)`,
	},
	{
		version: 14,
		name:    "create_index_tasks_message_id",
		sql:     `CREATE INDEX IF NOT EXISTS idx_tasks_message_id ON bee_tasks(message_id)`,
	},
	{
		version: 15,
		name:    "create_index_tasks_worker_id",
		sql:     `CREATE INDEX IF NOT EXISTS idx_tasks_worker_id ON bee_tasks(worker_id)`,
	},
	{
		version: 16,
		name:    "create_index_local_replies_session_key",
		sql:     `CREATE INDEX IF NOT EXISTS idx_local_replies_session_key ON bee_local_replies(session_key)`,
	},
	{
		version: 17,
		name:    "create_table_bee_outbound_messages",
		sql: `CREATE TABLE IF NOT EXISTS bee_outbound_messages (
	id              TEXT PRIMARY KEY,
	session_key     TEXT NOT NULL,
	platform        TEXT NOT NULL,
	content         TEXT NOT NULL DEFAULT '',
	media_path      TEXT NOT NULL DEFAULT '',
	status          TEXT NOT NULL DEFAULT 'sent' CHECK(status IN ('sent','failed')),
	platform_msg_id TEXT NOT NULL DEFAULT '',
	source_type     TEXT NOT NULL DEFAULT '' CHECK(source_type IN ('','bee','worker','system')),
	source_id       TEXT NOT NULL DEFAULT '',
	inbound_msg_id  TEXT NOT NULL DEFAULT '',
	error           TEXT NOT NULL DEFAULT '',
	retry_count     INTEGER NOT NULL DEFAULT 0,
	sent_at         INTEGER NOT NULL,
	created_at      INTEGER NOT NULL
)`,
	},
	{
		version: 18,
		name:    "create_index_outbound_session_key_sent_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_outbound_session_key_sent_at ON bee_outbound_messages(session_key, sent_at DESC)`,
	},
	{
		version: 19,
		name:    "create_index_outbound_platform_sent_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_outbound_platform_sent_at ON bee_outbound_messages(platform, sent_at DESC)`,
	},
	{
		version: 20,
		name:    "create_index_outbound_source_id_sent_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_outbound_source_id_sent_at ON bee_outbound_messages(source_id, sent_at DESC) WHERE source_id != ''`,
	},
	{
		version: 21,
		name:    "migrate_local_replies_to_outbound_messages",
		sql: `INSERT OR IGNORE INTO bee_outbound_messages (id, session_key, platform, content, status, sent_at, created_at)
SELECT id, session_key, 'local', content, 'sent', created_at, created_at
FROM bee_local_replies`,
	},
	{
		version: 22,
		name:    "create_table_bee_departments",
		sql: `CREATE TABLE IF NOT EXISTS bee_departments (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    parent_id  TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
)`,
	},
	{
		version: 23,
		name:    "create_index_departments_parent_id",
		sql:     `CREATE INDEX IF NOT EXISTS idx_departments_parent_id ON bee_departments(parent_id)`,
	},
	{
		version: 24,
		name:    "create_table_bee_worker_departments",
		sql: `CREATE TABLE IF NOT EXISTS bee_worker_departments (
    worker_id     TEXT NOT NULL REFERENCES bee_workers(id),
    department_id TEXT NOT NULL REFERENCES bee_departments(id),
    created_at    INTEGER NOT NULL,
    PRIMARY KEY (worker_id, department_id)
)`,
	},
	{
		version: 25,
		name:    "create_index_worker_depts_worker",
		sql:     `CREATE INDEX IF NOT EXISTS idx_worker_depts_worker ON bee_worker_departments(worker_id)`,
	},
	{
		version: 26,
		name:    "create_index_worker_depts_dept",
		sql:     `CREATE INDEX IF NOT EXISTS idx_worker_depts_dept ON bee_worker_departments(department_id)`,
	},
	{
		version: 27,
		name:    "deprecate_bee_local_sessions",
		sql: `-- bee_local_sessions is deprecated. Local chat now uses the fixed
-- session_key "local:default" and no longer reads or writes this table.
-- The table is preserved for historical data only.
SELECT 1`,
	},
	{
		version: 28,
		name:    "create_index_workers_name_lower",
		sql:     `CREATE INDEX IF NOT EXISTS idx_workers_name_lower ON bee_workers (LOWER(name))`,
	},
	{
		version: 29,
		name:    "migrate_bee_session_contexts_to_engine_keyed_schema",
		sql: `CREATE TABLE bee_session_contexts_new (
	session_key TEXT NOT NULL,
	agent_id    TEXT NOT NULL,
	engine      TEXT NOT NULL,
	session_id  TEXT NOT NULL,
	updated_at  INTEGER NOT NULL,
	PRIMARY KEY (session_key, agent_id, engine)
);
INSERT INTO bee_session_contexts_new (session_key, agent_id, engine, session_id, updated_at)
SELECT session_key, agent_id, 'claude', session_id, updated_at
FROM bee_session_contexts;
DROP TABLE bee_session_contexts;
ALTER TABLE bee_session_contexts_new RENAME TO bee_session_contexts;`,
	},
	{
		version: 30,
		name:    "add_permission_scopes_to_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN permission_scopes TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 31,
		name:    "drop_retry_count_from_platform_messages",
		sql:     `ALTER TABLE bee_platform_messages DROP COLUMN retry_count`,
	},
	{
		version: 32,
		name:    "create_index_executions_started_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_executions_started_at ON bee_executions(started_at)`,
	},
	{
		version: 33,
		name:    "create_index_platform_messages_received_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_platform_messages_received_at ON bee_platform_messages(received_at)`,
	},
	{
		version: 34,
		name:    "create_index_outbound_messages_sent_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_outbound_messages_sent_at ON bee_outbound_messages(sent_at)`,
	},
	{
		version: 35,
		name:    "create_bee_env_configs_table",
		sql: `
        CREATE TABLE IF NOT EXISTS bee_env_configs (
            id          TEXT PRIMARY KEY,
            scope       TEXT NOT NULL,
            scope_id    TEXT,
            key         TEXT NOT NULL,
            enc_value   TEXT NOT NULL,
            masked      TEXT NOT NULL,
            created_at  INTEGER NOT NULL,
            updated_at  INTEGER NOT NULL,
            UNIQUE(scope, scope_id, key)
        );
        CREATE INDEX IF NOT EXISTS idx_bee_env_configs_scope
            ON bee_env_configs(scope, scope_id);
    `,
	},
	{
		version: 36,
		name:    "add_engine_to_bee_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN engine TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 37,
		name:    "create_bee_system_configs_table",
		sql: `
        CREATE TABLE IF NOT EXISTS bee_system_configs (
            key        TEXT PRIMARY KEY,
            value      TEXT NOT NULL,
            updated_at INTEGER NOT NULL
        );
    `,
	},
	{
		version: 38,
		name:    "seed_system_configs_defaults",
		sql: `
        INSERT OR IGNORE INTO bee_system_configs (key, value, updated_at)
        VALUES ('default_engine', 'claude', CAST(strftime('%s', 'now') AS INTEGER) * 1000);
    `,
	},
	{
		version: 39,
		name:    "rename_bee_workers_memory_to_constraints",
		sql:     `ALTER TABLE bee_workers RENAME COLUMN memory TO constraints`,
	},
	{
		version: 40,
		name:    "rename_bee_memories_to_bee_constraints",
		sql: `
        CREATE TABLE IF NOT EXISTS bee_constraints (
            id         TEXT PRIMARY KEY,
            scope      TEXT NOT NULL,
            key        TEXT NOT NULL,
            value      TEXT NOT NULL,
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL,
            UNIQUE(scope, key)
        );
        INSERT INTO bee_constraints (id, scope, key, value, created_at, updated_at)
        SELECT id, scope, key, value, created_at, updated_at FROM bee_memories;
        DROP TABLE bee_memories;
    `,
	},
	{
		version: 41,
		name:    "create_bee_token_stats",
		sql: `
        CREATE TABLE IF NOT EXISTS bee_token_stats (
            id                    TEXT    PRIMARY KEY,
            session_id            TEXT    NOT NULL,
            agent_type            TEXT    NOT NULL,
            model                 TEXT    NOT NULL,
            input_tokens          INTEGER NOT NULL DEFAULT 0,
            output_tokens         INTEGER NOT NULL DEFAULT 0,
            cache_creation_tokens INTEGER NOT NULL DEFAULT 0,
            cache_read_tokens     INTEGER NOT NULL DEFAULT 0,
            total_tokens          INTEGER NOT NULL DEFAULT 0,
            synced_at             INTEGER NOT NULL
        );
        CREATE UNIQUE INDEX IF NOT EXISTS idx_bee_token_stats_session_model
            ON bee_token_stats(session_id, model);
        CREATE INDEX IF NOT EXISTS idx_bee_token_stats_session_id
            ON bee_token_stats(session_id);
    `,
	},
	{
		version: 42,
		name:    "add_engine_to_bee_executions",
		sql:     `ALTER TABLE bee_executions ADD COLUMN engine TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 43,
		name:    "idx_executions_completed_at",
		sql:     `CREATE INDEX IF NOT EXISTS idx_executions_completed_at ON bee_executions(completed_at)`,
	},
	{
		version: 44,
		name:    "add_engine_args_to_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN engine_args TEXT NOT NULL DEFAULT '{}'`,
	},
	{
		version: 45,
		name:    "add_task_id_to_executions_and_backfill",
		sql: `ALTER TABLE bee_executions ADD COLUMN task_id TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_executions_task_id ON bee_executions(task_id);
UPDATE bee_executions
   SET task_id = (SELECT t.id FROM bee_tasks t WHERE t.execution_id = bee_executions.id)
 WHERE EXISTS (SELECT 1 FROM bee_tasks t WHERE t.execution_id = bee_executions.id);`,
	},
	{
		version: 46,
		name:    "drop_execution_id_from_tasks",
		sql:     `ALTER TABLE bee_tasks DROP COLUMN execution_id`,
	},
	{
		version: 47,
		name:    "create_rbac_tables_and_seed_roles",
		sql: `
CREATE TABLE IF NOT EXISTS bee_users (
    id            TEXT PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name  TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','disabled')),
    created_by    TEXT NOT NULL DEFAULT '',
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS bee_roles (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    is_system   INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS bee_role_permissions (
    role_id    TEXT NOT NULL REFERENCES bee_roles(id) ON DELETE CASCADE,
    permission TEXT NOT NULL,
    PRIMARY KEY (role_id, permission)
);
CREATE TABLE IF NOT EXISTS bee_user_roles (
    user_id    TEXT NOT NULL REFERENCES bee_users(id) ON DELETE CASCADE,
    role_id    TEXT NOT NULL REFERENCES bee_roles(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, role_id)
);
INSERT OR IGNORE INTO bee_roles (id, name, description, is_system, created_at, updated_at) VALUES
    ('sysrole_superadmin', 'roles.superadmin.name', 'roles.superadmin.description', 1, CAST(strftime('%s','now') AS INTEGER)*1000, CAST(strftime('%s','now') AS INTEGER)*1000);
INSERT OR IGNORE INTO bee_role_permissions (role_id, permission) VALUES
    ('sysrole_superadmin', '*');
`,
	},
	{
		version: 48,
		name:    "rename_stats_read_to_dashboard_read",
		sql: `
UPDATE bee_role_permissions SET permission = 'dashboard:read' WHERE permission = 'stats:read';
`,
	},
	{
		version: 49,
		name:    "add_password_changed_at_to_bee_users",
		sql:     `ALTER TABLE bee_users ADD COLUMN password_changed_at INTEGER NOT NULL DEFAULT 0`,
	},
	{
		version: 50,
		name:    "create_table_bee_session_key_claims",
		sql: `CREATE TABLE IF NOT EXISTS bee_session_key_claims (
	from_key   TEXT PRIMARY KEY,
	to_key     TEXT NOT NULL,
	claimed_at INTEGER NOT NULL
)`,
	},
	{
		version: 51,
		name:    "add_session_target_to_bee_tasks",
		sql: `ALTER TABLE bee_tasks ADD COLUMN session_key TEXT NOT NULL DEFAULT '';
ALTER TABLE bee_tasks ADD COLUMN platform TEXT NOT NULL DEFAULT '';
UPDATE bee_tasks
   SET session_key = (SELECT pm.session_key FROM bee_platform_messages pm WHERE pm.id = bee_tasks.message_id),
       platform    = (SELECT pm.platform FROM bee_platform_messages pm WHERE pm.id = bee_tasks.message_id)
 WHERE EXISTS (SELECT 1 FROM bee_platform_messages pm WHERE pm.id = bee_tasks.message_id);
CREATE INDEX IF NOT EXISTS idx_tasks_session_key ON bee_tasks(session_key);`,
	},
	{
		version: 52,
		name:    "create_table_bee_plugin_settings",
		sql: `CREATE TABLE IF NOT EXISTS bee_plugin_settings (
	id         TEXT PRIMARY KEY,
	enabled    INTEGER NOT NULL DEFAULT 0,
	bot_name   TEXT NOT NULL DEFAULT '',
	config     TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL
)`,
	},
	{
		version: 53,
		name:    "drop_rbac_tables_and_keep_single_admin",
		sql: `
DELETE FROM bee_users WHERE id <> COALESCE(
    (SELECT u.id FROM bee_users u JOIN bee_user_roles ur ON ur.user_id = u.id
      WHERE ur.role_id = 'sysrole_superadmin' AND u.status = 'active'
      ORDER BY u.created_at, u.id LIMIT 1),
    (SELECT id FROM bee_users WHERE status = 'active' ORDER BY created_at, id LIMIT 1),
    (SELECT id FROM bee_users ORDER BY created_at, id LIMIT 1)
);
DROP TABLE IF EXISTS bee_user_roles;
DROP TABLE IF EXISTS bee_role_permissions;
DROP TABLE IF EXISTS bee_roles;
ALTER TABLE bee_users DROP COLUMN status;
ALTER TABLE bee_users DROP COLUMN created_by;
`,
	},
	{
		version: 54,
		name:    "add_sender_type_to_platform_messages",
		sql:     `ALTER TABLE bee_platform_messages ADD COLUMN sender_type TEXT NOT NULL DEFAULT 'user'`,
	},
	{
		version: 55,
		name:    "add_kind_payload_to_outbound_messages",
		sql: `ALTER TABLE bee_outbound_messages ADD COLUMN kind TEXT NOT NULL DEFAULT 'message';
ALTER TABLE bee_outbound_messages ADD COLUMN payload TEXT NOT NULL DEFAULT '';`,
	},
	{
		version: 56,
		name:    "create_table_bee_local_reads",
		sql: `CREATE TABLE IF NOT EXISTS bee_local_reads (
	user_id         TEXT NOT NULL,
	conversation_id TEXT NOT NULL,
	last_read_at    INTEGER NOT NULL,
	PRIMARY KEY (user_id, conversation_id)
)`,
	},
	{
		version: 57,
		name:    "split_local_worker_sessions",
		sql: `UPDATE OR IGNORE bee_session_contexts
   SET session_key = session_key || ':worker:' || agent_id
 WHERE session_key LIKE 'local:%'
   AND instr(substr(session_key, 7), ':') = 0
   AND session_key <> 'local:default'
   AND agent_id <> 'bee';
UPDATE bee_tasks
   SET session_key = session_key || ':worker:' || worker_id
 WHERE platform = 'local'
   AND session_key LIKE 'local:%'
   AND instr(substr(session_key, 7), ':') = 0
   AND session_key <> 'local:default'
   AND worker_id <> ''
   AND type IN ('countdown', 'scheduled')
   AND status = 'pending';
UPDATE bee_outbound_messages
   SET content = substr(content, (SELECT length(w.name) FROM bee_workers w WHERE w.id = bee_outbound_messages.source_id) + 2)
 WHERE platform = 'local'
   AND source_type = 'worker'
   AND EXISTS (SELECT 1 FROM bee_workers w
                WHERE w.id = bee_outbound_messages.source_id
                  AND substr(bee_outbound_messages.content, 1, length(w.name) + 1) = w.name || char(10));`,
	},
	{
		version: 58,
		name:    "seed_local_bee_read_marks",
		sql: `INSERT INTO bee_local_reads (user_id, conversation_id, last_read_at)
SELECT DISTINCT substr(session_key, 7), 'bee', CAST(ROUND((julianday('now') - 2440587.5) * 86400000) AS INTEGER)
  FROM (SELECT session_key FROM bee_platform_messages
        UNION
        SELECT session_key FROM bee_outbound_messages)
 WHERE substr(session_key, 1, 6) = 'local:'
   AND length(session_key) > 6
   AND instr(substr(session_key, 7), ':') = 0
   AND session_key <> 'local:default'
ON CONFLICT(user_id, conversation_id) DO UPDATE
   SET last_read_at = MAX(last_read_at, excluded.last_read_at)`,
	},
	{
		version: 59,
		name:    "drop_departments",
		sql: `DROP TABLE IF EXISTS bee_worker_departments;
DROP TABLE IF EXISTS bee_departments;
DELETE FROM bee_env_configs WHERE scope = 'department';
UPDATE bee_workers
   SET permission_scopes = trim(replace(',' || replace(permission_scopes, ' ', '') || ',', ',read:departments,', ','), ',')
 WHERE ',' || replace(permission_scopes, ' ', '') || ',' LIKE '%,read:departments,%';`,
	},
	{
		version: 60,
		name:    "drop_legacy_local_chat_tables",
		sql: `DROP TABLE IF EXISTS bee_local_replies;
DROP TABLE IF EXISTS bee_local_sessions;`,
	},
	{
		version: 61,
		name:    "add_engine_models_to_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN engine_models TEXT NOT NULL DEFAULT '{}'`,
	},
	{
		version: 62,
		name:    "move_model_args_to_engine_models",
		run:     moveModelArgs,
	},
	{
		version: 63,
		name:    "add_execution_id_to_outbound_messages",
		sql:     `ALTER TABLE bee_outbound_messages ADD COLUMN execution_id TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 64,
		name:    "add_buttons_to_outbound_messages",
		sql: `ALTER TABLE bee_outbound_messages ADD COLUMN buttons TEXT NOT NULL DEFAULT '';
ALTER TABLE bee_outbound_messages ADD COLUMN button_choice INTEGER;`,
	},
	{
		version: 65,
		name:    "add_session_key_and_instruction_to_executions",
		sql: `ALTER TABLE bee_executions ADD COLUMN session_key TEXT NOT NULL DEFAULT '';
ALTER TABLE bee_executions ADD COLUMN instruction TEXT NOT NULL DEFAULT '';`,
	},
	{
		version: 66,
		name:    "add_avatar_to_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN avatar TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 67,
		name:    "add_ui_state_to_outbound_messages",
		sql:     `ALTER TABLE bee_outbound_messages ADD COLUMN ui_state TEXT NOT NULL DEFAULT ''`,
	},
	{
		version: 68,
		name:    "create_table_bee_observations",
		sql: `CREATE TABLE IF NOT EXISTS bee_observations (
	id              TEXT PRIMARY KEY,
	platform        TEXT NOT NULL,
	chat_id         TEXT NOT NULL,
	chat_name       TEXT NOT NULL DEFAULT '',
	sender_id       TEXT NOT NULL,
	sender_name     TEXT NOT NULL DEFAULT '',
	platform_msg_id TEXT NOT NULL DEFAULT '',
	content         TEXT NOT NULL,
	context         TEXT NOT NULL DEFAULT '',
	observed_at     INTEGER NOT NULL,
	created_at      INTEGER NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_observations_platform_msg_id ON bee_observations(platform_msg_id) WHERE platform_msg_id != '';
CREATE INDEX IF NOT EXISTS idx_observations_observed_at ON bee_observations(observed_at);
CREATE INDEX IF NOT EXISTS idx_observations_chat_observed_at ON bee_observations(platform, chat_id, observed_at);`,
	},
	{
		version: 69,
		name:    "add_engine_efforts_to_workers",
		sql:     `ALTER TABLE bee_workers ADD COLUMN engine_efforts TEXT NOT NULL DEFAULT '{}'`,
	},
	{
		version: 70,
		name:    "move_effort_args_to_engine_efforts",
		run:     moveEffortArgs,
	},
	{
		version: 71,
		name:    "fold_global_engine_settings_into_workers_and_bee",
		run:     foldGlobalEngineSettings,
	},
	{
		version: 72,
		name:    "fold_global_envs_into_workers_and_bee",
		run:     foldGlobalEnvs,
	},
}

type whereBuilder struct {
	clauses []string
	args    []any
}

func (b *whereBuilder) add(clause string, arg any) {
	b.clauses = append(b.clauses, clause)
	b.args = append(b.args, arg)
}

func (b *whereBuilder) build() (string, []any) {
	if len(b.clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(b.clauses, " AND "), b.args
}

// stringsToArgs converts a string slice to a []any slice for use as SQL query arguments.
func stringsToArgs(ss []string) []any {
	args := make([]any, len(ss))
	for i, s := range ss {
		args[i] = s
	}
	return args
}

// appendPaginationArgs appends limit and offset to a safe copy of args.
func appendPaginationArgs(args []any, limit, offset int) []any {
	return append(args[:len(args):len(args)], limit, offset)
}

// inPlaceholders returns n comma-separated "?" for SQL IN clauses, e.g. inPlaceholders(3) == "?,?,?".
func inPlaceholders(n int) string {
	if n == 0 {
		return ""
	}
	ph := strings.Repeat("?,", n)
	return ph[:len(ph)-1]
}

func InitDB(dbPath string) (*sql.DB, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS bee_migrations (
		version    INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		applied_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`); err != nil {
		return err
	}
	return applyMigrations(db, migrations)
}

func applyMigrations(db *sql.DB, migrations []migration) error {
	for _, m := range migrations {
		var count int
		err := db.QueryRow(`SELECT COUNT(*) FROM bee_migrations WHERE version = ?`, m.version).Scan(&count)
		if err != nil {
			return fmt.Errorf("checking migration %d: %w", m.version, err)
		}
		if count > 0 {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin tx for migration %d: %w", m.version, err)
		}
		if m.sql != "" {
			if _, err = tx.Exec(m.sql); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %d %q: %w", m.version, m.name, err)
			}
		}
		if m.run != nil {
			if err = m.run(tx); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %d %q: %w", m.version, m.name, err)
			}
		}
		if _, err = tx.Exec(`INSERT INTO bee_migrations (version, name) VALUES (?, ?)`, m.version, m.name); err != nil {
			tx.Rollback()
			return fmt.Errorf("recording migration %d: %w", m.version, err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}
	return nil
}
