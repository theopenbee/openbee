import { useTranslation } from "react-i18next"
import { DetailSection } from "@/components/detail-primitives"
import { EnvConfigPanel } from "@/components/env-config-panel"
import type { Worker } from "@/lib/types"

export function WorkerEnvSection({ worker }: { worker: Worker }) {
  const { t } = useTranslation()

  return (
    <DetailSection className="p-6">
      <EnvConfigPanel scope="worker" scopeId={worker.id} title={t("envConfig.workerTitle")} inset />
    </DetailSection>
  )
}
