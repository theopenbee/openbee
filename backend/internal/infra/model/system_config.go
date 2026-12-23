package model

// SystemConfig is a global key/value system setting.
type SystemConfig struct {
	Key       string `db:"key"`
	Value     string `db:"value"`
	UpdatedAt int64  `db:"updated_at"`
}

// SystemConfigKeyDefaultEngine is the key for the default bee engine.
const SystemConfigKeyDefaultEngine = "default_engine"

// SystemConfigKeyEngineArgsGlobal is the key for global engine args (applied to all workers).
const SystemConfigKeyEngineArgsGlobal = "engine_args_global"

// SystemConfigKeyEngineArgsBee is the key for bee-level engine args.
const SystemConfigKeyEngineArgsBee = "engine_args_bee"

const SystemConfigKeyEngineModelsGlobal = "engine_models_global"

const SystemConfigKeyEngineModelsBee = "engine_models_bee"

const SystemConfigKeyOnboardingSkipped = "onboarding_skipped"

const SystemConfigKeyDataCleanupEnabled = "data_cleanup_enabled"

const SystemConfigKeyDataCleanupRetentionDays = "data_cleanup_retention_days"
