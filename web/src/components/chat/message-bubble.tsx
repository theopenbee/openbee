import { memo, useMemo, type ReactNode } from "react"
import { useTranslation } from "react-i18next"
import { ListTreeIcon } from "lucide-react"
import { Badge } from "@/components/arc/badge/badge"
import { AttachmentPreview } from "@/components/chat/attachment-preview"
import { ChoiceButtons } from "@/components/chat/choice-buttons"
import { UiBlockContext, type UiBlockHost } from "@/components/chat/ui-blocks/ui-block-context"
import { ChatMarkdown } from "@/components/chat-markdown"
import { CopyButton } from "@/components/copy-button"
import { ExpandableContent } from "@/components/expandable-content"
import { formatMessageTimestamp } from "@/lib/chat-format"
import type { ChatMessage } from "@/lib/types"
import { hasUiBlocks, uiBlocksToMarkdown, uiLabels } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"

const COLLAPSE_HEIGHT = 640

const COPY_REVEAL =
  "transition-opacity pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100 pointer-fine:focus-within:opacity-100"

export interface MessageSender {
  name: string
  avatar: ReactNode
  via?: string
}

interface MessageBubbleProps {
  message: ChatMessage
  sender: MessageSender | null
  isGroupStart: boolean
  onExpandToggle: () => void
  onShowExecution?: (executionId: string) => void
  onChoose?: (messageId: string, index: number) => Promise<void>
  onCheckItem?: (messageId: string, blockId: string, item: number, checked: boolean) => Promise<void>
  onSubmitForm?: (messageId: string, blockId: string, values: Record<string, string>) => Promise<void>
  body?: ReactNode
}

function Attachments({ paths, hasContent, isUser }: { paths: string[]; hasContent: boolean; isUser: boolean }) {
  if (paths.length === 0) return null
  return (
    <div
      className={cn(
        "flex max-w-full flex-col gap-2",
        hasContent && "mb-2",
        isUser ? "items-end sm:max-w-[min(85%,32rem)]" : "items-start sm:max-w-md"
      )}
    >
      {paths.map((path) => (
        <AttachmentPreview key={path} mediaPath={path} />
      ))}
    </div>
  )
}

function BubbleBody({
  content,
  onExpandToggle,
  expandable = true,
}: {
  content: string
  onExpandToggle: () => void
  expandable?: boolean
}) {
  const markdown = <ChatMarkdown breaks>{content}</ChatMarkdown>
  return (
    <div className="min-w-0 grow rounded-panel bg-surface-muted px-4 py-2.5">
      {expandable ? (
        <ExpandableContent maxHeight={COLLAPSE_HEIGHT} onToggle={onExpandToggle} fadeClassName="h-16 from-surface-muted">
          {markdown}
        </ExpandableContent>
      ) : (
        markdown
      )}
    </div>
  )
}

function ShowExecutionButton({ executionId, onShow }: { executionId: string; onShow: (executionId: string) => void }) {
  const { t } = useTranslation()
  return (
    <button
      type="button"
      onClick={() => onShow(executionId)}
      className={cn(
        "inline-flex items-center gap-1 rounded-control px-1.5 py-0.5 text-secondary hover:bg-surface-muted hover:text-foreground",
        COPY_REVEAL,
      )}
    >
      <ListTreeIcon size={12} strokeWidth={1.75} aria-hidden="true" />
      {t("execution.show")}
    </button>
  )
}

export const MessageBubble = memo(function MessageBubble({
  message,
  sender,
  isGroupStart,
  onExpandToggle,
  onShowExecution,
  onChoose,
  onCheckItem,
  onSubmitForm,
  body,
}: MessageBubbleProps) {
  const { t, i18n } = useTranslation()
  const hasContent = message.content.trim().length > 0
  const mediaPaths = message.media_paths ?? []
  const timestamp = formatMessageTimestamp(message.ts, i18n.language)
  const hasBlocks = useMemo(() => sender !== null && hasUiBlocks(message.content), [sender, message.content])
  const copyValue = hasBlocks ? uiBlocksToMarkdown(message.content, uiLabels(t)) : message.content
  const host = useMemo<UiBlockHost>(
    () => ({
      message,
      onCheck: onCheckItem && ((blockId, item, checked) => onCheckItem(message.id, blockId, item, checked)),
      onSubmit: onSubmitForm && ((blockId, values) => onSubmitForm(message.id, blockId, values)),
    }),
    [message, onCheckItem, onSubmitForm],
  )

  if (!sender) {
    return (
      <div className={cn("group flex min-w-0 flex-col items-end first:mt-0", isGroupStart ? "mt-6" : "mt-2")}>
        {isGroupStart && (
          <div className="mb-2 flex items-baseline gap-2 text-xs">
            <span className="sr-only">{t("chat.you")}</span>
            {timestamp && <time className="text-muted tabular">{timestamp}</time>}
          </div>
        )}

        <Attachments paths={mediaPaths} hasContent={hasContent} isUser />

        {hasContent && (
          <div className="relative min-w-0 max-w-[min(85%,36rem)]">
            <BubbleBody content={message.content} onExpandToggle={onExpandToggle} />
            <span className={cn("absolute top-1 right-full mr-1 inline-flex", COPY_REVEAL)}>
              <CopyButton value={message.content} label={t("chat.copyMessage")} />
            </span>
          </div>
        )}
      </div>
    )
  }

  return (
    <div className="group mt-6 flex min-w-0 gap-3 first:mt-0">
      <div className="w-7 shrink-0">{sender.avatar}</div>
      <div className="flex min-w-0 flex-1 flex-col items-start">
        <div className="mb-1.5 flex min-h-7 min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <span className="truncate font-medium text-foreground">{sender.name}</span>
          {sender.via && (
            <Badge tone="neutral" size="sm">
              {sender.via}
            </Badge>
          )}
          {timestamp && <time className="text-muted tabular">{timestamp}</time>}
          {message.execution_id && onShowExecution && (
            <ShowExecutionButton executionId={message.execution_id} onShow={onShowExecution} />
          )}
        </div>

        {body ?? (
          <>
            <Attachments paths={mediaPaths} hasContent={hasContent} isUser={false} />

            {hasContent && (
              <div className={cn("flex min-w-0 max-w-full items-start gap-0.5", hasBlocks && "w-full")}>
                <UiBlockContext.Provider value={host}>
                  <BubbleBody content={message.content} onExpandToggle={onExpandToggle} expandable={!hasBlocks} />
                </UiBlockContext.Provider>
                <span className={cn("mt-1 inline-flex shrink-0", COPY_REVEAL)}>
                  <CopyButton value={copyValue} label={t("chat.copyMessage")} />
                </span>
              </div>
            )}
          </>
        )}

        {onChoose && message.buttons && message.buttons.length > 0 && (
          <ChoiceButtons
            buttons={message.buttons}
            choice={message.choice}
            onChoose={(index) => onChoose(message.id, index)}
          />
        )}
      </div>
    </div>
  )
})
