import { useState } from "react"
import { Link, useSearchParams } from "react-router-dom"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"
import { ChevronLeftIcon, SquareIcon, SquarePenIcon } from "lucide-react"
import { Alert } from "@/components/arc/alert/alert"
import { Avatar } from "@/components/arc/avatar/avatar"
import { Badge } from "@/components/arc/badge/badge"
import { Button } from "@/components/arc/button/button"
import { Dialog, DialogContent } from "@/components/arc/dialog/dialog"
import { Tooltip } from "@/components/arc/tooltip/tooltip"
import { BeeAvatar } from "@/components/chat/bee-avatar"
import { WorkerAvatar } from "@/components/worker-avatar"
import { useCommand, useShortcutText } from "@/hooks/use-command"
import { useClearConversation, useStopConversation } from "@/hooks/use-conversations"
import { activeTasksOf, taskTypeLabelKey } from "@/lib/chat-view"
import { BEE_CONVERSATION } from "@/lib/conversations"
import { DEFAULT_PANEL_SECTION, panelFromSearch, panelToSearch } from "@/lib/routes"
import type { ActiveTask, AvatarStatus, ConversationId, Worker } from "@/lib/types"
import { getErrorMessage } from "@/lib/utils"

interface ChatHeaderProps {
  conversation: ConversationId
  worker: Worker | undefined
  name: string
  subtitle: string
  busy: boolean
  avatarStatus?: AvatarStatus
  onCleared: () => void
}

const HEADER = "flex h-12 shrink-0 items-center gap-2.5 px-3 md:px-4"

export function ChatBackLink() {
  const { t } = useTranslation()
  return (
    <Link
      to="/chat"
      aria-label={t("chat.back")}
      className="grid size-10 shrink-0 place-items-center rounded-control text-secondary transition-colors hover:bg-surface-muted hover:text-foreground md:hidden"
    >
      <ChevronLeftIcon size={20} strokeWidth={1.75} aria-hidden="true" />
    </Link>
  )
}

export function ChatHeaderPlaceholder() {
  return (
    <header className={HEADER}>
      <ChatBackLink />
    </header>
  )
}

export function ChatHeader({ conversation, worker, name, subtitle, busy, avatarStatus, onCleared }: ChatHeaderProps) {
  const { t } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const isBee = conversation === BEE_CONVERSATION
  const panelOpen = panelFromSearch(searchParams)?.mode === "worker"
  const panelLabel = t(panelOpen ? "chat.closePanel" : "chat.openPanel")

  const togglePanel = () =>
    setSearchParams((current) =>
      panelToSearch(panelOpen ? null : { mode: "worker", section: DEFAULT_PANEL_SECTION }, current),
    )

  return (
    <header className={HEADER}>
      <ChatBackLink />
      {isBee ? (
        <BeeAvatar status={avatarStatus} size="sm" />
      ) : worker ? (
        <WorkerAvatar workerId={worker.id} name={worker.name} avatar={worker.avatar} status={avatarStatus} size="sm" />
      ) : (
        <Avatar name="?" size="sm" aria-hidden="true" />
      )}
      <div className="grid min-w-0 flex-1 justify-items-start">
        <h1 className="flex max-w-full min-w-0">
          {isBee ? (
            <span className="truncate text-sm font-medium text-foreground">{name}</span>
          ) : (
            <Tooltip content={panelLabel} side="bottom">
              <button
                type="button"
                onClick={togglePanel}
                aria-expanded={panelOpen}
                className="-mx-2 min-w-0 truncate rounded-control px-2 text-left text-sm font-medium text-foreground transition-colors hover:bg-surface-muted"
              >
                {name}
              </button>
            </Tooltip>
          )}
        </h1>
        {subtitle && <p className="max-w-full truncate text-xs text-secondary">{subtitle}</p>}
      </div>
      <div className="flex shrink-0 items-center gap-1">
        {!isBee && busy && <StopButton conversation={conversation} />}
        <NewConversationButton conversation={conversation} isBee={isBee} onCleared={onCleared} />
      </div>
    </header>
  )
}

function StopButton({ conversation }: { conversation: ConversationId }) {
  const { t } = useTranslation()
  const stop = useStopConversation(conversation)

  const handleStop = () =>
    stop.mutate(undefined, {
      onError: (error) => toast.error(t("chat.stopFailed"), { description: getErrorMessage(error) }),
    })

  return (
    <Button variant="secondary" size="sm" loading={stop.isPending} onClick={handleStop}>
      <SquareIcon size={14} strokeWidth={1.75} aria-hidden="true" />
      {t("chat.stop")}
    </Button>
  )
}

interface NewConversationButtonProps {
  conversation: ConversationId
  isBee: boolean
  onCleared: () => void
}

function NewConversationButton({ conversation, isBee, onCleared }: NewConversationButtonProps) {
  const { t } = useTranslation()
  const clear = useClearConversation(conversation)
  const [open, setOpen] = useState(false)
  const [activeTasks, setActiveTasks] = useState<ActiveTask[] | null>(null)
  const label = t("chat.newConversation")
  const shortcut = useShortcutText("newConversation")
  const failed = clear.error !== null && activeTasksOf(clear.error) === null

  const show = () => {
    clear.reset()
    setActiveTasks(null)
    setOpen(true)
  }
  useCommand("newConversation", show)

  const run = async (force: boolean) => {
    try {
      await clear.mutateAsync(force)
      setOpen(false)
      onCleared()
    } catch (error) {
      const tasks = activeTasksOf(error)
      if (tasks) setActiveTasks(tasks)
    }
  }

  const description = activeTasks
    ? t("chat.newConversationActive")
    : t(isBee ? "chat.newConversationConfirmBee" : "chat.newConversationConfirm")

  return (
    <>
      <Tooltip content={`${label} ${shortcut}`}>
        <Button variant="ghost" size="sm" aria-label={label} onClick={show}>
          <SquarePenIcon size={18} strokeWidth={1.75} aria-hidden="true" />
        </Button>
      </Tooltip>
      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!clear.isPending) setOpen(next)
        }}
      >
        <DialogContent title={label} description={description}>
          <div className="grid gap-4">
            {activeTasks && activeTasks.length > 0 && <ActiveTaskList tasks={activeTasks} />}
            {failed && (
              <Alert tone="danger" title={t("chat.newConversationFailed")}>
                {getErrorMessage(clear.error)}
              </Alert>
            )}
            <div className="flex justify-end gap-2">
              <Button variant="secondary" onClick={() => setOpen(false)} disabled={clear.isPending}>
                {t("common.cancel")}
              </Button>
              {activeTasks ? (
                <Button variant="danger" loading={clear.isPending} onClick={() => void run(true)}>
                  {t("chat.stopAndRestart")}
                </Button>
              ) : (
                <Button loading={clear.isPending} onClick={() => void run(false)}>
                  {label}
                </Button>
              )}
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}

function ActiveTaskList({ tasks }: { tasks: ActiveTask[] }) {
  const { t } = useTranslation()
  return (
    <ul className="grid max-h-64 gap-2 overflow-y-auto">
      {tasks.map((task) => {
        const typeKey = taskTypeLabelKey(task.type)
        return (
          <li key={task.id} className="grid justify-items-start gap-1.5 rounded-inset border border-border bg-surface-muted px-3 py-2.5">
            <p className="line-clamp-2 text-sm text-foreground">{task.instruction}</p>
            {typeKey && (
              <Badge tone="neutral" size="sm">
                {t(typeKey)}
              </Badge>
            )}
          </li>
        )
      })}
    </ul>
  )
}
