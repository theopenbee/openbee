import { useEffect, useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { Check } from "lucide-react"
import { Alert } from "@/components/arc/alert/alert"
import { Button } from "@/components/arc/button/button"
import { FadeIn } from "@/components/fade-in"
import { EngineSelect } from "@/components/engine-select-items"
import { SettingsGroup, SettingsRow, SettingsSkeleton } from "@/components/settings/settings-layout"
import { useEnabledEngines, useSetSystemConfigs, useSystemConfigs } from "@/hooks/use-config"
import { getErrorMessage } from "@/lib/utils"
import { SYSTEM_CONFIG_KEY_DEFAULT_ENGINE } from "@/lib/types"

const SAVED_RESET_MS = 2400

type SaveStatus = "idle" | "saving" | "saved" | "error"

export function SystemSettings() {
  const { t } = useTranslation()
  const saveConfigs = useSetSystemConfigs()
  const enabledEngines = useEnabledEngines()

  const { data: sysConfigs, error: loadError, isLoading, refetch } = useSystemConfigs()

  const savedEngine = sysConfigs?.[SYSTEM_CONFIG_KEY_DEFAULT_ENGINE] ?? ""

  const [pendingEngine, setPendingEngine] = useState<string | null>(null)
  const [status, setStatus] = useState<SaveStatus>("idle")
  const [saveError, setSaveError] = useState("")

  const engine = pendingEngine ?? savedEngine
  const dirty = pendingEngine !== null && pendingEngine !== savedEngine
  const saving = status === "saving"

  useEffect(() => {
    if (status !== "saved") return
    const timer = window.setTimeout(() => setStatus("idle"), SAVED_RESET_MS)
    return () => window.clearTimeout(timer)
  }, [status])

  const editEngine = (value: string) => {
    setPendingEngine(value)
    if (status === "saved" || status === "error") setStatus("idle")
  }

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!dirty || saving) return
    setStatus("saving")
    setSaveError("")
    try {
      await saveConfigs.mutateAsync({ [SYSTEM_CONFIG_KEY_DEFAULT_ENGINE]: engine })
    } catch (error) {
      setSaveError(getErrorMessage(error))
      setStatus("error")
      return
    }
    setPendingEngine(null)
    setStatus("saved")
  }

  return (
    <FadeIn>
      {loadError ? (
        <Alert tone="danger" title={t("systemSettings.loadError")}>
          <span className="grid justify-items-start gap-3">
            <span>{loadError.message}</span>
            <Button variant="secondary" size="sm" onClick={() => refetch()}>
              {t("common.retry")}
            </Button>
          </span>
        </Alert>
      ) : isLoading ? (
        <SettingsSkeleton />
      ) : (
        <form onSubmit={handleSubmit} className="grid gap-10">
          <section className="grid gap-4" aria-labelledby="settings-engine">
            <h2 id="settings-engine" className="text-base font-medium text-foreground">
              {t("systemSettings.engineSection.title")}
            </h2>
            <SettingsGroup>
              <SettingsRow
                title={t("systemSettings.engineSection.rowTitle")}
                description={t("systemSettings.engineSection.description")}
              >
                <EngineSelect
                  label={t("systemSettings.engineSection.label")}
                  engines={enabledEngines}
                  value={engine}
                  onValueChange={editEngine}
                  disabled={saving}
                />
              </SettingsRow>
            </SettingsGroup>
          </section>

          {status === "error" && (
            <Alert tone="danger" title={t("systemSettings.saveError")}>
              {saveError}
            </Alert>
          )}

          <div className="flex justify-end">
            <Button type="submit" loading={saving} disabled={!dirty && status !== "error"}>
              {status === "saved" ? (
                <>
                  <Check size={16} strokeWidth={1.75} aria-hidden="true" />
                  {t("systemSettings.saved")}
                </>
              ) : (
                t("systemSettings.save")
              )}
            </Button>
          </div>
        </form>
      )}
    </FadeIn>
  )
}
