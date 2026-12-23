import { useState } from "react"
import { useTranslation } from "react-i18next"
import { ArrowLeftIcon, ArrowRightIcon } from "lucide-react"
import { Button } from "@/components/arc/button/button"
import { clampStep, type UiStepsBlock } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"
import { BlockSurface } from "./block-frame"
import { NestedMarkdown } from "./nested-markdown"
import styles from "./ui-blocks.module.css"

export function UiSteps({ block, initialStep = 0 }: { block: UiStepsBlock; initialStep?: number }) {
  const { t } = useTranslation()
  const total = block.steps.length
  const [index, setIndex] = useState(() => clampStep(initialStep, total))
  const step = block.steps[index]
  const go = (next: number) => setIndex(clampStep(next, total))
  const position = t("uiBlock.stepOf", { current: index + 1, total })

  return (
    <BlockSurface type="steps"
      title={block.title}
      label={t("uiBlock.steps")}
      aside={<span className="shrink-0 text-xs text-muted tabular">{position}</span>}
    >
      {total > 1 && (
        <div className="flex gap-1">
          {block.steps.map((item, i) => (
            <button
              key={i}
              type="button"
              className={styles.segment}
              data-done={i <= index || undefined}
              aria-label={`${t("uiBlock.stepOf", { current: i + 1, total })}: ${item.title}`}
              aria-current={i === index ? "step" : undefined}
              onClick={() => go(i)}
            />
          ))}
        </div>
      )}
      <div className="grid min-w-0 gap-2" aria-live="polite">
        {step.image && (
          <img
            src={step.image}
            alt={step.title}
            loading="lazy"
            referrerPolicy="no-referrer"
            className={cn(styles.inner, styles.stepImage, "block w-full")}
          />
        )}
        <p className="m-0 text-sm font-medium text-foreground">
          {total > 1 && <span className="text-muted tabular">{index + 1}. </span>}
          {step.title}
        </p>
        {step.body && <NestedMarkdown>{step.body}</NestedMarkdown>}
      </div>
      {total > 1 && (
        <div className="flex items-center justify-between gap-2">
          <Button type="button" variant="secondary" size="sm" disabled={index === 0} onClick={() => go(index - 1)}>
            <ArrowLeftIcon size={14} strokeWidth={1.75} aria-hidden="true" />
            {t("uiBlock.back")}
          </Button>
          <Button type="button" size="sm" disabled={index === total - 1} onClick={() => go(index + 1)}>
            {t("uiBlock.next")}
            <ArrowRightIcon size={14} strokeWidth={1.75} aria-hidden="true" />
          </Button>
        </div>
      )}
    </BlockSurface>
  )
}
