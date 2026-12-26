import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Input } from "@/components/arc/input/input"
import { Select } from "@/components/arc/select/select"
import { ModelField } from "@/components/model-field"
import { useEngineModels } from "@/hooks/use-engine-models"
import { DEFAULT_EFFORT_OPTION, effortFieldView, effortLabel } from "@/lib/engine-efforts"
import type { ModelListStatus } from "@/lib/engine-models"
import type { EngineChoice, EngineModelCatalog, ModelsOwner } from "@/lib/types"

interface EffortFieldProps {
  id: string
  engine: EngineChoice
  catalog: EngineModelCatalog
  status: ModelListStatus
  model: string
  value: string
  onChange: (value: string) => void
  description?: string
  disabled?: boolean
}

export function EffortField({
  id,
  engine,
  catalog,
  status,
  model,
  value,
  onChange,
  description,
  disabled,
}: EffortFieldProps) {
  const { t } = useTranslation()
  const [keepVisible, setKeepVisible] = useState(value.trim() !== "")
  if (!keepVisible && value.trim() !== "") setKeepVisible(true)
  const view = effortFieldView({ catalog, status, model, value, keepVisible })
  const label = t("workers.form.effort")
  const levelLabel = (level: string) => effortLabel(level, t)

  if (view.kind === "hidden") return null

  const namedDefault = view.defaultLevel
    ? t("workers.form.effortDefaultNamed", { level: levelLabel(view.defaultLevel) })
    : ""

  if (view.kind === "text") {
    return (
      <Input
        id={id}
        label={label}
        description={description ?? t("workers.form.effortTextHelper", { engine: engine.name })}
        placeholder={namedDefault || t("workers.form.effortPlaceholder")}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        autoComplete="off"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        disabled={disabled}
      />
    )
  }

  const levels = view.unsupported ? [...view.levels, view.unsupported] : view.levels
  const options = [
    { value: DEFAULT_EFFORT_OPTION, label: namedDefault || t("workers.form.effortDefault") },
    ...levels.map((level) => ({ value: level, label: levelLabel(level) })),
  ]

  return (
    <Select
      id={id}
      label={label}
      description={description ?? t("workers.form.effortHelper")}
      warning={view.unsupported ? t("workers.form.effortUnsupported", { level: levelLabel(view.unsupported) }) : undefined}
      options={options}
      value={view.selected || DEFAULT_EFFORT_OPTION}
      onValueChange={(next) => onChange(next === DEFAULT_EFFORT_OPTION ? "" : next)}
      disabled={disabled}
    />
  )
}

interface ModelEffortFieldsProps {
  id: string
  engine: EngineChoice
  owner?: ModelsOwner
  model: string
  onModelChange: (model: string) => void
  effort: string
  onEffortChange: (effort: string) => void
  label?: string
  description?: string
  disabled?: boolean
}

export function ModelEffortFields({
  id,
  engine,
  owner,
  model,
  onModelChange,
  effort,
  onEffortChange,
  label,
  description,
  disabled,
}: ModelEffortFieldsProps) {
  const { catalog, status } = useEngineModels(engine.id, owner)

  return (
    <>
      <ModelField
        id={`${id}-model`}
        engine={engine}
        models={catalog.models}
        status={status}
        value={model}
        onChange={onModelChange}
        label={label}
        description={description}
        disabled={disabled}
      />
      <EffortField
        id={`${id}-effort`}
        engine={engine}
        catalog={catalog}
        status={status}
        model={model}
        value={effort}
        onChange={onEffortChange}
        description={description}
        disabled={disabled}
      />
    </>
  )
}
