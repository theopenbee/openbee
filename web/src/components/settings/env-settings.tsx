import { useTranslation } from "react-i18next"
import { FadeIn } from "@/components/fade-in"
import { EnvConfigPanel } from "@/components/env-config-panel"

export function EnvSettings() {
  const { t } = useTranslation()

  return (
    <FadeIn className="grid gap-10">
      <EnvConfigPanel
        scope="global"
        title={t("envConfig.globalTitle", "Global variables")}
        description={t("envConfig.globalDescription", "Available to the Bee and every worker.")}
        inset
      />
    </FadeIn>
  )
}
