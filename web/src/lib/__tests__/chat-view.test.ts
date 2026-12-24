import { describe, expect, it } from "vitest"
import { ApiError } from "../api"
import type { ChatMessage, Worker } from "../types"
import {
  activeTasksOf,
  beeActivity,
  choiceStateOf,
  composerDisabled,
  groupStarts,
  headerSubtitle,
  instructionPreview,
  isChoiceTaken,
  senderDisplay,
  showsHandoffTask,
  statusText,
  workerAvatarStatus,
  beeAvatarStatus,
  taskTypeLabelKey,
} from "../chat-view"

const MIN = 60_000

const t = (key: string, options?: Record<string, unknown>) =>
  options && "count" in options ? `${key}:${options.count}` : key

const worker = (id: string, name: string, status: Worker["status"] = "idle"): Worker => ({
  id,
  name,
  description: "",
  constraints: "",
  work_dir: "",
  engine: "claude",
  status,
  created_at: 0,
  updated_at: 0,
})

const workers = new Map([["w1", worker("w1", "Lin")]])

const message = (sender: ChatMessage["sender"], ts = 0, extra: Partial<ChatMessage> = {}): ChatMessage => ({
  id: `${sender.type}-${sender.id ?? ""}-${ts}`,
  sender,
  kind: "message",
  content: "hi",
  ts,
  ...extra,
})

describe("senderDisplay", () => {
  it("senderDisplay labels bee handoff inside worker chat", () => {
    expect(senderDisplay(message({ type: "bee" }), "worker:w1", workers, t)).toEqual({
      kind: "bee",
      name: "chat.beeLabel",
      via: "bee",
    })
    expect(senderDisplay(message({ type: "bee" }), "bee", workers, t)).toEqual({
      kind: "bee",
      name: "chat.beeLabel",
    })
  })

  it("senderDisplay marks deleted worker", () => {
    expect(senderDisplay(message({ type: "worker", id: "gone" }), "bee", workers, t)).toEqual({
      kind: "worker",
      name: "chat.deletedWorker",
      workerId: "gone",
    })
    expect(senderDisplay(message({ type: "worker", id: "w1" }), "bee", workers, t)).toEqual({
      kind: "worker",
      name: "Lin",
      workerId: "w1",
    })
  })

  it("falls back to the chat's worker when a worker message has no id", () => {
    expect(senderDisplay(message({ type: "worker" }), "worker:w1", workers, t)).toEqual({
      kind: "worker",
      name: "Lin",
      workerId: "w1",
    })
  })

  it("names the user and system senders", () => {
    expect(senderDisplay(message({ type: "user" }), "worker:w1", workers, t)).toEqual({ kind: "user", name: "chat.you" })
    expect(senderDisplay(message({ type: "system" }), "worker:w1", workers, t)).toEqual({
      kind: "system",
      name: "chat.system",
    })
  })
})

describe("groupStarts", () => {
  it("groupStarts splits on sender and five minute gap", () => {
    const messages = [
      message({ type: "user" }, 0),
      message({ type: "user" }, 1 * MIN),
      message({ type: "bee" }, 2 * MIN),
      message({ type: "bee" }, 6 * MIN + 59_999),
      message({ type: "bee" }, 11 * MIN + 59_999),
      message({ type: "worker", id: "w1" }, 12 * MIN),
      message({ type: "worker", id: "w2" }, 12 * MIN),
      message({ type: "worker", id: "w2" }, 13 * MIN),
    ]

    expect(groupStarts(messages)).toEqual([true, false, true, false, true, true, true, false])
  })

  it("returns an empty list for no messages", () => {
    expect(groupStarts([])).toEqual([])
  })

  it("starts a new group on both sides of a new conversation divider", () => {
    const messages = [
      message({ type: "system" }, 0),
      message({ type: "system" }, 1 * MIN, { kind: "reset", content: "" }),
      message({ type: "system" }, 2 * MIN),
      message({ type: "system" }, 3 * MIN),
    ]

    expect(groupStarts(messages)).toEqual([true, true, true, false])
  })
})

describe("beeActivity", () => {
  it("shows the server activity of a Bee run", () => {
    const running = { state: "running", execution_id: "bee-1" } as const
    expect(beeActivity(running, false)).toEqual(running)
    expect(beeActivity(running, true)).toEqual(running)
  })

  it("bridges the gap before the Bee run starts", () => {
    expect(beeActivity({ state: "idle" }, true)).toEqual({ state: "running" })
    expect(beeActivity({ state: "idle" }, false)).toEqual({ state: "idle" })
  })
})

describe("composerDisabled", () => {
  it("composerDisabled is false while busy", () => {
    expect(composerDisabled({ state: "running" })).toBe(false)
    expect(composerDisabled({ state: "queued", queued_ahead: 3 })).toBe(false)
    expect(composerDisabled({ state: "idle" })).toBe(false)
  })
})

describe("statusText", () => {
  it("prefers the conversation activity over the worker status", () => {
    expect(statusText({ state: "queued", queued_ahead: 2 }, worker("w1", "Lin", "error"), t)).toBe("chat.status.queued:2")
    expect(statusText({ state: "running" }, worker("w1", "Lin", "error"), t)).toBe("chat.status.running")
  })

  it("counts zero ahead when the position is unknown", () => {
    expect(statusText({ state: "queued" }, undefined, t)).toBe("chat.status.queued:0")
  })

  it("falls back to error or idle when nothing runs", () => {
    expect(statusText({ state: "idle" }, worker("w1", "Lin", "error"), t)).toBe("statuses.error")
    expect(statusText({ state: "idle" }, worker("w1", "Lin", "working"), t)).toBe("statuses.idle")
    expect(statusText({ state: "idle" }, undefined, t)).toBe("statuses.idle")
  })

  it("says thinking while the run is in its thinking phase", () => {
    expect(statusText({ state: "running", phase: "thinking" }, undefined, t)).toBe("avatarState.thinking")
    expect(statusText({ state: "running", phase: "working" }, undefined, t)).toBe("chat.status.running")
  })
})

describe("workerAvatarStatus", () => {
  it("follows the run phase while a task runs", () => {
    expect(workerAvatarStatus("idle", { state: "running", phase: "thinking" })).toBe("thinking")
    expect(workerAvatarStatus("idle", { state: "running", phase: "working" })).toBe("working")
    expect(workerAvatarStatus("idle", { state: "running" })).toBe("working")
  })

  it("waits while queued and falls back to the worker status", () => {
    expect(workerAvatarStatus("working", { state: "queued", queued_ahead: 1 })).toBe("queued")
    expect(workerAvatarStatus("error", { state: "idle" })).toBe("error")
    expect(workerAvatarStatus(undefined, undefined)).toBeUndefined()
  })
})

describe("beeAvatarStatus", () => {
  it("thinks whenever the Bee is busy unless it reports work", () => {
    expect(beeAvatarStatus({ state: "running", phase: "working" }, false)).toBe("working")
    expect(beeAvatarStatus({ state: "running" }, false)).toBe("thinking")
    expect(beeAvatarStatus({ state: "queued" }, false)).toBe("thinking")
    expect(beeAvatarStatus({ state: "idle" }, true)).toBe("thinking")
    expect(beeAvatarStatus({ state: "idle" }, false)).toBe("idle")
  })
})

describe("headerSubtitle", () => {
  const engines = [{ id: "claude", name: "Claude Code" }]
  const lin = (engine: string, description: string): Worker => ({ ...worker("w1", "Lin"), engine, description })

  it("joins the engine name and the description", () => {
    expect(headerSubtitle(lin("claude", "Builds openbee"), engines)).toBe("Claude Code · Builds openbee")
  })

  it("falls back to the engine id when it is not enabled", () => {
    expect(headerSubtitle(lin("codex", ""), engines)).toBe("codex")
  })

  it("collapses whitespace in the description to one line", () => {
    expect(headerSubtitle(lin("", "  Fix bugs.\n\n- ship   fast  "), engines)).toBe("Fix bugs. - ship fast")
  })

  it("is empty without an engine, a description or a worker", () => {
    expect(headerSubtitle(lin("", " \n "), engines)).toBe("")
    expect(headerSubtitle(undefined, engines)).toBe("")
  })

  it("puts the model of the worker's engine after the engine name", () => {
    const modeled = { ...lin("claude", "Builds openbee"), engine_models: { claude: "opus", pi: "deepseek/deepseek-flash" } }
    expect(headerSubtitle(modeled, engines)).toBe("Claude Code · opus · Builds openbee")
    expect(headerSubtitle({ ...modeled, engine_models: { pi: "deepseek/deepseek-flash" } }, engines)).toBe(
      "Claude Code · Builds openbee",
    )
  })

  it("shows the default engine when the worker has a model for it", () => {
    const withPi = [...engines, { id: "pi", name: "Pi" }]
    const follower = { ...lin("", "Builds openbee"), engine_models: { pi: "deepseek/deepseek-flash" } }
    expect(headerSubtitle(follower, withPi, "pi")).toBe("Pi · deepseek/deepseek-flash · Builds openbee")
    expect(headerSubtitle(follower, withPi, "claude")).toBe("Builds openbee")
    expect(headerSubtitle(follower, withPi)).toBe("Builds openbee")
  })

  it("shows the default model when the worker has none of its own", () => {
    const defaults = { claude: "sonnet" }
    expect(headerSubtitle(lin("claude", "Builds openbee"), engines, undefined, defaults)).toBe(
      "Claude Code · sonnet · Builds openbee",
    )
    expect(headerSubtitle(lin("", "Builds openbee"), engines, "claude", defaults)).toBe(
      "Claude Code · sonnet · Builds openbee",
    )
  })
})

describe("activeTasksOf", () => {
  const tasks = [{ id: "t1", instruction: "ship it", type: "immediate" }]

  it("reads the active tasks of a 409 clear error", () => {
    const error = new ApiError(409, "active tasks", undefined, undefined, { error: "active tasks", active_tasks: tasks })

    expect(activeTasksOf(error)).toEqual(tasks)
  })

  it("returns null for other errors", () => {
    expect(activeTasksOf(new ApiError(500, "boom", undefined, undefined, { active_tasks: tasks }))).toBeNull()
    expect(activeTasksOf(new ApiError(409, "conflict"))).toBeNull()
    expect(activeTasksOf(new ApiError(409, "conflict", undefined, undefined, { active_tasks: "x" }))).toBeNull()
    expect(activeTasksOf(new Error("network"))).toBeNull()
    expect(activeTasksOf(undefined)).toBeNull()
  })

  it("drops malformed entries", () => {
    const error = new ApiError(409, "active tasks", undefined, undefined, {
      active_tasks: [...tasks, { id: 2 }, null, "t3"],
    })

    expect(activeTasksOf(error)).toEqual(tasks)
  })
})

describe("isChoiceTaken", () => {
  it("is true only for a 409 from the server", () => {
    expect(isChoiceTaken(new ApiError(409, "button already chosen"))).toBe(true)
    expect(isChoiceTaken(new ApiError(503, "message queue is full"))).toBe(false)
    expect(isChoiceTaken(new ApiError(404, "message not found"))).toBe(false)
    expect(isChoiceTaken(new Error("network"))).toBe(false)
  })
})

describe("choiceStateOf", () => {
  it("leaves every button open before a choice", () => {
    expect([0, 1].map((index) => choiceStateOf(index, undefined, null))).toEqual(["open", "open"])
  })

  it("loads the clicked button and disables the others while sending", () => {
    expect([0, 1, 2].map((index) => choiceStateOf(index, undefined, 1))).toEqual(["disabled", "loading", "disabled"])
  })

  it("marks the chosen button and disables the others after a choice", () => {
    expect([0, 1, 2].map((index) => choiceStateOf(index, 0, null))).toEqual(["chosen", "disabled", "disabled"])
    expect([0, 1].map((index) => choiceStateOf(index, 1, 0))).toEqual(["disabled", "chosen"])
  })
})

describe("taskTypeLabelKey", () => {
  it("labels only countdown and scheduled tasks", () => {
    expect(taskTypeLabelKey("countdown")).toBe("chat.taskType.countdown")
    expect(taskTypeLabelKey("scheduled")).toBe("chat.taskType.scheduled")
    expect(taskTypeLabelKey("immediate")).toBeNull()
  })
})

describe("instructionPreview", () => {
  it("keeps the first three non-blank lines", () => {
    expect(instructionPreview("  one\n\n two \nthree\nfour")).toBe("one\ntwo\nthree")
  })
})

describe("showsHandoffTask", () => {
  const handoff = (taskId: string): ChatMessage =>
    message({ type: "bee" }, 1, {
      kind: "handoff",
      handoff: { worker_id: "w1", task_id: taskId, task_type: "immediate", conversation_id: "worker:w1" },
    })

  it("matches a task shown in a handoff card", () => {
    expect(showsHandoffTask([message({ type: "user" }), handoff("t1"), handoff("t2")], "t2")).toBe(true)
  })

  it("ignores other tasks and plain messages", () => {
    expect(showsHandoffTask([handoff("t1")], "t3")).toBe(false)
    expect(showsHandoffTask([message({ type: "worker", id: "w1" })], "t1")).toBe(false)
    expect(showsHandoffTask([], "t1")).toBe(false)
  })
})
