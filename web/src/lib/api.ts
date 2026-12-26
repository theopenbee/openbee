import type { Worker, WorkerTask, ChatMessage, ConversationId, ConversationMessagesResponse, ConversationSummary, EnvConfig, AppConfig, Engine, EngineModelCatalog, ModelsOwner, ServerVersion, OnboardingStatus, SetupStatus, TokenResponse, PluginStatus, PluginDetail, PluginCatalog, PluginOperation, PluginSettingsUpdate, ExecutionDetail, AvatarPack, StorageUsage, StorageCleanup, StorageCleanupResult } from "./types"
import i18n from "i18next"
import { config } from "./config"
import { getAccessToken, getRefreshToken, refreshAccessToken, clearTokens } from "./auth"
import { normalizeModelList } from "./engine-models"

const API_BASE = config.apiUrl
const ROUTINE_TYPES = "scheduled,countdown"
const ROUTINE_STATUSES = "pending,running"

// ApiError carries the HTTP status alongside the message so callers can tell a
// specific failure (e.g. a 404 or 409) apart from others. Without it the status
// is lost and every failure reads as a generic error.
//
// code (when present) is a stable, machine-readable identifier for the backend
// error that getErrorMessage maps to a localized string via the `errors` i18n
// namespace; params carries interpolation values for that string. message stays
// as the untranslated fallback.
export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public code?: string,
    public params?: Record<string, unknown>,
    public details?: Record<string, unknown>,
  ) {
    super(message)
    this.name = "ApiError"
  }
}

function redirectToLogin() {
  clearTokens()
  window.location.hash = "#/login"
}

async function fetchWithAuth(url: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers)
  const token = getAccessToken()
  if (token) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  let res = await fetch(url, { ...init, headers })

  if (res.status === 401) {
    const newToken = getRefreshToken() ? await refreshAccessToken() : null
    if (newToken) {
      headers.set("Authorization", `Bearer ${newToken}`)
      res = await fetch(url, { ...init, headers })
    }
    if (res.status === 401) {
      redirectToLogin()
      throw new Error("unauthorized")
    }
  }

  return res
}

async function fetchAPI<T>(path: string, options?: RequestInit): Promise<T> {
  const { headers: extraHeaders, ...restOptions } = options ?? {}
  const res = await fetchWithAuth(`${API_BASE}${path}`, {
    headers: {
      "Content-Type": "application/json",
      "Accept-Language": i18n.language || "en",
      ...(extraHeaders as Record<string, string>),
    },
    ...restOptions,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new ApiError(res.status, err.error || res.statusText, err.code, err.params, err)
  }
  if (res.status === 204) return undefined as T
  return res.json()
}

export const api = {
  config: {
    get: () => fetchAPI<AppConfig>("/config"),
  },
  version: {
    get: () => fetchAPI<ServerVersion>("/version"),
  },
  workers: {
    list: async () => {
      const workers = await fetchAPI<Worker[] | null>("/workers")
      return Array.isArray(workers) ? workers : []
    },
    get: (id: string) => fetchAPI<Worker>(`/workers/${id}`),
    tasks: async (id: string) => {
      const query = new URLSearchParams({ type: ROUTINE_TYPES, status: ROUTINE_STATUSES })
      const res = await fetchAPI<{ items?: WorkerTask[] | null }>(`/workers/${id}/tasks?${query}`)
      return Array.isArray(res?.items) ? res.items : []
    },
    create: (data: {
      name: string
      engine: Engine
      description: string
      constraints?: string
      work_dir?: string
      permission_scopes?: string
      engine_args?: Record<string, string>
      engine_models?: Record<string, string>
      engine_efforts?: Record<string, string>
    }) => fetchAPI<Worker>("/workers", { method: "POST", body: JSON.stringify(data) }),
    update: (id: string, data: Partial<Worker>) =>
      fetchAPI<Worker>(`/workers/${id}`, { method: "PUT", body: JSON.stringify(data) }),
    delete: (id: string, deleteWorkDir = false) =>
      fetchAPI(`/workers/${id}${deleteWorkDir ? "?delete_work_dir=true" : ""}`, { method: "DELETE" }),
    randomName: () => fetchAPI<{ name?: string; exhausted?: boolean }>("/workers/random-name"),
  },
  avatars: {
    list: async () => {
      const res = await fetchAPI<{ packs: AvatarPack[] | null }>("/avatars")
      return Array.isArray(res?.packs) ? res.packs : []
    },
  },
  executions: {
    get: (id: string) => fetchAPI<ExecutionDetail>(`/executions/${encodeURIComponent(id)}`),
  },
  engines: {
    models: async (engine: Engine, owner?: ModelsOwner): Promise<EngineModelCatalog> => {
      const qs = owner ? `?${new URLSearchParams({ [owner.scope === "bee" ? "bee_id" : "worker_id"]: owner.id })}` : ""
      return normalizeModelList(await fetchAPI<unknown>(`/engines/${encodeURIComponent(engine)}/models${qs}`))
    },
  },
  chat: {
    conversations: async () => {
      const list = await fetchAPI<ConversationSummary[] | null>("/local/conversations")
      return Array.isArray(list) ? list : []
    },
    messages: async (id: ConversationId, before?: number, limit = 50): Promise<ConversationMessagesResponse> => {
      const qs = new URLSearchParams({ limit: String(limit) })
      if (before) qs.set("before", String(before))
      const res = await fetchAPI<ConversationMessagesResponse>(`/local/conversations/${encodeURIComponent(id)}/messages?${qs}`)
      return { messages: Array.isArray(res?.messages) ? res.messages : [], has_more: res?.has_more ?? false }
    },
    send: (id: ConversationId, messageId: string, content: string, mediaPaths?: string[]) =>
      fetchAPI<{ id: string; ts: number }>(`/local/conversations/${encodeURIComponent(id)}/messages`, {
        method: "POST",
        body: JSON.stringify({ id: messageId, content, media_paths: mediaPaths }),
      }),
    markRead: (id: ConversationId, ts?: number) =>
      fetchAPI<void>(`/local/conversations/${encodeURIComponent(id)}/read`, {
        method: "POST",
        body: JSON.stringify({ ts }),
      }),
    clear: (id: ConversationId, force?: boolean) =>
      fetchAPI<void>(`/local/conversations/${encodeURIComponent(id)}/clear`, {
        method: "POST",
        ...(force ? { body: JSON.stringify({ force: true }) } : {}),
      }),
    stop: (id: ConversationId) =>
      fetchAPI<void>(`/local/conversations/${encodeURIComponent(id)}/stop`, { method: "POST" }),
    choose: (id: ConversationId, messageId: string, index: number) =>
      fetchAPI<ChatMessage>(
        `/local/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(messageId)}/choice`,
        { method: "POST", body: JSON.stringify({ index }) },
      ),
    checkItem: (id: ConversationId, messageId: string, blockId: string, item: number, checked: boolean) =>
      fetchAPI<ChatMessage>(
        `/local/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(messageId)}/blocks/${encodeURIComponent(blockId)}/check`,
        { method: "POST", body: JSON.stringify({ item, checked }) },
      ),
    submitForm: (id: ConversationId, messageId: string, blockId: string, values: Record<string, string>) =>
      fetchAPI<ChatMessage>(
        `/local/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(messageId)}/blocks/${encodeURIComponent(blockId)}/submit`,
        { method: "POST", body: JSON.stringify({ values }) },
      ),
    uploadMedia: async (file: File) => {
      const form = new FormData()
      form.append("file", file)
      const res = await fetchWithAuth(`${API_BASE}/local/media`, {
        method: "POST",
        body: form,
      })
      if (!res.ok) throw new Error(await res.text())
      return res.json() as Promise<{ path: string }>
    },
    media: async (filename: string, signal?: AbortSignal) => {
      const res = await fetchWithAuth(`${API_BASE}/local/media/${encodeURIComponent(filename)}`, { signal })
      if (!res.ok) throw new ApiError(res.status, res.statusText)
      return res
    },
  },
  envs: {
    list: (scope: string, scopeId?: string) => {
      const qs = new URLSearchParams({ scope })
      if (scopeId) qs.set("scope_id", scopeId)
      return fetchAPI<EnvConfig[]>(`/envs?${qs}`)
    },
    create: (data: { scope: string; scope_id?: string; key: string; value: string }) =>
      fetchAPI<EnvConfig>("/envs", { method: "POST", body: JSON.stringify(data) }),
    update: (id: string, value: string) =>
      fetchAPI<{ ok: boolean }>(`/envs/${id}`, {
        method: "PUT",
        body: JSON.stringify({ value }),
      }),
    delete: (id: string) => fetchAPI(`/envs/${id}`, { method: "DELETE" }),
  },
  systemConfigs: {
    get: () => fetchAPI<Record<string, string>>("/system-configs"),
    set: (key: string, value: string) =>
      fetchAPI<{ ok: boolean }>(`/system-configs/${key}`, {
        method: "PUT",
        body: JSON.stringify({ value }),
      }),
  },
  storage: {
    usage: () => fetchAPI<StorageUsage>("/storage/usage"),
    cleanup: () => fetchAPI<StorageCleanup>("/storage/cleanup"),
    setCleanup: (settings: StorageCleanup) =>
      fetchAPI<StorageCleanup>("/storage/cleanup", { method: "PUT", body: JSON.stringify(settings) }),
    runCleanup: (retentionDays: number) =>
      fetchAPI<StorageCleanupResult>("/storage/cleanup/run", {
        method: "POST",
        body: JSON.stringify({ retention_days: retentionDays }),
      }),
  },
  onboarding: {
    get: () => fetchAPI<OnboardingStatus>("/onboarding"),
    skip: () => fetchAPI<void>("/onboarding/skip", { method: "POST" }),
  },
  setup: {
    // Public endpoints — no token required (fetchAPI tolerates a missing token).
    status: () => fetchAPI<SetupStatus>("/setup/status"),
    create: (data: { username: string; password: string; display_name?: string }) =>
      fetchAPI<TokenResponse>("/setup", { method: "POST", body: JSON.stringify(data) }),
  },
  me: {
    changePassword: (oldPassword: string, newPassword: string) =>
      fetchAPI("/me/password", {
        method: "POST",
        body: JSON.stringify({ old_password: oldPassword, new_password: newPassword }),
      }),
  },
  plugins: {
    list: async () => {
      const res = await fetchAPI<{ plugins: PluginStatus[] | null }>("/plugins")
      return Array.isArray(res?.plugins) ? res.plugins : []
    },
    get: (id: string) => fetchAPI<PluginDetail>(`/plugins/${encodeURIComponent(id)}`),
    catalog: (refresh = false) => fetchAPI<PluginCatalog>(`/plugins/catalog${refresh ? "?refresh=1" : ""}`),
    install: (spec: string) =>
      fetchAPI<PluginOperation>("/plugins/install", { method: "POST", body: JSON.stringify({ spec }) }),
    operations: async () => {
      const res = await fetchAPI<{ operations: PluginOperation[] | null }>("/plugins/operations")
      return Array.isArray(res?.operations) ? res.operations : []
    },
    updateSettings: (id: string, data: PluginSettingsUpdate) =>
      fetchAPI(`/plugins/${encodeURIComponent(id)}/settings`, { method: "PUT", body: JSON.stringify(data) }),
    enable: (id: string) => fetchAPI(`/plugins/${encodeURIComponent(id)}/enable`, { method: "POST" }),
    disable: (id: string) => fetchAPI(`/plugins/${encodeURIComponent(id)}/disable`, { method: "POST" }),
    restart: (id: string) => fetchAPI(`/plugins/${encodeURIComponent(id)}/restart`, { method: "POST" }),
    uninstall: (id: string) => fetchAPI<PluginOperation>(`/plugins/${encodeURIComponent(id)}`, { method: "DELETE" }),
    startSetup: (id: string) =>
      fetchAPI<{ id: string }>(`/plugins/${encodeURIComponent(id)}/setup`, { method: "POST" }),
    setupInput: (sid: string, text: string) =>
      fetchAPI(`/plugins/setup/${encodeURIComponent(sid)}/input`, { method: "POST", body: JSON.stringify({ text }) }),
    cancelSetup: (sid: string) => fetchAPI(`/plugins/setup/${encodeURIComponent(sid)}`, { method: "DELETE" }),
    setupEventsUrl: (sid: string) => `${API_BASE}/plugins/setup/${encodeURIComponent(sid)}/events`,
  },
}
