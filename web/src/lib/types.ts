export type WorkerStatus = "idle" | "working" | "error"

export type AvatarStatus = WorkerStatus | "thinking" | "queued"

export interface Worker {
  id: string
  name: string
  description: string
  constraints: string
  work_dir: string
  engine: Engine
  engine_args?: Record<string, string>
  engine_models?: Record<string, string>
  engine_efforts?: Record<string, string>
  permission_scopes?: string
  avatar?: string
  status: WorkerStatus
  created_at: number
  updated_at: number
}

export type ConversationId = "bee" | `worker:${string}`

export interface ChatSender {
  type: "user" | "bee" | "worker" | "system"
  id?: string
}

export interface HandoffInfo {
  worker_id: string
  task_id: string
  task_type: "immediate" | "countdown" | "scheduled"
  cron_expr?: string
  scheduled_at?: number
  conversation_id: ConversationId
  run?: ExecutionSummary
}

export type ExecutionStatus = "running" | "completed" | "failed"

export interface ExecutionSummary {
  id: string
  status: ExecutionStatus
  started_at: number
  completed_at?: number | null
}

export type ToolKind = "command" | "read" | "edit" | "search" | "web" | "message" | "other"

export type ToolStatus = "running" | "done" | "error"

export interface TextStep {
  type: "text" | "thinking" | "error"
  text: string
}

export interface ToolStep {
  type: "tool"
  kind: ToolKind
  name: string
  summary?: string
  output?: string
  diff?: string
  status: ToolStatus
  duration_ms?: number
}

export type ExecutionStep = TextStep | ToolStep

export type StepsError = "" | "transcript_unsupported" | "engine_unavailable" | "transcript_failed" | "log_missing"

export type StorageKey =
  | "execution_logs"
  | "chat_uploads"
  | "channel_media"
  | "database"
  | "workers"
  | "plugins"
  | "other"

export interface StorageItem {
  key: StorageKey
  bytes: number
  cleanable: boolean
}

export interface StorageUsage {
  home: string
  total_bytes: number
  items: StorageItem[]
}

export interface StorageCleanup {
  enabled: boolean
  retention_days: number
}

export interface StorageCleanupResult {
  files: number
  bytes: number
}

export interface ExecutionUsage {
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_creation_tokens: number
  total_tokens: number
}

export interface ExecutionDetail extends ExecutionSummary {
  task_id: string
  worker_id: string
  engine: string
  instruction: string
  error: string
  steps: ExecutionStep[]
  steps_error: StepsError
  usage?: ExecutionUsage
  runs?: ExecutionSummary[]
}

export type ChatMessageKind = "message" | "handoff" | "reset"

export interface ChatButton {
  label: string
  style?: "danger"
}

export interface ChatMessage {
  id: string
  sender: ChatSender
  kind: ChatMessageKind
  handoff?: HandoffInfo
  content: string
  media_paths?: string[]
  ts: number
  execution_id?: string
  buttons?: ChatButton[]
  choice?: number
  ui_state?: Record<string, UiBlockState>
  pending?: boolean
}

export interface UiBlockState {
  checked?: boolean[]
  values?: Record<string, string>
}

export type RunPhase = "thinking" | "working"

export interface ConversationActivity {
  state: "idle" | "queued" | "running"
  queued_ahead?: number
  execution_id?: string
  phase?: RunPhase
}

export interface WorkerTask {
  id: string
  instruction: string
  type: string
  status: string
  platform: string
  cron_expr?: string
  scheduled_at?: number | null
  next_run_at?: number | null
  created_at: number
  last_run?: ExecutionSummary | null
}

export interface ConversationSummary {
  id: ConversationId
  kind: "bee" | "worker"
  worker_id?: string
  last_message?: {
    sender: ChatSender
    kind: ChatMessageKind
    preview: string
    media_paths?: string[]
    handoff_worker_id?: string
    ts: number
  }
  unread: number
  activity: ConversationActivity
}

export interface ActiveTask {
  id: string
  instruction: string
  type: string
}

export interface ConversationMessagesResponse {
  messages: ChatMessage[]
  has_more: boolean
}

export type EnvScope = "bee" | "worker"

export interface ModelsOwner {
  scope: EnvScope
  id: string
}

// Matches the backend constant defaultBeeID in internal/domain/bee/bee_process.go.
export const DEFAULT_BEE_ID = "default"

// Mirror model.SystemConfigKey* in Go — keep in sync.
export const SYSTEM_CONFIG_KEY_DEFAULT_ENGINE = "default_engine"
export const SYSTEM_CONFIG_KEY_ENGINE_ARGS_BEE = "engine_args_bee"
export const SYSTEM_CONFIG_KEY_ENGINE_MODELS_BEE = "engine_models_bee"
export const SYSTEM_CONFIG_KEY_ENGINE_EFFORTS_BEE = "engine_efforts_bee"

export type Engine = string

export interface EngineChoice {
  id: Engine
  name: string
  icon?: string
}

export interface EngineModel {
  id: string
  name?: string
  efforts?: string[]
  default_effort?: string
}

export interface EngineModelCatalog {
  models: EngineModel[]
  efforts?: string[]
}

export function newWorkerEngine(systemDefault: string | undefined, enabled: readonly Engine[]): Engine {
  return enabled.find((engine) => engine === systemDefault) ?? enabled[0] ?? ""
}

export function availableEngine(engine: Engine, enabled: readonly Engine[]): Engine {
  return enabled.includes(engine) ? engine : (enabled[0] ?? engine)
}

export interface EnvConfig {
  id: string
  scope: EnvScope
  scope_id: string | null
  key: string
  masked: string
  created_at: number
  updated_at: number
}

export interface EngineInfo {
  id: Engine
  name: LocalizedText
  icon?: string
}

export interface AppConfig {
  language: string
  enabled_engines: Engine[]
  engines: EngineInfo[]
}

export interface ServerVersion {
  version: string
  bundled: boolean
}

export interface OnboardingStatus {
  pending: boolean
}

export interface SetupStatus {
  initialized: boolean
}

export interface TokenResponse {
  access_token: string
  refresh_token: string
  expires_in: number
}

export type LocalizedText = Record<string, string>

export type PluginType = "channel" | "engine" | "avatar"

export interface AvatarPack {
  id: string
  name: LocalizedText
  avatars: string[]
}

export type PluginState = "not_configured" | "disabled" | "starting" | "running" | "ready" | "retrying" | "failed"

export type PluginFieldType = "string" | "secret" | "bool" | "int" | "list"

export interface PluginConfigField {
  key: string
  type: PluginFieldType
  required?: boolean
  default?: unknown
  random_default?: boolean
  label?: LocalizedText
  help?: LocalizedText
}

export interface PluginStatus {
  id: string
  type: PluginType
  package?: string
  source: string
  version?: string
  path: string
  name: LocalizedText
  description?: LocalizedText
  enabled: boolean
  bot_name: string
  state: PluginState
  error?: string
  has_setup: boolean
  icon?: string
}

export interface PluginDetail extends PluginStatus {
  config: Record<string, unknown>
  fields: PluginConfigField[]
  setup_label?: LocalizedText
}

export interface CatalogVocab {
  id: string
  name: LocalizedText
}

export interface CatalogPlugin {
  category: string
  id: string
  package: string
  version: string
  official: boolean
  name: LocalizedText
  description?: LocalizedText
  protocol_version: number
  license: string
  repository: string
  maintainers: string[]
  tags: string[]
  min_openbee_version?: string
  deprecated?: LocalizedText
  published_at?: string
  icon?: string
  installed: boolean
  installed_version?: string
  update_available: boolean
  installable: boolean
}

export interface PluginCatalog {
  schema_version: number
  categories: CatalogVocab[]
  tags: CatalogVocab[]
  plugins: CatalogPlugin[]
}

export type PluginOperationStatus = "queued" | "running" | "succeeded" | "failed"

export interface PluginOperation {
  id: string
  kind: "install" | "uninstall"
  spec?: string
  plugin_id?: string
  status: PluginOperationStatus
  error?: string
  created_at: string
  finished_at?: string
}

export interface PluginSetupEvent {
  type: "line" | "done"
  text?: string
  ok?: boolean
  error?: string
}

export interface PluginSettingsUpdate {
  bot_name?: string
  config: Record<string, unknown>
}
