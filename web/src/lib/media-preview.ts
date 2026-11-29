import { getFileCategory } from "@/lib/utils"

export type PlayableKind = "audio" | "video"

export type MediaFailure = "network" | "unsupported"

const MEDIA_ERR_ABORTED = 1
const MEDIA_ERR_NETWORK = 2

export function playableKind(path: string): PlayableKind | null {
  const category = getFileCategory(path)
  return category === "audio" || category === "video" ? category : null
}

export function mediaFailure(error: Pick<MediaError, "code"> | null): MediaFailure {
  const code = error?.code
  return code === MEDIA_ERR_NETWORK || code === MEDIA_ERR_ABORTED ? "network" : "unsupported"
}
