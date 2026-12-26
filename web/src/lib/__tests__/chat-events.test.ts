import { QueryClient } from "@tanstack/react-query"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import type { ChatMessage, ConversationMessagesResponse, ConversationSummary, Worker } from "../types"
import {
  CONVERSATIONS_KEY,
  conversationMessagesKey,
  applyEventToCaches,
  applyEventToConversations,
  applyWorkerStatus,
  detectGap,
  ingestChatEvent,
  hasUnknownWorker,
  isPhaseOnly,
  notifyHandlers,
  previewOf,
  reconnectDelay,
  resyncCaches,
  retryFeedback,
  RETRY_FEEDBACK_MS,
  workerCacheUpdater,
  workerIdsOf,
  workerTasksKey,
  type ChatEvent,
  type TaskEvent,
} from "../chat-events"
import { uiLabels } from "../ui-blocks"
import { testI18n } from "@/test/i18n"

const summary = (id: ConversationSummary["id"], extra: Partial<ConversationSummary> = {}): ConversationSummary => ({
  id,
  kind: id === "bee" ? "bee" : "worker",
  worker_id: id === "bee" ? undefined : id.slice("worker:".length),
  unread: 0,
  activity: { state: "idle" },
  ...extra,
})

const message = (content: string, extra: Partial<ChatMessage> = {}): ChatMessage => ({
  id: "m1",
  sender: { type: "worker", id: "w1" },
  kind: "message",
  content,
  ts: 100,
  ...extra,
})

const messageEvent = (conversationId: ConversationSummary["id"], msg: ChatMessage, seq = 1): ChatEvent => ({
  type: "message",
  seq,
  conversation_id: conversationId,
  message: msg,
})

const updateEvent = (conversationId: ConversationSummary["id"], msg: ChatMessage, seq = 1): ChatEvent => ({
  type: "message_update",
  seq,
  conversation_id: conversationId,
  message: msg,
})

const buttons = [{ label: "Confirm", style: "danger" as const }, { label: "Cancel" }]

const taskEvent = (
  state: Extract<ChatEvent, { type: "task" }>["state"],
  queuedAhead?: number,
): ChatEvent => ({
  type: "task",
  seq: 1,
  conversation_id: "worker:w1",
  task_id: "t1",
  worker_id: "w1",
  state,
  queued_ahead: queuedAhead,
})

const idle = { active: null, visible: true }

const worker = (id: string, status: Worker["status"]): Worker => ({
  id,
  name: id,
  description: "",
  constraints: "",
  work_dir: "",
  engine: "claude",
  status,
  created_at: 0,
  updated_at: 0,
})

describe("applyEventToConversations", () => {
  it("message event updates preview and unread for inactive", () => {
    const list = [summary("bee"), summary("worker:w1", { unread: 2 })]

    const next = applyEventToConversations(list, messageEvent("worker:w1", message("  hello\n there ", { ts: 150 })), idle)

    expect(next[1].last_message).toEqual({
      sender: { type: "worker", id: "w1" },
      kind: "message",
      preview: "hello there",
      ts: 150,
    })
    expect(next[1].unread).toBe(3)
    expect(next[0]).toBe(list[0])
    expect(list[1].unread).toBe(2)
  })

  it("message event keeps the media paths of an attachment", () => {
    const list = [summary("worker:w1")]

    const next = applyEventToConversations(
      list,
      messageEvent("worker:w1", message("", { media_paths: ["m1_report.pdf"] })),
      idle,
    )

    expect(next[0].last_message).toEqual({
      sender: { type: "worker", id: "w1" },
      kind: "message",
      preview: "",
      media_paths: ["m1_report.pdf"],
      ts: 100,
    })
  })

  it("message event does not bump unread for active visible conversation", () => {
    const list = [summary("bee"), summary("worker:w1")]

    const next = applyEventToConversations(list, messageEvent("worker:w1", message("hi")), {
      active: "worker:w1",
      visible: true,
    })

    expect(next[1].unread).toBe(0)
    expect(next[1].last_message?.preview).toBe("hi")
  })

  it("message event bumps unread for the active conversation while the tab is hidden", () => {
    const list = [summary("worker:w1")]

    const next = applyEventToConversations(list, messageEvent("worker:w1", message("hi")), {
      active: "worker:w1",
      visible: false,
    })

    expect(next[0].unread).toBe(1)
  })

  it("message event bumps unread when another conversation is active", () => {
    const list = [summary("bee"), summary("worker:w1")]

    const next = applyEventToConversations(list, messageEvent("worker:w1", message("hi")), {
      active: "bee",
      visible: true,
    })

    expect(next[1].unread).toBe(1)
  })

  it("own message does not bump unread", () => {
    const list = [summary("worker:w1", { unread: 1 })]

    const next = applyEventToConversations(
      list,
      messageEvent("worker:w1", message("mine", { sender: { type: "user" } })),
      idle,
    )

    expect(next[0].unread).toBe(1)
    expect(next[0].last_message?.sender).toEqual({ type: "user" })
    expect(next[0].last_message?.preview).toBe("mine")
  })

  it("keeps the message kind in the last message", () => {
    const list = [summary("bee")]

    const next = applyEventToConversations(
      list,
      messageEvent("bee", message("delegated", { kind: "handoff", sender: { type: "bee" } })),
      idle,
    )

    expect(next[0].last_message?.kind).toBe("handoff")
    expect(next[0].unread).toBe(1)
  })

  it("records the handoff worker and drops it on the next plain message", () => {
    const list = [summary("bee")]
    const handoff = message("write the report", {
      kind: "handoff",
      sender: { type: "bee" },
      ts: 200,
      handoff: { worker_id: "w2", task_id: "t1", task_type: "immediate", conversation_id: "worker:w2" },
    })

    const handedOff = applyEventToConversations(list, messageEvent("bee", handoff), idle)
    const replied = applyEventToConversations(
      handedOff,
      messageEvent("bee", message("on it", { sender: { type: "bee" }, ts: 300 }), 2),
      idle,
    )

    expect(handedOff[0].last_message).toEqual({
      sender: { type: "bee" },
      kind: "handoff",
      preview: "write the report",
      handoff_worker_id: "w2",
      ts: 200,
    })
    expect(replied[0].last_message).not.toHaveProperty("handoff_worker_id")
    expect(replied[0].last_message?.preview).toBe("on it")
  })

  it("task queued then completed toggles activity", () => {
    const list = [summary("bee"), summary("worker:w1")]

    const queued = applyEventToConversations(list, taskEvent("queued", 2), idle)
    expect(queued[1].activity).toEqual({ state: "queued", queued_ahead: 2 })

    const running = applyEventToConversations(queued, taskEvent("running"), idle)
    expect(running[1].activity).toEqual({ state: "running" })
    expect(running[1].activity).not.toHaveProperty("queued_ahead")

    const completed = applyEventToConversations(running, taskEvent("completed"), idle)
    expect(completed[1].activity).toEqual({ state: "idle" })
    expect(completed[0]).toBe(list[0])
  })

  it("task running keeps the execution id", () => {
    const list = [summary("worker:w1")]

    const running = applyEventToConversations(list, { ...taskEvent("running"), execution_id: "e1" } as ChatEvent, idle)
    expect(running[0].activity).toEqual({ state: "running", execution_id: "e1" })

    const completed = applyEventToConversations(
      running,
      { ...taskEvent("completed"), execution_id: "e1" } as ChatEvent,
      idle,
    )
    expect(completed[0].activity).toEqual({ state: "idle" })
  })

  it.each(["failed", "cancelled"] as const)("task %s sets activity to idle", (state) => {
    const list = [summary("worker:w1", { activity: { state: "running" } })]

    const next = applyEventToConversations(list, taskEvent(state), idle)

    expect(next[0].activity).toEqual({ state: "idle" })
  })

  it("returns the list unchanged for worker_status events", () => {
    const list = [summary("worker:w1")]

    const next = applyEventToConversations(
      list,
      { type: "worker_status", seq: 1, worker_id: "w1", status: "working" },
      idle,
    )

    expect(next).toBe(list)
  })

  it("leaves the preview and unread alone for a new conversation divider", () => {
    const list = [summary("bee"), summary("worker:w1", { unread: 1 })]

    const next = applyEventToConversations(
      list,
      messageEvent("worker:w1", message("", { sender: { type: "system" }, kind: "reset" })),
      idle,
    )

    expect(next).toBe(list)
  })

  it("leaves the preview, order and unread alone for a message update", () => {
    const list = [
      summary("bee", { unread: 2, last_message: { sender: { type: "bee" }, kind: "message", preview: "later", ts: 200 } }),
      summary("worker:w1"),
    ]

    const next = applyEventToConversations(
      list,
      updateEvent("bee", message("pick one", { sender: { type: "bee" }, buttons, choice: 0 })),
      idle,
    )

    expect(next).toBe(list)
  })

  it("returns the list unchanged for an unknown conversation", () => {
    const list = [summary("bee")]

    expect(applyEventToConversations(list, messageEvent("worker:gone", message("hi")), idle)).toBe(list)
    expect(applyEventToConversations(list, taskEvent("running"), idle)).toBe(list)
  })
})

describe("applyWorkerStatus", () => {
  it("updates only the matching worker", () => {
    const workers = [worker("w1", "idle"), worker("w2", "idle")]

    const next = applyWorkerStatus(workers, { type: "worker_status", seq: 1, worker_id: "w2", status: "working" })

    expect(next.map((w) => w.status)).toEqual(["idle", "working"])
    expect(next[0]).toBe(workers[0])
    expect(workers[1].status).toBe("idle")
  })

  it("returns the same array when nothing changes", () => {
    const workers = [worker("w1", "working")]

    expect(applyWorkerStatus(workers, { type: "worker_status", seq: 1, worker_id: "w1", status: "working" })).toBe(workers)
    expect(applyWorkerStatus(workers, { type: "worker_status", seq: 1, worker_id: "other", status: "error" })).toBe(workers)
  })

  it("ignores other event types", () => {
    const workers = [worker("w1", "idle")]

    expect(applyWorkerStatus(workers, taskEvent("running"))).toBe(workers)
  })
})

describe("detectGap", () => {
  it("detectGap", () => {
    expect(detectGap(null, 1)).toBe(false)
    expect(detectGap(null, 40)).toBe(false)
    expect(detectGap(1, 2)).toBe(false)
    expect(detectGap(5, 7)).toBe(true)
    expect(detectGap(5, 5)).toBe(true)
    expect(detectGap(5, 1)).toBe(true)
  })
})

describe("previewOf", () => {
  it("previewOf strips markers and truncates", () => {
    expect(previewOf(message("\u0000[file] a.png\n\u0000[file] b.pdf\nlook\n\n  at   this\tpic"))).toBe("look at this pic")
    expect(previewOf(message("[file] a.png\n[file] b.pdf\ntwo files"))).toBe("two files")
    expect(previewOf(message("\u0000[file] a.png\n[file] b.pdf\nmixed"))).toBe("mixed")
    expect(previewOf(message("字".repeat(130)))).toBe("字".repeat(120))
    expect(previewOf(message("😀".repeat(130)))).toBe("😀".repeat(120))
    expect(previewOf(message("a".repeat(120)))).toBe("a".repeat(120))
  })

  it("keeps text that only looks like a marker", () => {
    expect(previewOf(message("see [file] a.png\nnow"))).toBe("see [file] a.png now")
    expect(previewOf(message("\u0000[file] unterminated"))).toBe("\u0000[file] unterminated")
    expect(previewOf(message("[file]nospace\nhello"))).toBe("[file]nospace hello")
  })

  it("returns an empty preview for blank or media-only content", () => {
    expect(previewOf(message(""))).toBe("")
    expect(previewOf(message("\u0000[file] a.png\n "))).toBe("")
    expect(previewOf(message(" \n\t\xa0\u{3000}\u{2028} "))).toBe("")
    expect(previewOf(message("a\xa0\u{3000}b\x85c"))).toBe("a b c")
  })

  it("names an openbee-ui block by its title or type", () => {
    const labels = uiLabels(testI18n("en").t)
    const content =
      "Look\n```openbee-ui\n{\"type\":\"chart\",\"chart\":\"pie\",\"title\":\"Budget\",\"labels\":[\"a\"],\"series\":[{\"values\":[1]}]}\n```\n" +
      "```openbee-ui\n{\"type\":\"checklist\",\"items\":[\"a\"]}\n```"
    expect(previewOf(message(content), labels)).toBe("Look Budget Checklist")
  })
})

const statusEvent = (workerId: string, status: Worker["status"]): ChatEvent => ({
  type: "worker_status",
  seq: 1,
  worker_id: workerId,
  status,
})

describe("workerIdsOf", () => {
  it("names the handoff target, the chat's worker and the task or status worker", () => {
    expect(workerIdsOf(messageEvent("bee", message("x", {
      sender: { type: "bee" },
      kind: "handoff",
      handoff: { worker_id: "w2", task_id: "t1", task_type: "scheduled", cron_expr: "0 9 * * *", conversation_id: "worker:w2" },
    })))).toEqual(["w2"])
    expect(workerIdsOf(messageEvent("worker:w1", message("x")))).toEqual(["w1"])
    expect(workerIdsOf(taskEvent("running"))).toEqual(["w1"])
    expect(workerIdsOf(statusEvent("w3", "idle"))).toEqual(["w3"])
    expect(workerIdsOf(messageEvent("bee", message("x", { sender: { type: "bee" } })))).toEqual([])
  })
})

describe("hasUnknownWorker", () => {
  it("is true only when a named worker is missing", () => {
    const known = new Set(["w1"])

    expect(hasUnknownWorker(messageEvent("worker:w1", message("x")), known)).toBe(false)
    expect(hasUnknownWorker(statusEvent("w2", "idle"), known)).toBe(true)
    expect(hasUnknownWorker(messageEvent("bee", message("x", { sender: { type: "bee" } })), new Set())).toBe(false)
  })
})

describe("workerCacheUpdater", () => {
  it("returns undefined when nothing is cached", () => {
    expect(workerCacheUpdater(statusEvent("w1", "working"))(undefined)).toBeUndefined()
  })

  it("returns undefined for an unknown worker", () => {
    const update = workerCacheUpdater(statusEvent("gone", "working"))

    expect(update([worker("w1", "idle")])).toBeUndefined()
    expect(update(worker("w1", "idle"))).toBeUndefined()
  })

  it("returns undefined for an unchanged status", () => {
    const update = workerCacheUpdater(statusEvent("w1", "working"))

    expect(update([worker("w1", "working"), worker("w2", "idle")])).toBeUndefined()
    expect(update(worker("w1", "working"))).toBeUndefined()
  })

  it("returns undefined for events other than worker_status", () => {
    expect(workerCacheUpdater(taskEvent("running"))([worker("w1", "idle")])).toBeUndefined()
  })

  it("returns a new list when the status changes", () => {
    const workers = [worker("w1", "idle"), worker("w2", "idle")]

    const next = workerCacheUpdater(statusEvent("w1", "working"))(workers)

    expect(next).not.toBe(workers)
    expect(next).toEqual([worker("w1", "working"), worker("w2", "idle")])
    expect((next as Worker[])[1]).toBe(workers[1])
  })

  it("returns a new worker when the status changes for a single worker", () => {
    const current = worker("w1", "idle")

    const next = workerCacheUpdater(statusEvent("w1", "error"))(current)

    expect(next).not.toBe(current)
    expect(next).toEqual(worker("w1", "error"))
  })
})

describe("applyEventToCaches", () => {
  let queryClient: QueryClient
  const listKey = ["workers", "list"]

  beforeEach(() => {
    vi.useFakeTimers()
    queryClient = new QueryClient()
  })

  afterEach(() => {
    queryClient.clear()
    vi.useRealTimers()
  })

  const seedWorkers = () => {
    queryClient.setQueryData(listKey, [worker("w1", "working"), worker("w2", "idle")])
    queryClient.setQueryData(["workers", "w1"], worker("w1", "working"))
    queryClient.setQueryData(["workers", "w2"], worker("w2", "idle"))
  }

  const stamps = () =>
    [listKey, ["workers", "w1"], ["workers", "w2"]].map((key) => {
      const state = queryClient.getQueryState(key)
      return { invalidated: state?.isInvalidated, updatedAt: state?.dataUpdatedAt }
    })

  it.each([
    ["an unchanged status", statusEvent("w1", "working")],
    ["an unknown worker", statusEvent("gone", "error")],
  ])("worker_status with %s keeps invalidation and update time", (_, event) => {
    seedWorkers()
    queryClient.invalidateQueries({ queryKey: ["workers"] })
    vi.advanceTimersByTime(5000)
    const before = stamps()

    applyEventToCaches(queryClient, event, idle)

    expect(stamps()).toEqual(before)
    expect(before.every((stamp) => stamp.invalidated)).toBe(true)
  })

  it("worker_status updates matching list and single caches in place", () => {
    seedWorkers()
    const other = queryClient.getQueryData<Worker>(["workers", "w2"])
    const sibling = queryClient.getQueryData<Worker[]>(listKey)![1]

    applyEventToCaches(queryClient, statusEvent("w1", "error"), idle)

    expect(queryClient.getQueryData<Worker[]>(listKey)!.map((w) => w.status)).toEqual(["error", "idle"])
    expect(queryClient.getQueryData<Worker[]>(listKey)![1]).toBe(sibling)
    expect(queryClient.getQueryData<Worker>(["workers", "w1"])?.status).toBe("error")
    expect(queryClient.getQueryData<Worker>(["workers", "w2"])).toBe(other)
  })

  it("worker_status creates no cache entries", () => {
    applyEventToCaches(queryClient, statusEvent("w1", "error"), idle)

    expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
  })

  it("message and task events update the cached conversations", () => {
    queryClient.setQueryData(CONVERSATIONS_KEY, [summary("bee"), summary("worker:w1")])

    applyEventToCaches(queryClient, messageEvent("worker:w1", message("hi")), idle)
    applyEventToCaches(queryClient, taskEvent("running"), idle)

    const list = queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)!
    expect(list[1].unread).toBe(1)
    expect(list[1].last_message?.preview).toBe("hi")
    expect(list[1].activity).toEqual({ state: "running" })
  })

  const runEvent = (executionId: string, phase?: TaskEvent["phase"]): TaskEvent => ({
    type: "task",
    seq: 1,
    conversation_id: "worker:w1",
    task_id: "t1",
    worker_id: "w1",
    state: "running",
    execution_id: executionId,
    phase,
  })

  it("keeps the run phase on the conversation activity", () => {
    queryClient.setQueryData(CONVERSATIONS_KEY, [summary("worker:w1")])

    applyEventToCaches(queryClient, runEvent("e1", "thinking"), idle)
    expect(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)![0].activity).toEqual({
      state: "running",
      execution_id: "e1",
      phase: "thinking",
    })

    applyEventToCaches(queryClient, runEvent("e1", "working"), idle)
    expect(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)![0].activity.phase).toBe("working")
  })

  it("refreshes the worker tasks on task changes but not on phase changes", () => {
    queryClient.setQueryData(CONVERSATIONS_KEY, [summary("worker:w1")])
    queryClient.setQueryData(workerTasksKey("w1"), [])

    applyEventToCaches(queryClient, runEvent("e1", "thinking"), idle)
    expect(queryClient.getQueryState(workerTasksKey("w1"))?.isInvalidated).toBe(true)

    queryClient.setQueryData(workerTasksKey("w1"), [])
    applyEventToCaches(queryClient, runEvent("e1", "working"), idle)
    expect(queryClient.getQueryState(workerTasksKey("w1"))?.isInvalidated).toBe(false)

    applyEventToCaches(queryClient, taskEvent("completed"), idle)
    expect(queryClient.getQueryState(workerTasksKey("w1"))?.isInvalidated).toBe(true)
  })

  it("refreshes the tasks of the worker a handoff goes to", () => {
    queryClient.setQueryData(workerTasksKey("w2"), [])
    queryClient.setQueryData(workerTasksKey("w1"), [])

    applyEventToCaches(
      queryClient,
      messageEvent("bee", message("do it", {
        sender: { type: "bee" },
        kind: "handoff",
        handoff: { worker_id: "w2", task_id: "t9", task_type: "scheduled", conversation_id: "worker:w2" },
      })),
      idle,
    )

    expect(queryClient.getQueryState(workerTasksKey("w2"))?.isInvalidated).toBe(true)
    expect(queryClient.getQueryState(workerTasksKey("w1"))?.isInvalidated).toBe(false)
  })

  describe("message_update", () => {
    const page = (messages: ChatMessage[]): ConversationMessagesResponse => ({ messages, has_more: true })
    const asked = message("pick one", { id: "q1", buttons })
    const chosen = { ...asked, choice: 1 }

    it("replaces the message with the same id in the loaded messages", () => {
      const before = message("before", { id: "m0", ts: 50 })
      queryClient.setQueryData(conversationMessagesKey("worker:w1"), page([before, asked]))

      applyEventToCaches(queryClient, updateEvent("worker:w1", chosen), idle)

      const cached = queryClient.getQueryData<ConversationMessagesResponse>(conversationMessagesKey("worker:w1"))!
      expect(cached).toEqual(page([before, chosen]))
      expect(cached.messages[0]).toBe(before)
    })

    it("leaves unread, previews and other conversations alone", () => {
      const list = [summary("bee"), summary("worker:w1", { unread: 1 })]
      const other = page([asked])
      queryClient.setQueryData(CONVERSATIONS_KEY, list)
      queryClient.setQueryData(conversationMessagesKey("worker:w1"), page([asked]))
      queryClient.setQueryData(conversationMessagesKey("bee"), other)

      applyEventToCaches(queryClient, updateEvent("worker:w1", chosen), idle)

      expect(queryClient.getQueryData(CONVERSATIONS_KEY)).toBe(list)
      expect(queryClient.getQueryState(CONVERSATIONS_KEY)?.isInvalidated).toBe(false)
      expect(queryClient.getQueryData(conversationMessagesKey("bee"))).toBe(other)
    })

    it("keeps the cache and its invalidation when the message is not loaded", () => {
      const loaded = page([message("other", { id: "m9" })])
      queryClient.setQueryData(conversationMessagesKey("worker:w1"), loaded)
      queryClient.invalidateQueries({ queryKey: conversationMessagesKey("worker:w1") })
      vi.advanceTimersByTime(5000)
      const updatedAt = queryClient.getQueryState(conversationMessagesKey("worker:w1"))?.dataUpdatedAt

      applyEventToCaches(queryClient, updateEvent("worker:w1", chosen), idle)

      const state = queryClient.getQueryState(conversationMessagesKey("worker:w1"))
      expect(queryClient.getQueryData(conversationMessagesKey("worker:w1"))).toBe(loaded)
      expect(state?.isInvalidated).toBe(true)
      expect(state?.dataUpdatedAt).toBe(updatedAt)
    })

    it("creates no cache entries for a conversation that is not loaded", () => {
      applyEventToCaches(queryClient, updateEvent("worker:w1", chosen), idle)

      expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
    })
  })

  it("conversation events write nothing when the list is not cached", () => {
    applyEventToCaches(queryClient, messageEvent("worker:w1", message("hi")), idle)

    expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
  })

  const handoffEvent = (workerId: string) =>
    messageEvent("bee", message("do it", {
      sender: { type: "bee" },
      kind: "handoff",
      handoff: { worker_id: workerId, task_id: "t1", task_type: "immediate", conversation_id: `worker:${workerId}` },
    }))

  it.each([
    ["a handoff to a new worker", handoffEvent("new")],
    ["a message in a new worker chat", messageEvent("worker:new", message("hi"))],
    ["a task of a new worker", { ...taskEvent("queued"), worker_id: "new", conversation_id: "worker:new" } as ChatEvent],
    ["the status of a new worker", statusEvent("new", "working")],
  ])("invalidates the workers for %s", (_, event) => {
    seedWorkers()

    applyEventToCaches(queryClient, event, idle)

    expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(true)
  })

  it("leaves workers that have not loaded yet alone", () => {
    queryClient.getQueryCache().build(queryClient, { queryKey: listKey })

    applyEventToCaches(queryClient, statusEvent("new", "working"), idle)

    expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(false)
  })

  it("keeps the workers fresh when every named worker is cached", () => {
    seedWorkers()

    applyEventToCaches(queryClient, handoffEvent("w2"), idle)
    applyEventToCaches(queryClient, messageEvent("worker:w1", message("hi")), idle)
    applyEventToCaches(queryClient, taskEvent("running"), idle)
    applyEventToCaches(queryClient, statusEvent("w2", "working"), idle)

    expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(false)
  })

  it("invalidates the list for a conversation it does not know", () => {
    const list = [summary("bee")]
    queryClient.setQueryData(CONVERSATIONS_KEY, list)

    applyEventToCaches(queryClient, messageEvent("worker:new", message("hi")), idle)

    expect(queryClient.getQueryData(CONVERSATIONS_KEY)).toBe(list)
    expect(queryClient.getQueryState(CONVERSATIONS_KEY)?.isInvalidated).toBe(true)
  })
})

describe("ingestChatEvent", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    vi.useFakeTimers()
    queryClient = new QueryClient()
    queryClient.setQueryData(CONVERSATIONS_KEY, [summary("bee"), summary("worker:w1")])
  })

  afterEach(() => {
    queryClient.clear()
    vi.useRealTimers()
  })

  it("returns the event seq without a gap callback for the first and the next event", () => {
    const onGap = vi.fn()

    expect(ingestChatEvent(queryClient, messageEvent("worker:w1", message("a"), 7), null, idle, onGap)).toBe(7)
    expect(ingestChatEvent(queryClient, messageEvent("worker:w1", message("b"), 8), 7, idle, onGap)).toBe(8)

    expect(onGap).not.toHaveBeenCalled()
    expect(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)![1].unread).toBe(2)
  })

  it.each([
    ["a skipped seq", 3, 9],
    ["a seq reset after a server restart", 40, 1],
  ])("reports %s as a gap", (_, lastSeq, seq) => {
    const onGap = vi.fn()

    const next = ingestChatEvent(queryClient, messageEvent("worker:w1", message("a"), seq), lastSeq, idle, onGap)

    expect(onGap).toHaveBeenCalledTimes(1)
    expect(next).toBe(seq)
  })

  it("counts a message update as a regular event in the seq", () => {
    const onGap = vi.fn()
    const update = updateEvent("worker:w1", message("pick one", { buttons, choice: 0 }), 8)

    let lastSeq = ingestChatEvent(queryClient, messageEvent("worker:w1", message("a"), 7), null, idle, onGap)
    lastSeq = ingestChatEvent(queryClient, update, lastSeq, idle, onGap)
    lastSeq = ingestChatEvent(
      queryClient,
      messageEvent("worker:w1", message("/clear confirm", { id: "u1", sender: { type: "user" } }), 9),
      lastSeq,
      idle,
      onGap,
    )

    expect(lastSeq).toBe(9)
    expect(onGap).not.toHaveBeenCalled()
    expect(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)![1].unread).toBe(1)
  })

  it("reports a gap that a message update skips over", () => {
    const onGap = vi.fn()

    ingestChatEvent(queryClient, updateEvent("worker:w1", message("pick one", { choice: 0 }), 12), 10, idle, onGap)

    expect(onGap).toHaveBeenCalledTimes(1)
  })

  it("applies the event before the gap callback so the invalidation survives", () => {
    const unreadWhenResynced: number[] = []
    const onGap = () => {
      unreadWhenResynced.push(queryClient.getQueryData<ConversationSummary[]>(CONVERSATIONS_KEY)![1].unread)
      queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY })
    }

    ingestChatEvent(queryClient, messageEvent("worker:w1", message("a"), 9), 3, idle, onGap)

    expect(unreadWhenResynced).toEqual([1])
    expect(queryClient.getQueryState(CONVERSATIONS_KEY)?.isInvalidated).toBe(true)
  })
})

describe("reconnectDelay", () => {
  it.each([
    [1, 2000],
    [2, 4000],
    [3, 8000],
    [4, 16_000],
    [5, 30_000],
    [6, 30_000],
    [50, 30_000],
    [5000, 30_000],
  ])("waits a capped backoff before attempt %i", (attempt, delay) => {
    expect(reconnectDelay(attempt)).toBe(delay)
  })
})

describe("resyncCaches", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    vi.useFakeTimers()
    queryClient = new QueryClient()
  })

  afterEach(() => {
    queryClient.clear()
    vi.useRealTimers()
  })

  it("invalidates the conversation list and every workers query", () => {
    const workerKeys = [["workers", "list"], ["workers", "w1"]]
    queryClient.setQueryData(CONVERSATIONS_KEY, [summary("bee")])
    for (const key of workerKeys) queryClient.setQueryData(key, [])
    queryClient.setQueryData(["envs", "bee", "default"], [])

    resyncCaches(queryClient)

    for (const key of [CONVERSATIONS_KEY, ...workerKeys]) {
      expect(queryClient.getQueryState(key)?.isInvalidated).toBe(true)
    }
    expect(queryClient.getQueryState(["envs", "bee", "default"])?.isInvalidated).toBe(false)
  })
})

describe("retryFeedback", () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  const track = () => {
    const states: string[] = []
    return { states, feedback: retryFeedback((state) => states.push(state)) }
  }

  it("holds a fast failure for the feedback window, then reports it", () => {
    const { states, feedback } = track()
    feedback.start()
    feedback.failed()
    expect(states).toEqual(["retrying"])
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS - 1)
    expect(states).toEqual(["retrying"])
    vi.advanceTimersByTime(1)
    expect(states).toEqual(["retrying", "failed"])
  })

  it("waits for a slow attempt past the feedback window", () => {
    const { states, feedback } = track()
    feedback.start()
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS * 5)
    expect(states).toEqual(["retrying"])
    feedback.failed()
    expect(states).toEqual(["retrying", "failed"])
  })

  it("ignores drops that come without a manual retry", () => {
    const { states, feedback } = track()
    feedback.failed()
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS)
    expect(states).toEqual([])
  })

  it("keeps waiting when retried again within the window", () => {
    const { states, feedback } = track()
    feedback.start()
    feedback.failed()
    feedback.start()
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS)
    expect(states).toEqual(["retrying"])
    feedback.failed()
    expect(states).toEqual(["retrying", "failed"])
  })

  it("clears on connect and retries again from failed", () => {
    const { states, feedback } = track()
    feedback.start()
    feedback.failed()
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS)
    feedback.start()
    feedback.reset()
    vi.advanceTimersByTime(RETRY_FEEDBACK_MS)
    expect(states).toEqual(["retrying", "failed", "retrying", "idle"])
  })
})

describe("notifyHandlers", () => {
  it("passes messages to onMessage and task events to onTask", () => {
    const onMessage = vi.fn()
    const onTask = vi.fn()
    const handlers = [{ onMessage, onTask }, {}]
    const msg = message("hi")
    const task = { ...taskEvent("running"), execution_id: "e1" } as ChatEvent

    notifyHandlers(handlers, messageEvent("worker:w1", msg))
    notifyHandlers(handlers, task)
    notifyHandlers(handlers, { type: "worker_status", seq: 3, worker_id: "w1", status: "idle" })

    expect(onMessage).toHaveBeenCalledTimes(1)
    expect(onMessage).toHaveBeenCalledWith("worker:w1", msg)
    expect(onTask).toHaveBeenCalledTimes(1)
    expect(onTask).toHaveBeenCalledWith(task)
  })

  it("passes message updates to onMessageUpdate only", () => {
    const onMessage = vi.fn()
    const onMessageUpdate = vi.fn()
    const handlers = [{ onMessage, onMessageUpdate }, {}]
    const msg = message("pick one", { buttons, choice: 1 })

    notifyHandlers(handlers, updateEvent("bee", msg))
    notifyHandlers(handlers, messageEvent("bee", message("hi")))

    expect(onMessageUpdate).toHaveBeenCalledTimes(1)
    expect(onMessageUpdate).toHaveBeenCalledWith("bee", msg)
    expect(onMessage).toHaveBeenCalledTimes(1)
    expect(onMessage).not.toHaveBeenCalledWith("bee", msg)
  })
})

describe("isPhaseOnly", () => {
  const running = (executionId?: string): TaskEvent => ({
    type: "task",
    seq: 2,
    conversation_id: "worker:w1",
    task_id: "t1",
    worker_id: "w1",
    state: "running",
    execution_id: executionId,
    phase: "working",
  })
  const list = [summary("worker:w1", { activity: { state: "running", execution_id: "e1", phase: "thinking" } })]

  it("is true for the same run reporting a new phase", () => {
    expect(isPhaseOnly(list, running("e1"))).toBe(true)
  })

  it.each([
    ["another run", list, running("e2")],
    ["a run without an id", list, running()],
    ["an idle conversation", [summary("worker:w1")], running("e1")],
    ["an unknown conversation", [summary("worker:w2")], running("e1")],
    ["no cached list", undefined, running("e1")],
    ["a finished task", list, { ...running("e1"), state: "completed" } as TaskEvent],
  ])("is false for %s", (_, conversations, event) => {
    expect(isPhaseOnly(conversations, event)).toBe(false)
  })
})
