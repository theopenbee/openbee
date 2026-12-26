import { useId, useMemo, useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { Alert } from "@/components/arc/alert/alert"
import { Button } from "@/components/arc/button/button"
import { Input } from "@/components/arc/input/input"
import { Textarea } from "@/components/arc/textarea/textarea"
import { EngineArgsSection } from "@/components/engine-args-section"
import { EngineSelect } from "@/components/engine-select-items"
import { ModelEffortFields } from "@/components/effort-field"
import { WorkerAvatarField } from "@/components/worker-avatar-picker"
import { WorkerNameField } from "@/components/worker-name-field"
import { useEnabledEngines, useSystemConfigs } from "@/hooks/use-config"
import { useUpdateWorker } from "@/hooks/use-workers"
import { findEngine } from "@/lib/engines"
import { SYSTEM_CONFIG_KEY_DEFAULT_ENGINE, type Engine, type Worker } from "@/lib/types"
import { getErrorMessage } from "@/lib/utils"
import { buildWorkerUpdate, followedEngine } from "@/lib/worker-edit"

interface WorkerInfoFormProps {
  worker: Worker
  onDone: () => void
}

export function WorkerInfoForm({ worker, onDone }: WorkerInfoFormProps) {
  const { t } = useTranslation()
  const headingId = useId()
  const updateWorker = useUpdateWorker()
  const enabledEngines = useEnabledEngines()
  const engineIds = useMemo(() => enabledEngines.map((e) => e.id), [enabledEngines])
  const { data: sysConfigs } = useSystemConfigs()
  const systemDefault = sysConfigs?.[SYSTEM_CONFIG_KEY_DEFAULT_ENGINE]

  const [name, setName] = useState(worker.name ?? "")
  const [description, setDescription] = useState(worker.description ?? "")
  const [workDir, setWorkDir] = useState(worker.work_dir ?? "")
  const [engine, setEngine] = useState<Engine>(worker.engine ?? "")
  const [engineArgs, setEngineArgs] = useState<Record<string, string>>(worker.engine_args ?? {})
  const [initialEngineModels] = useState<Record<string, string>>(() => worker.engine_models ?? {})
  const [engineModels, setEngineModels] = useState<Record<string, string>>(initialEngineModels)
  const [initialEngineEfforts] = useState<Record<string, string>>(() => worker.engine_efforts ?? {})
  const [engineEfforts, setEngineEfforts] = useState<Record<string, string>>(initialEngineEfforts)
  const [avatar, setAvatar] = useState(worker.avatar ?? "")
  const [submitError, setSubmitError] = useState("")

  const trimmedWorkDir = workDir.trim()
  const argsEngine = followedEngine(engine, systemDefault, engineIds)
  const enginePlaceholder = argsEngine
    ? t("workers.form.engineSystemDefaultNamed", { engine: findEngine(enabledEngines, argsEngine).name })
    : t("workers.form.engineSystemDefault")

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setSubmitError("")
    try {
      const data = buildWorkerUpdate(
        worker,
        { name, description, workDir, engine, engineArgs, engineModels, engineEfforts, avatar },
        initialEngineModels,
        initialEngineEfforts,
      )
      if (data) await updateWorker.mutateAsync({ id: worker.id, data })
      onDone()
    } catch (err) {
      setSubmitError(getErrorMessage(err))
    }
  }

  const isPending = updateWorker.isPending

  return (
    <form onSubmit={handleSubmit} className="grid grid-cols-[minmax(0,1fr)] gap-8" aria-labelledby={headingId}>
      <div className="grid gap-5">
        <h4 id={headingId} className="text-base font-medium text-foreground">
          {t("workerDetail.editInfoTitle")}
        </h4>
        <WorkerAvatarField workerId={worker.id} name={name.trim() || worker.name} value={avatar} onChange={setAvatar} disabled={isPending} />
        <WorkerNameField
          id="ewis-name"
          open
          value={name}
          onChange={setName}
          onError={setSubmitError}
          autoFocus
          disabled={isPending}
        />

        <Textarea
          id="ewis-desc"
          label={t("workers.form.description")}
          description={t("workers.form.descriptionHelper")}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder={t("workers.form.descriptionPlaceholder")}
          rows={3}
          disabled={isPending}
        />

        <div className="grid min-w-0">
          <Input
            id="ewis-workdir"
            label={t("workers.form.workDir")}
            value={workDir}
            onChange={(e) => setWorkDir(e.target.value)}
            placeholder={t("workers.form.workDirPlaceholder")}
            autoComplete="off"
            spellCheck={false}
            required
            disabled={isPending}
            aria-describedby="ewis-workdir-hint"
          />
          <p id="ewis-workdir-hint" className="pt-2 text-xs text-muted">
            {t("workers.form.workDirEditHelper")}
          </p>
        </div>

        <EngineSelect
          id="ewis-engine"
          label={t("workers.form.engine")}
          description={t("workers.form.engineHelper")}
          placeholder={enginePlaceholder}
          engines={enabledEngines}
          value={engine}
          onValueChange={setEngine}
          disabled={isPending}
        />

        {argsEngine && (
          <ModelEffortFields
            key={argsEngine}
            id="ewis"
            engine={findEngine(enabledEngines, argsEngine)}
            owner={{ scope: "worker", id: worker.id }}
            model={engineModels[argsEngine] ?? ""}
            onModelChange={(model) => setEngineModels((prev) => ({ ...prev, [argsEngine]: model }))}
            effort={engineEfforts[argsEngine] ?? ""}
            onEffortChange={(effort) => setEngineEfforts((prev) => ({ ...prev, [argsEngine]: effort }))}
            disabled={isPending}
          />
        )}

        {argsEngine && (
          <EngineArgsSection
            engines={[findEngine(enabledEngines, argsEngine)]}
            value={engineArgs}
            onChange={setEngineArgs}
            idPrefix="ewis-engine-args"
            disabled={isPending}
          />
        )}
      </div>

      {submitError && (
        <Alert tone="danger" title={t("workers.form.saveError")}>
          {submitError}
        </Alert>
      )}

      <div className="flex justify-end gap-2 border-t border-border-subtle pt-6">
        <Button type="button" variant="secondary" onClick={onDone} disabled={isPending}>
          {t("common.cancel")}
        </Button>
        <Button type="submit" loading={isPending} disabled={!name.trim() || !trimmedWorkDir}>
          {t("workerDetail.saveInfo")}
        </Button>
      </div>
    </form>
  )
}
