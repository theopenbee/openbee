import { useMemo } from "react"
import { CodeBlock, CodeBlockCopyButton, CodeBlockDownloadButton, type CustomRendererProps } from "streamdown"
import { parseUiBlock, type UiBlock } from "@/lib/ui-blocks"
import { useUiBlockHost, type UiBlockHost } from "./ui-block-context"
import { UiCards } from "./ui-cards"
import { UiChart } from "./ui-chart"
import { UiChecklist } from "./ui-checklist"
import { UiForm } from "./ui-form"
import { UiMetrics } from "./ui-metrics"
import { UiSteps } from "./ui-steps"
import { UiSwatches } from "./ui-swatches"

function FallbackCode({ code, language, isIncomplete }: CustomRendererProps) {
  return (
    <CodeBlock code={code} language={language} isIncomplete={isIncomplete}>
      <CodeBlockDownloadButton code={code} language={language} />
      <CodeBlockCopyButton code={code} />
    </CodeBlock>
  )
}

export function UiBlockView({ block, host }: { block: UiBlock; host: UiBlockHost }) {
  const id = block.id
  const state = id ? host.message.ui_state?.[id] : undefined
  switch (block.type) {
    case "chart":
      return <UiChart block={block} />
    case "steps":
      return <UiSteps block={block} />
    case "cards":
      return <UiCards block={block} />
    case "swatches":
      return <UiSwatches block={block} />
    case "metrics":
      return <UiMetrics block={block} />
    case "checklist": {
      const onCheck = host.onCheck
      return (
        <UiChecklist
          block={block}
          state={state}
          onCheck={id && onCheck ? (item, checked) => onCheck(id, item, checked) : undefined}
        />
      )
    }
    case "form": {
      const onSubmit = host.onSubmit
      return (
        <UiForm
          key={id ? `${host.message.id}:${id}` : undefined}
          block={block}
          state={state}
          onSubmit={id && onSubmit ? (values) => onSubmit(id, values) : undefined}
        />
      )
    }
  }
}

export function UiBlockRenderer(props: CustomRendererProps) {
  const host = useUiBlockHost()
  const { code, isIncomplete } = props
  const block = useMemo(() => (host && !isIncomplete ? parseUiBlock(code) : null), [host, code, isIncomplete])
  if (!host || !block) return <FallbackCode {...props} />
  return <UiBlockView block={block} host={host} />
}
