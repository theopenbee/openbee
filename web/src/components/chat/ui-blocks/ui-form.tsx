import { useState } from "react"
import { useTranslation } from "react-i18next"
import { CheckIcon } from "lucide-react"
import { Button } from "@/components/arc/button/button"
import { Input } from "@/components/arc/input/input"
import { NumberField } from "@/components/arc/number-field/number-field"
import { Select } from "@/components/arc/select/select"
import { Slider } from "@/components/arc/slider/slider"
import { Switch } from "@/components/arc/switch/switch"
import { formReady, formValues, formatNumber, isSubmitted, type UiField, type UiFormBlock } from "@/lib/ui-blocks"
import type { UiBlockState } from "@/lib/types"
import { BlockSurface } from "./block-frame"
import styles from "./ui-blocks.module.css"

function withUnit(value: string, unit?: string) {
  return unit ? `${value} ${unit}` : value
}

function FieldControl({
  field,
  value,
  disabled,
  hintRequired,
  onChange,
}: {
  field: UiField
  value: string
  disabled: boolean
  hintRequired: boolean
  onChange: (value: string) => void
}) {
  const { t, i18n } = useTranslation()
  const canBeEmpty = field.input === "text" || field.input === "select"
  const description = hintRequired && field.required && canBeEmpty && !value.trim() ? t("uiBlock.required") : undefined
  switch (field.input) {
    case "number":
      return (
        <NumberField
          label={field.label}
          value={Number(value) || 0}
          onValueChange={(next) => onChange(formatNumber(next))}
          min={field.min ?? Number.MIN_SAFE_INTEGER}
          max={field.max ?? Number.MAX_SAFE_INTEGER}
          step={field.step}
          suffix={field.unit ? ` ${field.unit}` : undefined}
          description={description}
          disabled={disabled}
          locale={i18n.language}
          formatOptions={{ maximumFractionDigits: 6 }}
          limitHint={false}
        />
      )
    case "slider":
      return (
        <Slider
          label={field.label}
          value={Number(value) || 0}
          onValueChange={(next) => onChange(formatNumber(next))}
          min={field.min}
          max={field.max}
          step={field.step}
          format={(next) => withUnit(formatNumber(next), field.unit)}
          disabled={disabled}
        />
      )
    case "select":
      return (
        <Select
          label={field.label}
          description={description}
          placeholder={field.placeholder}
          options={(field.options ?? []).map((option) => ({ value: option, label: option }))}
          value={value || undefined}
          onValueChange={onChange}
          disabled={disabled}
        />
      )
    case "toggle":
      return (
        <div className="flex min-h-9 items-center justify-between gap-3">
          <span className="text-sm text-foreground">{field.label}</span>
          <Switch
            aria-label={field.label}
            checked={value === "true"}
            onCheckedChange={(next) => onChange(next ? "true" : "false")}
            disabled={disabled}
          />
        </div>
      )
    default:
      return (
        <Input
          label={field.label}
          description={description}
          placeholder={field.placeholder}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          disabled={disabled}
          maxLength={1000}
        />
      )
  }
}

export function UiForm({
  block,
  state,
  onSubmit,
}: {
  block: UiFormBlock
  state?: UiBlockState
  onSubmit?: (values: Record<string, string>) => Promise<void>
}) {
  const { t } = useTranslation()
  const submitted = isSubmitted(state)
  const [draft, setDraft] = useState(() => formValues(block))
  const [pending, setPending] = useState(false)
  const values = submitted ? formValues(block, state) : draft
  const locked = submitted || pending || !onSubmit
  const ready = formReady(block, values)
  const label = block.submit ?? t("uiBlock.submit")

  const submit = async () => {
    if (locked || !ready || !onSubmit) return
    setPending(true)
    try {
      await onSubmit(values)
    } finally {
      setPending(false)
    }
  }

  return (
    <BlockSurface type="form" title={block.title} label={t("uiBlock.form")}>
      <form
        className="grid min-w-0 gap-4"
        onSubmit={(event) => {
          event.preventDefault()
          void submit()
        }}
      >
        {block.fields.map((field) => (
          <FieldControl
            key={field.name}
            field={field}
            value={values[field.name] ?? ""}
            disabled={locked}
            hintRequired={!submitted}
            onChange={(next) => setDraft((current) => ({ ...current, [field.name]: next }))}
          />
        ))}
        <div className="flex">
          {submitted ? (
            <Button type="button" variant="secondary" size="sm" disabled className={styles.sent} aria-label={`${label}, ${t("uiBlock.sent")}`}>
              <CheckIcon size={14} strokeWidth={2} aria-hidden="true" />
              {t("uiBlock.sent")}
            </Button>
          ) : (
            <Button type="submit" size="sm" loading={pending} disabled={!onSubmit || !ready}>
              {label}
            </Button>
          )}
        </div>
      </form>
    </BlockSurface>
  )
}
