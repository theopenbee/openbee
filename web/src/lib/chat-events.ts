import type { QueryClient } from "@tanstack/react-query"
import i18next from "i18next"
import { replaceMessage } from "@/lib/chat-messages"
import { workerIdOf } from "@/lib/conversations"
import type {
  ChatMessage,
  ConversationActivity,
  ConversationId,
  ConversationMessagesResponse,
  ConversationSummary,
  RunPhase,
  Worker,
  WorkerStatus,
} from "@/lib/types"
import { uiBlocksPreview, uiLabels, type UiLabels } from "@/lib/ui-blocks"

export type TaskState = "queued" | "running" | "completed" | "failed" | "cancelled"

export interface ChatMessageEvent {
  type: "message"
  seq: number
  conversation_id: ConversationId
  message: ChatMessage
}

export interface MessageUpdateEvent {
  type: "message_update"
  seq: number
  conversation_id: ConversationId
  message: ChatMessage
}

export interface WorkerStatusEvent {
  type: "worker_status"
  seq: number
  worker_id: string
  status: WorkerStatus
}

export interface TaskEvent {
  type: "task"
  seq: number
  conversation_id: ConversationId
  task_id: string
  worker_id: string
  state: TaskState
  queued_ahead?: number
  execution_id?: string
  phase?: RunPhase
}

export type ChatEvent = ChatMessageEvent | MessageUpdateEvent | WorkerStatusEvent | TaskEvent

export interface ChatEventHandler {
  onMessage?: (conversationId: ConversationId, message: ChatMessage) => void
  onMessageUpdate?: (conversationId: ConversationId, message: ChatMessage) => void
  onTask?: (event: TaskEvent) => void
  onResync?: () => void
}

export interface ConversationView {
  active: ConversationId | null
  visible: boolean
}

export const CONVERSATIONS_KEY = ["conversations"] as const

export const conversationMessagesKey = (id: ConversationId) => ["conversation-messages", id] as const

const WORKERS_KEY = ["workers"] as const

export const workerTasksKey = (workerId: string) => ["worker-tasks", workerId] as const

const RECONNECT_BASE_DELAY_MS = 2000
const RECONNECT_MAX_DELAY_MS = 30_000
export const RETRY_FEEDBACK_MS = 1000

const PREVIEW_MAX_CODE_POINTS = 120
const MEDIA_MARKERS = ["\u0000[file] ", "[file] "]
const WHITESPACE = /[\t\n\v\f\r \x85\xa0\u{1680}\u{2000}-\u{200a}\u{2028}\u{2029}\u{202f}\u{205f}\u{3000}]+/u

function stripMediaMarkers(content: string): string {
  let rest = content
  while (MEDIA_MARKERS.some((marker) => rest.startsWith(marker))) {
    const end = rest.indexOf("\n")
    if (end === -1) break
    rest = rest.slice(end + 1)
  }
  return rest
}

function defaultLabels(): UiLabels {
  return uiLabels((key) => String(i18next.t(key) ?? key))
}

export function previewOf(message: ChatMessage, labels: UiLabels = defaultLabels()): string {
  const text = uiBlocksPreview(stripMediaMarkers(message.content), labels).split(WHITESPACE).filter(Boolean).join(" ")
  return Array.from(text).slice(0, PREVIEW_MAX_CODE_POINTS).join("")
}

export function detectGap(lastSeq: number | null, seq: number): boolean {
  return lastSeq !== null && seq !== lastSeq + 1
}

export function reconnectDelay(attempt: number): number {
  return Math.min(RECONNECT_BASE_DELAY_MS * 2 ** Math.max(0, attempt - 1), RECONNECT_MAX_DELAY_MS)
}

export type RetryState = "idle" | "retrying" | "failed"

export function retryFeedback(onChange: (state: RetryState) => void) {
  let state: RetryState = "idle"
  let pending = false
  let hold: ReturnType<typeof setTimeout> | undefined

  const set = (next: RetryState) => {
    if (next === state) return
    state = next
    onChange(next)
  }

  const settle = () => {
    if (state === "retrying" && !pending && hold === undefined) set("failed")
  }

  return {
    start() {
      pending = true
      if (state === "retrying") return
      set("retrying")
      hold = setTimeout(() => {
        hold = undefined
        settle()
      }, RETRY_FEEDBACK_MS)
    },
    failed() {
      pending = false
      settle()
    },
    reset() {
      clearTimeout(hold)
      hold = undefined
      pending = false
      set("idle")
    },
  }
}

export function resyncCaches(queryClient: QueryClient) {
  queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY })
  queryClient.invalidateQueries({ queryKey: WORKERS_KEY })
}

function updateConversation(
  list: ConversationSummary[],
  id: ConversationId,
  update: (item: ConversationSummary) => ConversationSummary,
): ConversationSummary[] {
  const index = list.findIndex((item) => item.id === id)
  if (index === -1) return list
  return list.map((item, i) => (i === index ? update(item) : item))
}

function activityOf(event: TaskEvent): ConversationActivity {
  if (event.state !== "queued" && event.state !== "running") return { state: "idle" }
  return {
    state: event.state,
    ...(event.queued_ahead === undefined ? {} : { queued_ahead: event.queued_ahead }),
    ...(event.execution_id ? { execution_id: event.execution_id } : {}),
    ...(event.state === "running" && event.phase ? { phase: event.phase } : {}),
  }
}

export function isPhaseOnly(list: ConversationSummary[] | undefined, event: TaskEvent): boolean {
  if (event.state !== "running" || !event.execution_id) return false
  const activity = list?.find((item) => item.id === event.conversation_id)?.activity
  return activity?.state === "running" && activity.execution_id === event.execution_id
}

function refreshWorkerTasks(queryClient: QueryClient, workerId: string | undefined) {
  if (workerId) queryClient.invalidateQueries({ queryKey: workerTasksKey(workerId) })
}

export function applyEventToConversations(
  list: ConversationSummary[],
  event: ChatEvent,
  view: ConversationView,
): ConversationSummary[] {
  switch (event.type) {
    case "message": {
      const { message } = event
      if (message.kind === "reset") return list
      const seen = message.sender.type === "user" || (view.active === event.conversation_id && view.visible)
      return updateConversation(list, event.conversation_id, (item) => ({
        ...item,
        last_message: {
          sender: message.sender,
          kind: message.kind,
          preview: previewOf(message),
          ...(message.media_paths?.length ? { media_paths: message.media_paths } : {}),
          ...(message.handoff ? { handoff_worker_id: message.handoff.worker_id } : {}),
          ts: message.ts,
        },
        unread: seen ? item.unread : item.unread + 1,
      }))
    }
    case "task":
      return updateConversation(list, event.conversation_id, (item) => ({ ...item, activity: activityOf(event) }))
    case "message_update":
    case "worker_status":
      return list
  }
}

export function updateCachedMessage(queryClient: QueryClient, conversationId: ConversationId, message: ChatMessage) {
  queryClient.setQueryData<ConversationMessagesResponse>(conversationMessagesKey(conversationId), (data) => {
    if (!data) return undefined
    const messages = replaceMessage(data.messages, message)
    return messages === data.messages ? undefined : { ...data, messages }
  })
}

export function applyWorkerStatus(workers: Worker[], event: ChatEvent): Worker[] {
  if (event.type !== "worker_status") return workers
  const index = workers.findIndex((worker) => worker.id === event.worker_id)
  if (index === -1 || workers[index].status === event.status) return workers
  return workers.map((worker, i) => (i === index ? { ...worker, status: event.status } : worker))
}

type WorkerCacheData = Worker | Worker[] | undefined

export function workerCacheUpdater(event: ChatEvent) {
  return (data: WorkerCacheData): WorkerCacheData => {
    if (!data) return undefined
    if (Array.isArray(data)) {
      const next = applyWorkerStatus(data, event)
      return next === data ? undefined : next
    }
    const [next] = applyWorkerStatus([data], event)
    return next === data ? undefined : next
  }
}

export function workerIdsOf(event: ChatEvent): string[] {
  const ids =
    event.type === "worker_status"
      ? [event.worker_id]
      : event.type === "task"
        ? [event.worker_id, workerIdOf(event.conversation_id)]
        : [event.message.handoff?.worker_id, workerIdOf(event.conversation_id)]
  return [...new Set(ids.filter((id): id is string => !!id))]
}

export function hasUnknownWorker(event: ChatEvent, known: ReadonlySet<string>): boolean {
  return workerIdsOf(event).some((id) => !known.has(id))
}

function cachedWorkerIds(queryClient: QueryClient): Set<string> | null {
  const cached = queryClient
    .getQueriesData<Worker | Worker[]>({ queryKey: WORKERS_KEY })
    .flatMap(([, data]) => (data === undefined ? [] : [data]))
  if (cached.length === 0) return null
  return new Set(cached.flatMap((data) => (Array.isArray(data) ? data : [data])).map((worker) => worker.id))
}

function refreshUnknownWorkers(queryClient: QueryClient, event: ChatEvent) {
  const known = cachedWorkerIds(queryClient)
  if (known && hasUnknownWorker(event, known)) {
    queryClient.invalidateQueries({ queryKey: WORKERS_KEY }, { cancelRefetch: false })
  }
}

function updateConversationCache(
  queryClient: QueryClient,
  event: ChatMessageEvent | TaskEvent,
  view: ConversationView,
) {
  const list = queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)
  if (!list) return
  if (!list.some((item) => item.id === event.conversation_id)) {
    queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY })
    return
  }
  const next = applyEventToConversations(list, event, view)
  if (next !== list) queryClient.setQueryData<ConversationSummary[]>(CONVERSATIONS_KEY, next)
}

export function applyEventToCaches(queryClient: QueryClient, event: ChatEvent, view: ConversationView) {
  refreshUnknownWorkers(queryClient, event)
  switch (event.type) {
    case "message":
      updateConversationCache(queryClient, event, view)
      refreshWorkerTasks(queryClient, event.message.handoff?.worker_id)
      return
    case "task": {
      const phaseOnly = isPhaseOnly(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY), event)
      updateConversationCache(queryClient, event, view)
      if (!phaseOnly) refreshWorkerTasks(queryClient, event.worker_id)
      return
    }
    case "message_update":
      updateCachedMessage(queryClient, event.conversation_id, event.message)
      return
    case "worker_status":
      queryClient.setQueriesData<Worker | Worker[]>(
        { predicate: (query) => query.queryKey[0] === "workers" },
        workerCacheUpdater(event),
      )
      return
  }
}

export function notifyHandlers(handlers: Iterable<ChatEventHandler>, event: ChatEvent) {
  for (const handler of handlers) {
    if (event.type === "message") handler.onMessage?.(event.conversation_id, event.message)
    if (event.type === "message_update") handler.onMessageUpdate?.(event.conversation_id, event.message)
    if (event.type === "task") handler.onTask?.(event)
  }
}

export function ingestChatEvent(
  queryClient: QueryClient,
  event: ChatEvent,
  lastSeq: number | null,
  view: ConversationView,
  onGap: () => void,
): number {
  const gap = detectGap(lastSeq, event.seq)
  applyEventToCaches(queryClient, event, view)
  if (gap) onGap()
  return event.seq
}
