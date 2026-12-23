import { ChatMarkdown } from "@/components/chat-markdown"
import { cn } from "@/lib/utils"
import { UiBlockContext } from "./ui-block-context"
import styles from "./ui-blocks.module.css"

export function NestedMarkdown({ children, className }: { children: string; className?: string }) {
  return (
    <UiBlockContext.Provider value={null}>
      <ChatMarkdown breaks className={cn(styles.body, className)}>
        {children}
      </ChatMarkdown>
    </UiBlockContext.Provider>
  )
}
