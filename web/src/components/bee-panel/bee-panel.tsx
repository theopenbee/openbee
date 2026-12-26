import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"
import { PencilIcon } from "lucide-react"
import { Alert } from "@/components/arc/alert/alert"
import { Button } from "@/components/arc/button/button"
import { EngineIcon } from "@/components/agent-icons/engine-icon"
import { BeeAvatar } from "@/components/chat/bee-avatar"
import { DetailField, DetailSection } from "@/components/detail-primitives"
import { ModelEffortFields } from "@/components/effort-field"
import { EngineArgsSection } from "@/components/engine-args-section"
import { EngineSelect } from "@/components/engine-select-items"
import { EnvConfigPanel } from "@/components/env-config-panel"
import { WorkerPanelSkeleton } from "@/components/worker-panel/worker-panel"
import { useAppConfig, useEnabledEngines, useSetSystemConfigs, useSystemConfigs } from "@/hooks/use-config"
import { beeEngine, beeEngineValues, beeSettingsWrites, readBeeSettings, type BeeSettings } from "@/lib/bee-settings"
import { effortLabel } from "@/lib/engine-efforts"
import { findEngine } from "@/lib/engines"
import { formatEngineModelLabel } from "@/lib/format"
import { DEFAULT_BEE_ID, type Engine } from "@/lib/types"
import { cn, getErrorMessage } from "@/lib/utils"

const ICON = { size: 16, strokeWidth: 1.75, "aria-hidden": true } as const

export function BeePanel() {
  const { t } = useTranslation()
  const { data: sysConfigs, error, refetch } = useSystemConfigs()
  const { isPending: configPending } = useAppConfig()
  const enabledEngines = useEnabledEngines()
  const [editing, setEditing] = useState(false)

  if (error && !sysConfigs) {
    return (
      <Alert tone="danger" title={t("systemSettings.loadError")}>
        <span className="grid justify-items-start gap-3">
          <span>{getErrorMessage(error)}</span>
          <Button variant="secondary" size="sm" onClick={() => refetch()}>
            {t("common.retry")}
          </Button>
        </span>
      </Alert>
    )
  }

  if (!sysConfigs || configPending) return <WorkerPanelSkeleton />

  const settings = readBeeSettings(sysConfigs)
  const engine = beeEngine(settings, enabledEngines.map((item) => item.id))

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-5">
      <BeeHeader engine={engine} model={beeEngineValues(settings, engine).model} editing={editing} onEdit={() => setEditing(true)} />
      {editing ? (
        <BeeSettingsForm settings={settings} engine={engine} onDone={() => setEditing(false)} />
      ) : (
        <>
          <BeeSummary settings={settings} engine={engine} />
          <BeeEnvSection />
        </>
      )}
    </div>
  )
}

function BeeEnvSection() {
  const { t } = useTranslation()

  return (
    <DetailSection className="p-6">
      <EnvConfigPanel
        scope="bee"
        scopeId={DEFAULT_BEE_ID}
        title={t("envConfig.beeTitle")}
        description={t("envConfig.beeDescription")}
        inset
      />
    </DetailSection>
  )
}

interface BeeHeaderProps {
  engine: Engine
  model: string
  editing: boolean
  onEdit: () => void
}

function BeeHeader({ engine, model, editing, onEdit }: BeeHeaderProps) {
  const { t } = useTranslation()
  const enabledEngines = useEnabledEngines()
  const engineLabel = engine ? formatEngineModelLabel(engine, model, enabledEngines) : ""

  return (
    <div className="grid gap-4">
      <div className="flex min-w-0 items-center gap-4">
        <BeeAvatar size="lg" />
        <div className="grid min-w-0 flex-1 gap-1.5">
          <h3 className="truncate text-lg font-medium text-foreground">{t("chat.beeLabel")}</h3>
          {engine && (
            <span className="flex min-w-0 items-center gap-1.5 text-sm text-secondary">
              <EngineIcon icon={findEngine(enabledEngines, engine).icon} className="size-3.5 shrink-0" />
              <span className="truncate" title={model ? engineLabel : undefined}>
                {engineLabel}
              </span>
            </span>
          )}
        </div>
      </div>
      <p className="text-sm whitespace-pre-wrap text-secondary wrap-anywhere">{t("beePanel.description")}</p>
      <div className="flex flex-wrap items-center gap-2">
        <Button variant="secondary" size="sm" onClick={onEdit} disabled={editing}>
          <PencilIcon {...ICON} />
          {t("workerDetail.editInfo")}
        </Button>
      </div>
    </div>
  )
}

function BeeSummary({ settings, engine }: { settings: BeeSettings; engine: Engine }) {
  const { t } = useTranslation()
  const { model, effort, args } = beeEngineValues(settings, engine)
  const notSet = <span className="text-secondary">{t("beePanel.notSet")}</span>
  const rows = [
    { key: "model", label: t("workers.form.model"), value: model || notSet },
    { key: "effort", label: t("workers.form.effort"), value: effort ? effortLabel(effort, t) : notSet },
    { key: "args", label: t("workers.form.engineArgs"), value: args || notSet, mono: args !== "" },
  ]

  return (
    <div className="overflow-hidden rounded-tile border border-border bg-surface">
      {rows.map((row, index) => (
        <div key={row.key} className={cn("px-4 py-3", index > 0 && "border-t border-border")}>
          <DetailField label={row.label} value={row.value} mono={row.mono} />
        </div>
      ))}
    </div>
  )
}

interface BeeSettingsFormProps {
  settings: BeeSettings
  engine: Engine
  onDone: () => void
}

function BeeSettingsForm({ settings, engine: initialEngine, onDone }: BeeSettingsFormProps) {
  const { t } = useTranslation()
  const enabledEngines = useEnabledEngines()
  const { data: sysConfigs } = useSystemConfigs()
  const save = useSetSystemConfigs()
  const [opened] = useState(settings)
  const [engine, setEngine] = useState<Engine>(initialEngine)
  const [models, setModels] = useState<Record<string, string>>(opened.models)
  const [efforts, setEfforts] = useState<Record<string, string>>(opened.efforts)
  const [args, setArgs] = useState<Record<string, string>>(opened.args)
  const pending = save.isPending
  const choice = engine ? findEngine(enabledEngines, engine) : null

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const writes = beeSettingsWrites(
      opened,
      { engine, model: models[engine] ?? "", effort: efforts[engine] ?? "", args: args[engine] ?? "" },
      readBeeSettings(sysConfigs),
    )
    if (Object.keys(writes).length === 0) {
      onDone()
      return
    }
    save.mutate(writes, {
      onSuccess: onDone,
      onError: (error) => toast.error(t("beePanel.saveError"), { description: getErrorMessage(error) }),
    })
  }

  return (
    <form onSubmit={handleSubmit} className="grid grid-cols-[minmax(0,1fr)] gap-8">
      <div className="grid gap-5">
        <EngineSelect
          id="bee-engine"
          label={t("workers.form.engine")}
          description={t("beePanel.engineHelper")}
          engines={enabledEngines}
          value={engine}
          onValueChange={setEngine}
          disabled={pending}
        />

        {choice && (
          <ModelEffortFields
            key={choice.id}
            id="bee"
            engine={choice}
            owner={{ scope: "bee", id: DEFAULT_BEE_ID }}
            model={models[choice.id] ?? ""}
            onModelChange={(model) => setModels((prev) => ({ ...prev, [choice.id]: model }))}
            effort={efforts[choice.id] ?? ""}
            onEffortChange={(effort) => setEfforts((prev) => ({ ...prev, [choice.id]: effort }))}
            disabled={pending}
          />
        )}

        {choice && (
          <EngineArgsSection
            engines={[choice]}
            value={args}
            onChange={setArgs}
            idPrefix="bee-engine-args"
            disabled={pending}
          />
        )}
      </div>

      <div className="flex justify-end gap-2 border-t border-border-subtle pt-6">
        <Button type="button" variant="secondary" onClick={onDone} disabled={pending}>
          {t("common.cancel")}
        </Button>
        <Button type="submit" loading={pending} disabled={!engine}>
          {t("workerDetail.saveInfo")}
        </Button>
      </div>
    </form>
  )
}
