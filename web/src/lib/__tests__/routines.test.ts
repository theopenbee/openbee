import { describe, expect, it } from "vitest"
import { nextRunOf, routinesOf } from "@/lib/routines"
import type { WorkerTask } from "@/lib/types"

function task(id: string, extra: Partial<WorkerTask> = {}): WorkerTask {
  return { id, instruction: id, type: "scheduled", status: "pending", platform: "local", created_at: 0, ...extra }
}

describe("routinesOf", () => {
  it("puts the soonest run first and unscheduled tasks last", () => {
    const out = routinesOf([
      task("later", { next_run_at: 300 }),
      task("none"),
      task("soon", { type: "countdown", scheduled_at: 100 }),
      task("middle", { next_run_at: 200 }),
    ])
    expect(out.map((r) => r.id)).toEqual(["soon", "middle", "later", "none"])
  })

  it("keeps the original order for ties", () => {
    const out = routinesOf([task("a", { next_run_at: 5 }), task("b", { next_run_at: 5 })])
    expect(out.map((r) => r.id)).toEqual(["a", "b"])
  })

  it("collapses whitespace in the instruction and keeps the latest run", () => {
    const run = { id: "r1", status: "completed" as const, started_at: 1, completed_at: 2 }
    const [only] = routinesOf([task("t", { instruction: "  Send\n the   digest ", cron_expr: "0 9 * * 1", last_run: run })])
    expect(only).toMatchObject({ instruction: "Send the digest", cron: "0 9 * * 1", run })
  })
})

describe("nextRunOf", () => {
  it("prefers the next run over the scheduled time", () => {
    expect(nextRunOf(task("t", { next_run_at: 9, scheduled_at: 4 }))).toBe(9)
    expect(nextRunOf(task("t", { scheduled_at: 4 }))).toBe(4)
    expect(nextRunOf(task("t"))).toBe(0)
  })
})
