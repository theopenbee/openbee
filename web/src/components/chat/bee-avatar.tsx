import { AvatarFace, dimensions, type AvatarSize } from "@/components/avatar-face"
import type { AvatarStatus } from "@/lib/types"
import { cn } from "@/lib/utils"

interface BeeAvatarProps {
  size?: AvatarSize
  className?: string
  status?: AvatarStatus
}

export function BeeAvatar({ size = "default", className, status }: BeeAvatarProps) {
  return <AvatarFace status={status} className={cn(dimensions[size], className)} />
}
