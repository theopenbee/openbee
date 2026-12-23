import { createContext, useContext } from "react"
import type { ChatMessage } from "@/lib/types"

export interface UiBlockHost {
  message: ChatMessage
  onCheck?: (blockId: string, item: number, checked: boolean) => Promise<void>
  onSubmit?: (blockId: string, values: Record<string, string>) => Promise<void>
}

export const UiBlockContext = createContext<UiBlockHost | null>(null)

export function useUiBlockHost(): UiBlockHost | null {
  return useContext(UiBlockContext)
}
