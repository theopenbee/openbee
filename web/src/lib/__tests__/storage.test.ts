import { describe, expect, it } from "vitest"
import { RETENTION_CHOICES, retentionChoices, storageColor } from "../storage"

describe("retentionChoices", () => {
  it("keeps the preset list when the saved value is one of them", () => {
    expect(retentionChoices(90)).toEqual(RETENTION_CHOICES)
  })

  it("adds a custom saved value in order", () => {
    expect(retentionChoices(45)).toEqual([7, 30, 45, 90, 180, 365])
  })
})

describe("storageColor", () => {
  it("uses the series palette first, then neutral tints", () => {
    expect(storageColor(0)).toBe("var(--series-1)")
    expect(storageColor(3)).toBe("var(--series-4)")
    expect(storageColor(4)).toContain("56%")
    expect(storageColor(7)).toContain("56%")
  })
})
