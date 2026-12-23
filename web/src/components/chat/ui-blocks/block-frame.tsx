import type { ReactNode } from "react"
import type { UiBlockType } from "@/lib/ui-blocks"
import { cn } from "@/lib/utils"
import styles from "./ui-blocks.module.css"

export function BlockTitle({ children, aside }: { children?: string; aside?: ReactNode }) {
  if (!children && !aside) return null
  return (
    <div className="flex min-w-0 items-baseline justify-between gap-3">
      {children ? <h4 className="m-0 min-w-0 text-sm font-medium text-foreground">{children}</h4> : <span />}
      {aside}
    </div>
  )
}

export function BlockSurface({
  type,
  title,
  aside,
  label,
  children,
  className,
}: {
  type: UiBlockType
  title?: string
  aside?: ReactNode
  label?: string
  children: ReactNode
  className?: string
}) {
  return (
    <section
      aria-label={title ? undefined : label}
      className={cn(styles.surface, "grid min-w-0 gap-3 border border-border bg-surface p-4", className)}
      data-ui-block={type}
    >
      <BlockTitle aside={aside}>{title}</BlockTitle>
      {children}
    </section>
  )
}

export function BlockGroup({
  type,
  title,
  label,
  children,
}: {
  type: UiBlockType
  title?: string
  label?: string
  children: ReactNode
}) {
  return (
    <section aria-label={title ? undefined : label} className="grid min-w-0 gap-3" data-ui-block={type}>
      <BlockTitle>{title}</BlockTitle>
      {children}
    </section>
  )
}
