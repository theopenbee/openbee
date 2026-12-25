import { useMemo } from "react"
import { useTranslation } from "react-i18next"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { api } from "@/lib/api"
import { listEnabledEngines } from "@/lib/engines"
import type { EngineChoice } from "@/lib/types"

const CONFIG_STALE_MS = 30_000
const SYSTEM_CONFIGS_KEY = ["system-configs"]

export function useSystemConfigs() {
  return useQuery({
    queryKey: SYSTEM_CONFIGS_KEY,
    queryFn: () => api.systemConfigs.get(),
  })
}

export function useSetSystemConfigs() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (writes: Record<string, string>) => {
      const results = await Promise.allSettled(
        Object.entries(writes).map(([key, value]) => api.systemConfigs.set(key, value)),
      )
      const failed = results.find((result): result is PromiseRejectedResult => result.status === "rejected")
      if (failed) throw failed.reason
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: SYSTEM_CONFIGS_KEY }),
  })
}

export function useAppConfig() {
  return useQuery({
    queryKey: ["config"],
    queryFn: () => api.config.get(),
    staleTime: CONFIG_STALE_MS,
  })
}

export function useServerVersion() {
  return useQuery({
    queryKey: ["version"],
    queryFn: () => api.version.get(),
  })
}

export function useEnabledEngines(): EngineChoice[] {
  const { data } = useAppConfig()
  const { i18n } = useTranslation()
  const lang = i18n.language

  return useMemo(() => listEnabledEngines(data, lang), [data, lang])
}
