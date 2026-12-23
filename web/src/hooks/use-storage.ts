import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { api } from "@/lib/api"
import type { StorageCleanup } from "@/lib/types"

const USAGE_KEY = ["storage", "usage"] as const
const CLEANUP_KEY = ["storage", "cleanup"] as const

export function useStorageUsage() {
  return useQuery({ queryKey: USAGE_KEY, queryFn: () => api.storage.usage() })
}

export function useStorageCleanup() {
  return useQuery({ queryKey: CLEANUP_KEY, queryFn: () => api.storage.cleanup() })
}

export function useSaveStorageCleanup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (settings: StorageCleanup) => api.storage.setCleanup(settings),
    onSuccess: (saved) => queryClient.setQueryData(CLEANUP_KEY, saved),
  })
}

export function useRunStorageCleanup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (retentionDays: number) => api.storage.runCleanup(retentionDays),
    onSettled: () => queryClient.invalidateQueries({ queryKey: USAGE_KEY }),
  })
}
