import { useTranslation } from "react-i18next"
import { CheckIcon } from "lucide-react"
import { useCopyFeedback } from "@/components/arc/lib/use-copy-feedback"
import type { UiSwatchesBlock } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"
import { BlockGroup } from "./block-frame"
import styles from "./ui-blocks.module.css"

export function UiSwatches({ block }: { block: UiSwatchesBlock }) {
  const { t } = useTranslation()
  const { state, activeKey, copy } = useCopyFeedback()
  return (
    <BlockGroup type="swatches" title={block.title} label={t("uiBlock.swatches")}>
      <div className={cn(styles.grid, styles.swatches)}>
        {block.colors.map((color, index) => {
          const hex = color.hex.toUpperCase()
          const copied = state === "copied" && activeKey === String(index)
          return (
            <button
              key={index}
              type="button"
              className={cn(styles.tile, styles.swatch, "flex min-w-0 flex-col overflow-hidden border border-border bg-surface p-0 text-foreground")}
              aria-label={copied ? t("uiBlock.colorCopied", { hex }) : t("uiBlock.copyColor", { hex })}
              onClick={() => void copy(hex, String(index))}
            >
              <span className={cn(styles.color, "block w-full")} style={{ backgroundColor: color.hex }} aria-hidden="true" />
              <span className="grid min-w-0 gap-0.5 px-3 py-2.5">
                {color.name && <span className="truncate text-xs font-medium">{color.name}</span>}
                <span className={cn("flex items-center gap-1 font-mono text-xs", copied ? "text-success" : "text-secondary")}>
                  {hex}
                  {copied && <CheckIcon size={12} strokeWidth={2} aria-hidden="true" />}
                </span>
                {color.note && <span className="text-xs text-muted">{color.note}</span>}
              </span>
            </button>
          )
        })}
      </div>
    </BlockGroup>
  )
}
