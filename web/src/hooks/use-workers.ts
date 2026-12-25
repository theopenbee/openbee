import { useQuery, useMutation, useQueryClient, type QueryClient } from "@tanstack/react-query"
import { api, ApiError } from "@/lib/api"
import { CONVERSATIONS_KEY, workerTasksKey } from "@/lib/chat-events"
import type { Worker, Engine } from "@/lib/types"

function workersQuery() {
  return {
    queryKey: ["workers", "list"],
    queryFn: () => api.workers.list(),
  }
}

export function useWorkers() {
  return useQuery(workersQuery())
}

export function fetchWorkers(queryClient: QueryClient) {
  return queryClient.fetchQuery(workersQuery())
}

export function useWorker(id: string) {
  return useQuery({
    queryKey: ["workers", id],
    queryFn: () => api.workers.get(id),
  })
}

export function workerTasksMissing(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404
}

export function useWorkerTasks(id: string) {
  return useQuery({
    queryKey: workerTasksKey(id),
    queryFn: () => api.workers.tasks(id),
    retry: (failures, error) => !workerTasksMissing(error) && failures < 1,
  })
}

export function useCreateWorker() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: {
      name: string
      engine: Engine
      description: string
      constraints?: string
      work_dir?: string
      permission_scopes?: string
      engine_args?: Record<string, string>
      engine_models?: Record<string, string>
      engine_efforts?: Record<string, string>
    }) => api.workers.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["workers"] })
      queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY })
    },
  })
}

export function useDeleteWorker() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, deleteWorkDir }: { id: string; deleteWorkDir: boolean }) =>
      api.workers.delete(id, deleteWorkDir),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ["workers"], predicate: (query) => query.queryKey[1] !== id })
      queryClient.invalidateQueries({ queryKey: CONVERSATIONS_KEY })
    },
  })
}

export function useUpdateWorker() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Worker> }) =>
      api.workers.update(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ["workers"] })
      queryClient.invalidateQueries({ queryKey: ["workers", id] })
    },
  })
}

export function useRandomWorkerName() {
  return useMutation({
    mutationFn: () => api.workers.randomName(),
  })
}
