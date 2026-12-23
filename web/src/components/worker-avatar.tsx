import { useState } from "react"
import { useTranslation } from "react-i18next"
import { ArcImage } from "@/components/arc/lib/arc-provider"
import { AvatarFace, dimensions, type AvatarSize } from "@/components/avatar-face"
import { avatarUrl } from "@/lib/avatars"
import { statusLabel } from "@/lib/format"
import type { WorkerStatus } from "@/lib/types"
import { cn } from "@/lib/utils"
import styles from "./avatar-face.module.css"

interface WorkerAvatarProps {
  workerId: string
  name: string
  avatar?: string
  status?: WorkerStatus
  size?: AvatarSize
  className?: string
}

export function WorkerAvatar({ workerId, name, avatar, status, size = "default", className }: WorkerAvatarProps) {
  const { t } = useTranslation()
  const src = avatar ? avatarUrl(avatar) : undefined
  const [failed, setFailed] = useState<string>()
  const photo = src && src !== failed
  const label = status && statusLabel(status, t)

  return (
    <span
      className={cn("inline-flex shrink-0", dimensions[size], photo && styles.photo, className)}
      data-status={status}
      title={label}
      role={status && "img"}
      aria-label={label && `${name} · ${label}`}
      aria-hidden={!status}
    >
      {photo ? (
        <ArcImage src={src} alt="" fill className="rounded-full bg-surface-muted object-cover" onError={() => setFailed(src)} />
      ) : (
        <AvatarFace key={workerId} workerId={workerId} status={status} className="size-full" />
      )}
    </span>
  )
}
