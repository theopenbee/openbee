import { useCallback, useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"
import { Alert } from "@/components/arc/alert/alert"
import { Badge } from "@/components/arc/badge/badge"
import { Button } from "@/components/arc/button/button"
import { Dialog, DialogContent } from "@/components/arc/dialog/dialog"
import { DonutChart } from "@/components/arc/donut-chart/donut-chart"
import { Select } from "@/components/arc/select/select"
import { Switch } from "@/components/arc/switch/switch"
import { FadeIn } from "@/components/fade-in"
import { SettingsGroup, SettingsRow, SettingsSkeleton } from "@/components/settings/settings-layout"
import { useRunStorageCleanup, useSaveStorageCleanup, useStorageCleanup, useStorageUsage } from "@/hooks/use-storage"
import { formatBytes } from "@/lib/format"
import { retentionChoices, storageColor } from "@/lib/storage"
import type { StorageCleanup, StorageUsage } from "@/lib/types"
import { getErrorMessage } from "@/lib/utils"

function useBytes() {
  const { i18n } = useTranslation()
  return useCallback((bytes: number) => formatBytes(bytes, i18n.language), [i18n.language])
}

export function StorageSettings() {
  return (
    <FadeIn>
      <div className="grid gap-10">
        <UsageSection />
        <CleanupSection />
      </div>
    </FadeIn>
  )
}

function UsageSection() {
  const { t } = useTranslation()
  const { data, error, isLoading, isFetching, refetch } = useStorageUsage()

  return (
    <section className="grid gap-4" aria-labelledby="storage-usage">
      <div className="flex items-start justify-between gap-4">
        <div className="grid min-w-0 gap-1">
          <h2 id="storage-usage" className="text-base font-medium text-foreground">
            {t("storageSettings.usage.title")}
          </h2>
          <p className="text-sm text-secondary wrap-anywhere">
            {data ? t("storageSettings.usage.description", { home: data.home }) : t("storageSettings.usage.loading")}
          </p>
        </div>
        <Button
          variant="secondary"
          size="sm"
          loading={isFetching && !isLoading}
          disabled={isLoading}
          onClick={() => refetch()}
        >
          {t("storageSettings.usage.refresh")}
        </Button>
      </div>
      {error ? (
        <Alert tone="danger" title={t("storageSettings.usage.loadError")}>
          {error.message}
        </Alert>
      ) : isLoading || !data ? (
        <SettingsSkeleton />
      ) : (
        <UsageBreakdown usage={data} />
      )}
    </section>
  )
}

function UsageBreakdown({ usage }: { usage: StorageUsage }) {
  const { t } = useTranslation()
  const bytes = useBytes()
  const percent = useCallback(
    (value: number) => (usage.total_bytes ? `${Math.round((value / usage.total_bytes) * 100)}%` : "0%"),
    [usage.total_bytes],
  )

  return (
    <SettingsGroup>
      <div className="flex justify-center px-4 py-6 @lg:px-6">
        <DonutChart
          data={usage.items.map((item, i) => ({
            key: item.key,
            label: t(`storageSettings.items.${item.key}.title`),
            value: item.bytes,
            color: storageColor(i),
          }))}
          label={t("storageSettings.usage.chartLabel")}
          formatValue={bytes}
          totalLabel={t("storageSettings.usage.total")}
          otherLabel={t("storageSettings.items.other.title")}
          emptyLabel={t("storageSettings.usage.empty")}
          groupBelow={0}
          maxSegments={usage.items.length}
          legend={false}
          size={184}
        />
      </div>
      {usage.items.map((item, i) => (
        <div key={item.key} className="flex items-center gap-3 px-4 py-4 @lg:px-6">
          <span aria-hidden="true" className="size-2.5 shrink-0 rounded-full" style={{ background: storageColor(i) }} />
          <div className="grid min-w-0 flex-1 gap-0.5">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="text-sm font-medium text-foreground">{t(`storageSettings.items.${item.key}.title`)}</h3>
              {item.cleanable && (
                <Badge tone="info" size="sm">
                  {t("storageSettings.usage.cleanable")}
                </Badge>
              )}
            </div>
            <p className="text-sm text-secondary">{t(`storageSettings.items.${item.key}.description`)}</p>
          </div>
          <div className="grid shrink-0 justify-items-end gap-0.5 text-right">
            <span className="tabular text-sm font-medium text-foreground">{bytes(item.bytes)}</span>
            <span className="tabular text-xs text-muted">{percent(item.bytes)}</span>
          </div>
        </div>
      ))}
    </SettingsGroup>
  )
}

function CleanupSection() {
  const { t } = useTranslation()
  const { data, error, isLoading, refetch } = useStorageCleanup()

  return (
    <section className="grid gap-4" aria-labelledby="storage-cleanup">
      <div className="grid gap-1">
        <h2 id="storage-cleanup" className="text-base font-medium text-foreground">
          {t("storageSettings.cleanup.title")}
        </h2>
        <p className="text-sm text-secondary">{t("storageSettings.cleanup.description")}</p>
      </div>
      {error ? (
        <Alert tone="danger" title={t("storageSettings.cleanup.loadError")}>
          <span className="grid justify-items-start gap-3">
            <span>{error.message}</span>
            <Button variant="secondary" size="sm" onClick={() => refetch()}>
              {t("common.retry")}
            </Button>
          </span>
        </Alert>
      ) : isLoading || !data ? (
        <SettingsSkeleton />
      ) : (
        <CleanupForm saved={data} />
      )}
    </section>
  )
}

function CleanupForm({ saved }: { saved: StorageCleanup }) {
  const { t } = useTranslation()
  const save = useSaveStorageCleanup()
  const [pending, setPending] = useState<StorageCleanup | null>(null)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const current = pending ?? saved
  const dirty =
    pending !== null && (pending.enabled !== saved.enabled || pending.retention_days !== saved.retention_days)

  const edit = (patch: Partial<StorageCleanup>) => {
    save.reset()
    setPending({ ...current, ...patch })
  }

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (!dirty || save.isPending) return
    save.mutate(current, {
      onSuccess: () => {
        setPending(null)
        toast.success(t("storageSettings.cleanup.saved"))
      },
    })
  }

  const options = retentionChoices(current.retention_days).map((days) => ({
    value: String(days),
    label: t("storageSettings.cleanup.days", { count: days }),
  }))

  return (
    <>
      <form onSubmit={handleSubmit} className="grid gap-4">
        <SettingsGroup>
          <SettingsRow
            inline
            title={t("storageSettings.cleanup.enabled.title")}
            description={t("storageSettings.cleanup.enabled.description")}
          >
            <Switch
              aria-label={t("storageSettings.cleanup.enabled.title")}
              checked={current.enabled}
              disabled={save.isPending}
              onCheckedChange={(enabled) => edit({ enabled })}
            />
          </SettingsRow>
          <SettingsRow
            title={t("storageSettings.cleanup.retention.title")}
            description={t("storageSettings.cleanup.retention.description")}
          >
            <div className="[&_label]:sr-only">
              <Select
                label={t("storageSettings.cleanup.retention.label")}
                options={options}
                value={String(current.retention_days)}
                onValueChange={(value) => edit({ retention_days: Number(value) })}
                disabled={save.isPending}
              />
            </div>
          </SettingsRow>
          <SettingsRow
            inline
            title={t("storageSettings.run.title")}
            description={t("storageSettings.run.description", { count: current.retention_days })}
          >
            <Button type="button" variant="secondary" onClick={() => setConfirmOpen(true)}>
              {t("storageSettings.run.action")}
            </Button>
          </SettingsRow>
        </SettingsGroup>

        {save.isError && (
          <Alert tone="danger" title={t("storageSettings.cleanup.saveError")}>
            {getErrorMessage(save.error)}
          </Alert>
        )}

        <div className="flex justify-end">
          <Button type="submit" loading={save.isPending} disabled={!dirty}>
            {t("storageSettings.cleanup.save")}
          </Button>
        </div>
      </form>
      <RunCleanupDialog days={current.retention_days} open={confirmOpen} onOpenChange={setConfirmOpen} />
    </>
  )
}

function RunCleanupDialog({
  days,
  open,
  onOpenChange,
}: {
  days: number
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const { t } = useTranslation()
  const bytes = useBytes()
  const run = useRunStorageCleanup()

  const close = (next: boolean) => {
    if (run.isPending) return
    if (!next) run.reset()
    onOpenChange(next)
  }

  const confirm = () => {
    run.mutate(days, {
      onSuccess: (result) => {
        toast.success(
          result.files
            ? t("storageSettings.run.done", { count: result.files, size: bytes(result.bytes) })
            : t("storageSettings.run.nothing", { count: days }),
        )
        run.reset()
        onOpenChange(false)
      },
    })
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        title={t("storageSettings.run.confirmTitle", { count: days })}
        description={t("storageSettings.run.confirmDescription", { count: days })}
      >
        {run.isError && (
          <div className="mb-6">
            <Alert tone="danger" title={t("storageSettings.run.error")}>
              <span className="wrap-anywhere">{getErrorMessage(run.error)}</span>
            </Alert>
          </div>
        )}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" disabled={run.isPending} onClick={() => close(false)}>
            {t("common.cancel")}
          </Button>
          <Button variant="danger" loading={run.isPending} onClick={confirm}>
            {t("storageSettings.run.confirm")}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
