export const RETENTION_CHOICES = [7, 30, 90, 180, 365]
const NEUTRAL_MIX = [56, 42, 32]

export function storageColor(index: number): string {
  if (index < 4) return `var(--series-${index + 1})`
  return `color-mix(in oklab, var(--foreground) ${NEUTRAL_MIX[(index - 4) % NEUTRAL_MIX.length]}%, var(--surface))`
}

export function retentionChoices(current: number): number[] {
  return RETENTION_CHOICES.includes(current) ? RETENTION_CHOICES : [...RETENTION_CHOICES, current].sort((a, b) => a - b)
}
