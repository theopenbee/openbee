import type { ExecutionSummary, WorkerTask } from "@/lib/types"

export interface Routine {
  id: string
  instruction: string
  type: string
  cron: string
  next: number
  run: ExecutionSummary | null
}

export function nextRunOf(task: WorkerTask): number {
  return task.next_run_at ?? task.scheduled_at ?? 0
}

export function routinesOf(tasks: readonly WorkerTask[]): Routine[] {
  const items = tasks.map((task) => ({
    id: task.id,
    instruction: task.instruction.split(/\s+/).filter(Boolean).join(" "),
    type: task.type,
    cron: task.cron_expr ?? "",
    next: nextRunOf(task),
    run: task.last_run ?? null,
  }))
  return items.sort((a, b) => {
    if (a.next === b.next) return 0
    if (a.next === 0) return 1
    if (b.next === 0) return -1
    return a.next - b.next
  })
}
