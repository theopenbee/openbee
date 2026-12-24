import { Link } from "react-router-dom"
import { useTranslation } from "react-i18next"
import { BeeAvatar } from "@/components/chat/bee-avatar"
import { WorkerAvatar } from "@/components/worker-avatar"
import { beeAvatarStatus, workerAvatarStatus } from "@/lib/chat-view"
import { conversationPath, previewText } from "@/lib/conversations"
import { formatListTime } from "@/lib/format"
import type { ConversationSummary, Worker } from "@/lib/types"
import { cn } from "@/lib/utils"

const MAX_UNREAD = 99

interface ConversationRowProps {
  conversation: ConversationSummary
  workers: Map<string, Worker>
  beeBusy?: boolean
  active: boolean
  now: number
}

export function ConversationRow({ conversation, workers, beeBusy, active, now }: ConversationRowProps) {
  const { t, i18n } = useTranslation()
  const worker = conversation.worker_id ? workers.get(conversation.worker_id) : undefined
  const last = conversation.last_message
  const name = worker ? worker.name : t("chat.beeLabel")
  const preview = last ? previewText(last, workers, t) : (worker?.description ?? "")
  const unread = conversation.unread > MAX_UNREAD ? `${MAX_UNREAD}+` : String(conversation.unread)

  return (
    <Link
      to={conversationPath(conversation.id)}
      aria-current={active ? "page" : undefined}
      className={cn(
        "flex min-w-0 items-center gap-3 rounded-control px-2.5 py-2 transition-colors duration-150 hover:bg-selected/60",
        active && "bg-selected hover:bg-selected",
      )}
    >
      {worker ? (
        <WorkerAvatar
          workerId={worker.id}
          name={worker.name}
          avatar={worker.avatar}
          status={workerAvatarStatus(worker.status, conversation.activity)}
        />
      ) : (
        <BeeAvatar status={beeAvatarStatus(conversation.activity, Boolean(beeBusy))} />
      )}
      <span className="grid min-w-0 flex-1 gap-0.5">
        <span className="flex min-w-0 items-baseline gap-2">
          <span className="truncate text-sm font-medium text-foreground">{name}</span>
          {last && (
            <time
              dateTime={new Date(last.ts).toISOString()}
              className="ml-auto shrink-0 text-xs text-muted tabular"
            >
              {formatListTime(last.ts, now, i18n.language, t("chat.yesterday"))}
            </time>
          )}
        </span>
        <span className="flex h-5 min-w-0 items-center gap-2">
          <span className={cn("truncate text-xs", last ? "text-secondary" : "text-muted")}>{preview}</span>
          {conversation.unread > 0 && (
            <span className="ml-auto inline-flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-ink px-1.5 text-xs leading-none font-medium text-on-ink tabular">
              {unread}
            </span>
          )}
        </span>
      </span>
    </Link>
  )
}
