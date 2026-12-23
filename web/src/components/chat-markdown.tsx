import { Streamdown, type ControlsConfig, type LinkSafetyConfig, type PluginConfig } from "streamdown"
import { code } from "@streamdown/code"
import { UiBlockRenderer } from "@/components/chat/ui-blocks/ui-block"
import { LinkSafetyDialog } from "@/components/link-safety-dialog"
import { UI_BLOCK_LANGUAGE } from "@/lib/ui-blocks"
import { CHAT_REMARK_PLUGINS } from "@/lib/markdown"
import { cn } from "@/lib/utils"
import styles from "./chat-markdown.module.css"

const STREAMDOWN_PLUGINS: PluginConfig = {
  code,
  renderers: [{ language: UI_BLOCK_LANGUAGE, component: UiBlockRenderer }],
}

const LINK_SAFETY: LinkSafetyConfig = {
  enabled: true,
  renderModal: (props) => <LinkSafetyDialog {...props} />,
}

export function ChatMarkdown({
  children,
  breaks = false,
  controls,
  className,
}: {
  children: string
  breaks?: boolean
  controls?: ControlsConfig
  className?: string
}) {
  return (
    <div className={cn(styles.root, className)}>
      <Streamdown
        mode="static"
        plugins={STREAMDOWN_PLUGINS}
        remarkPlugins={breaks ? CHAT_REMARK_PLUGINS : undefined}
        controls={controls}
        linkSafety={LINK_SAFETY}
      >
        {children}
      </Streamdown>
    </div>
  )
}
