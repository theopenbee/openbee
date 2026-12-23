import { useMemo } from "react"
import { useTranslation } from "react-i18next"
import { BarChart } from "@/components/arc/bar-chart/bar-chart"
import { DonutChart } from "@/components/arc/donut-chart/donut-chart"
import { LineChart } from "@/components/arc/line-chart/line-chart"
import type { UiChartBlock } from "@/lib/ui-blocks"
import { BlockSurface } from "./block-frame"

function useFormatter() {
  const { i18n } = useTranslation()
  return useMemo(() => {
    const format = new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 2 })
    return (value: number) => format.format(value)
  }, [i18n.language])
}

export function UiChart({ block }: { block: UiChartBlock }) {
  const { t } = useTranslation()
  const format = useFormatter()
  const label = block.title ?? t("uiBlock.chart")
  const unit = block.unit ?? ""

  if (block.chart === "pie") {
    const series = block.series[0]
    return (
      <BlockSurface type="chart" title={block.title} label={label}>
        <DonutChart
          data={block.labels.map((name, i) => ({ key: String(i), label: name, value: series.values[i] }))}
          label={label}
          unit={unit}
          formatValue={format}
          totalLabel={t("uiBlock.total")}
          otherLabel={t("uiBlock.other")}
          emptyLabel={t("uiBlock.noData")}
          maxSegments={8}
          size={184}
        />
      </BlockSurface>
    )
  }

  if (block.chart === "bar") {
    const series = block.series[0]
    const first = block.labels[0]
    const last = block.labels[block.labels.length - 1]
    return (
      <BlockSurface type="chart" title={block.title} label={label}>
        <BarChart
          data={block.labels.map((name, i) => ({ key: String(i), label: name, axisLabel: name, value: series.values[i] }))}
          label={label}
          period={series.name ?? (first === last ? first : `${first} – ${last}`)}
          unit={unit}
          averageLabel={t("uiBlock.average")}
          valueLabel={series.name ?? t("uiBlock.value")}
          categoryLabel={t("uiBlock.category")}
          formatValue={format}
        />
      </BlockSurface>
    )
  }

  return (
    <BlockSurface
      type="chart"
      title={block.title}
      label={label}
      aside={unit ? <span className="shrink-0 text-xs text-muted">{t("uiBlock.unit", { unit })}</span> : undefined}
    >
      <LineChart
        data={block.labels.map((name, i) => ({
          key: String(i),
          label: name,
          axisLabel: name,
          values: Object.fromEntries(block.series.map((series, j) => [`s${j}`, series.values[i]])),
        }))}
        series={block.series.map((series, j) => ({ key: `s${j}`, label: series.name ?? t("uiBlock.value") }))}
        label={label}
        unit={unit}
        categoryLabel={t("uiBlock.category")}
        formatValue={(value) => format(value)}
      />
    </BlockSurface>
  )
}
