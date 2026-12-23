import { AvatarFace, dimensions, type AvatarSize } from "@/components/avatar-face"
import { cn } from "@/lib/utils"

interface BeeAvatarProps {
  size?: AvatarSize
  className?: string
  busy?: boolean
}

export function BeeAvatar({ size = "default", className, busy }: BeeAvatarProps) {
  const status = busy === undefined ? undefined : busy ? "working" : "idle"
  return <AvatarFace status={status} className={cn(dimensions[size], className)} />
}
