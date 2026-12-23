import { useTranslation } from "react-i18next"
import type { UiMetricsBlock, UiTone } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"
import { BlockGroup } from "./block-frame"
import styles from "./ui-blocks.module.css"

const TONE_CLASS: Record<UiTone, string> = {
  positive: "text-success",
  negative: "text-danger",
  neutral: "text-secondary",
}

export function UiMetrics({ block }: { block: UiMetricsBlock }) {
  const { t } = useTranslation()
  return (
    <BlockGroup type="metrics" title={block.title} label={t("uiBlock.metrics")}>
      <dl className={cn(styles.grid, styles.metrics, "m-0")}>
        {block.metrics.map((metric, index) => (
          <div key={index} className={cn(styles.tile, "grid min-w-0 content-start gap-1 border border-border bg-surface p-3")}>
            <dt className="truncate text-xs text-secondary">{metric.label}</dt>
            <dd className="m-0 truncate text-xl font-medium tabular text-foreground">{metric.value}</dd>
            {(metric.change || metric.note) && (
              <dd className="m-0 flex min-w-0 flex-wrap items-baseline gap-x-1.5 text-xs">
                {metric.change && <span className={cn("font-medium tabular", TONE_CLASS[metric.tone])}>{metric.change}</span>}
                {metric.note && <span className="text-muted">{metric.note}</span>}
              </dd>
            )}
          </div>
        ))}
      </dl>
    </BlockGroup>
  )
}
