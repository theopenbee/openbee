import { CheckIcon, CircleAlertIcon, LoaderCircleIcon } from "lucide-react"
import type { ExecutionSummary } from "@/lib/types"

export function RunStatusIcon({ status, size = 14 }: { status: ExecutionSummary["status"]; size?: number }) {
  if (status === "running") {
    return <LoaderCircleIcon size={size} strokeWidth={1.75} className="shrink-0 animate-spin" aria-hidden="true" />
  }
  if (status === "completed") {
    return <CheckIcon size={size} strokeWidth={2} className="shrink-0 text-success" aria-hidden="true" />
  }
  return <CircleAlertIcon size={size} strokeWidth={1.75} className="shrink-0 text-danger" aria-hidden="true" />
}
