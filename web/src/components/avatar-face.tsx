import { useEffect, useRef, useState, type CSSProperties } from "react"
import parts from "../../../desktop/internal/kit/avatars.json"
import { avatarColorIndex, avatarHash } from "@/lib/avatar-color"
import type { AvatarStatus } from "@/lib/types"
import { cn } from "@/lib/utils"
import styles from "./avatar-face.module.css"

export type AvatarSize = "xs" | "sm" | "default" | "lg" | "xl"

export const dimensions = { xs: "size-5", sm: "size-7", default: "size-9", lg: "size-12", xl: "size-22" } as const

const BUSY: readonly (AvatarStatus | undefined)[] = ["working", "thinking"]

interface AvatarFaceProps {
  workerId?: string
  status?: AvatarStatus
  className?: string
}

function useExpression(status?: AvatarStatus) {
  const previous = useRef(status)
  const [smiling, setSmiling] = useState(false)

  useEffect(() => {
    const returning = BUSY.includes(previous.current) && status === "idle"
    previous.current = status
    setSmiling(returning)
    if (!returning) return
    const timer = setTimeout(() => setSmiling(false), 900)
    return () => clearTimeout(timer)
  }, [status])

  return smiling && status === "idle" ? "smile" : status ?? "idle"
}

export function AvatarFace({ workerId, status, className }: AvatarFaceProps) {
  const bee = workerId === undefined
  const hash = avatarHash(workerId ?? "bee")
  const expression = useExpression(status)
  const fill = bee ? "var(--brand)" : `var(--avatar-${avatarColorIndex(workerId)})`
  const antennae = parts.antennae[bee ? 0 : 1 + ((hash >>> 8) % (parts.antennae.length - 1))]

  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 100 100"
      className={cn(styles.face, className)}
      data-expression={status && expression}
      style={{ "--phase": `-${(hash >>> 16) % 5400}ms` } as CSSProperties}
      fill="none"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={parts.head} fill={fill} />
      <path className={styles.antennae} d={antennae} stroke={fill} strokeWidth={9} />
      <g transform="translate(0 7)">
        <path
          className={styles.eyes}
          d={parts.eyes[expression]}
          stroke={bee ? "var(--bee-foreground)" : "var(--avatar-foreground)"}
          strokeWidth={expression === "idle" ? 10 : 8}
        />
      </g>
    </svg>
  )
}
