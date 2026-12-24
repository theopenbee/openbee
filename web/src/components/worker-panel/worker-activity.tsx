import { useMemo } from "react"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import { ChevronRightIcon, ClockIcon, ListTreeIcon, RepeatIcon } from "lucide-react"
import { Alert } from "@/components/arc/alert/alert"
import { Button } from "@/components/arc/button/button"
import { RunStatusIcon } from "@/components/chat/run-status-icon"
import { useNow } from "@/components/plugin-ui"
import { WorkerAvatar } from "@/components/worker-avatar"
import { useConversations } from "@/hooks/use-conversations"
import { executionQuery } from "@/hooks/use-execution"
import { useWorkerTasks, workerTasksMissing } from "@/hooks/use-workers"
import { formatMessageTimestamp } from "@/lib/chat-format"
import { workerConversationId } from "@/lib/conversations"
import { formatDuration, handoffRunLabel } from "@/lib/execution"
import { routinesOf, type Routine } from "@/lib/routines"
import { workerAvatarStatus } from "@/lib/chat-view"
import type { AvatarStatus, Worker } from "@/lib/types"
import { cn, getErrorMessage } from "@/lib/utils"

const CARD = "rounded-tile border border-border bg-surface"
const COUNTDOWN = "countdown"

function collapse(text: string): string {
  return text.split(/\s+/).filter(Boolean).join(" ")
}

interface ShowRun {
  onShowRun: (executionId: string) => void
}

export function CurrentRunCard({ worker, onShowRun }: { worker: Worker } & ShowRun) {
  const { data: conversations } = useConversations()
  const activity = conversations?.find((item) => item.id === workerConversationId(worker.id))?.activity
  const runId = activity?.state === "running" ? activity.execution_id : undefined
  if (!runId) return null
  return (
    <RunCard
      key={runId}
      runId={runId}
      worker={worker}
      status={workerAvatarStatus(worker.status, activity)}
      onShowRun={onShowRun}
    />
  )
}

interface RunCardProps extends ShowRun {
  runId: string
  worker: Worker
  status: AvatarStatus | undefined
}

function RunCard({ runId, worker, status, onShowRun }: RunCardProps) {
  const { t } = useTranslation()
  const { data } = useQuery({ ...executionQuery(runId), refetchInterval: false })
  const now = useNow(true)
  const started = data?.started_at ?? 0
  const instruction = data ? collapse(data.instruction) : ""

  return (
    <section aria-label={t("worker.currentRun")} className={cn(CARD, "grid justify-items-start gap-3 p-4")}>
      <div className="flex w-full min-w-0 items-center gap-3">
        <WorkerAvatar workerId={worker.id} name={worker.name} avatar={worker.avatar} status={status} size="sm" />
        <div className="grid min-w-0 flex-1">
          <h3 className="truncate text-sm font-medium text-foreground">{t("worker.currentRun")}</h3>
          <p className="truncate text-xs text-secondary tabular">
            {started
              ? t("execution.elapsed", { duration: formatDuration(Math.max(0, now - started), t) })
              : t("execution.status.running")}
          </p>
        </div>
      </div>
      {instruction && <p className="line-clamp-3 text-sm text-secondary">{instruction}</p>}
      <Button variant="secondary" size="sm" onClick={() => onShowRun(runId)}>
        <ListTreeIcon size={16} strokeWidth={1.75} aria-hidden="true" />
        {t("execution.show")}
      </Button>
    </section>
  )
}

export function WorkerRoutines({ workerId, onShowRun }: { workerId: string } & ShowRun) {
  const { t } = useTranslation()
  const { data, error, refetch } = useWorkerTasks(workerId)
  const items = useMemo(() => routinesOf(data ?? []), [data])

  if (error && !data && !workerTasksMissing(error)) {
    return (
      <Alert tone="danger" title={t("worker.routinesLoadError")}>
        <span className="grid justify-items-start gap-3">
          <span>{getErrorMessage(error)}</span>
          <Button variant="secondary" size="sm" onClick={() => refetch()}>
            {t("common.retry")}
          </Button>
        </span>
      </Alert>
    )
  }
  if (items.length === 0) return null

  return (
    <section className="grid gap-2">
      <h3 className="text-sm font-medium text-foreground">{t("worker.routines")}</h3>
      <ul className={cn(CARD, "overflow-hidden")}>
        {items.map((item, index) => (
          <li key={item.id} className={cn(index > 0 && "border-t border-border")}>
            <RoutineRow item={item} onShowRun={onShowRun} />
          </li>
        ))}
      </ul>
    </section>
  )
}

function RoutineRow({ item, onShowRun }: { item: Routine } & ShowRun) {
  const { t, i18n } = useTranslation()
  const countdown = item.type === COUNTDOWN
  const Icon = countdown ? ClockIcon : RepeatIcon
  const kind = item.cron ? (
    <code className="shrink-0 font-mono">{item.cron}</code>
  ) : countdown ? (
    <span className="shrink-0">{t("chat.taskType.countdown")}</span>
  ) : null
  const run = item.run
  const row = "flex w-full min-w-0 items-start gap-2.5 px-3.5 py-3 text-left"

  const body = (
    <>
      <Icon size={16} strokeWidth={1.75} aria-hidden="true" className="mt-0.5 shrink-0 text-secondary" />
      <span className="grid min-w-0 flex-1 justify-items-start gap-1">
        <span className="max-w-full truncate text-sm text-foreground">{item.instruction}</span>
        <span className="flex max-w-full min-w-0 items-center gap-1.5 text-xs text-secondary">
          {kind}
          {kind && item.next > 0 && <span aria-hidden="true">·</span>}
          {item.next > 0 && (
            <span className="truncate tabular">
              {t("worker.routinesNext", { time: formatMessageTimestamp(item.next, i18n.language) })}
            </span>
          )}
        </span>
        {run && (
          <span className="flex max-w-full min-w-0 items-center gap-1.5 text-xs">
            <RunStatusIcon status={run.status} size={12} />
            <span className={cn("truncate", run.status === "failed" ? "text-danger" : "text-secondary")}>
              {handoffRunLabel(run, true, t)}
            </span>
          </span>
        )}
      </span>
      {run && (
        <ChevronRightIcon
          size={16}
          strokeWidth={1.75}
          aria-hidden="true"
          className="shrink-0 self-center text-secondary transition-colors group-hover:text-foreground"
        />
      )}
    </>
  )

  if (!run) return <div className={row}>{body}</div>
  return (
    <button
      type="button"
      className={cn(row, "group transition-colors duration-150 hover:bg-surface-muted")}
      onClick={() => onShowRun(run.id)}
    >
      {body}
    </button>
  )
}
