import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Checkbox } from "@/components/arc/checkbox/checkbox"
import { checkedItems, toggleItem, withOverrides, type UiChecklistBlock } from "@/lib/ui-blocks"
import type { UiBlockState } from "@/lib/types"
import { BlockSurface } from "./block-frame"
import styles from "./ui-blocks.module.css"

export function UiChecklist({
  block,
  state,
  onCheck,
}: {
  block: UiChecklistBlock
  state?: UiBlockState
  onCheck?: (item: number, checked: boolean) => Promise<void>
}) {
  const { t } = useTranslation()
  const [overrides, setOverrides] = useState<Record<number, boolean>>({})
  const checked = withOverrides(checkedItems(block, state), overrides)
  const done = checked.filter(Boolean).length
  const editable = Boolean(onCheck)

  const override = (index: number, value: boolean | undefined) =>
    setOverrides((current) => {
      const next = { ...current }
      if (value === undefined) delete next[index]
      else next[index] = value
      return next
    })

  const toggle = (index: number, value: boolean) => {
    if (!onCheck || overrides[index] !== undefined) return
    void toggleItem(index, value, { override, send: onCheck })
  }

  return (
    <BlockSurface type="checklist"
      title={block.title}
      label={t("uiBlock.checklist")}
      aside={<span className="shrink-0 text-xs text-muted tabular">{t("uiBlock.progress", { done, total: checked.length })}</span>}
    >
      <ul className="m-0 grid list-none gap-2 p-0">
        {block.items.map((item, index) => (
          <li key={index} className={styles.item} data-checked={checked[index] || undefined}>
            <Checkbox
              label={item.label}
              checked={checked[index]}
              disabled={!editable}
              onCheckedChange={(value) => toggle(index, value === true)}
            />
          </li>
        ))}
      </ul>
    </BlockSurface>
  )
}
