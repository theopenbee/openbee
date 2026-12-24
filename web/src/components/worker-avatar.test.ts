import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, it, vi } from "vitest"
import { avatarColorIndex } from "@/lib/avatar-color"
import type { WorkerStatus } from "@/lib/types"
import { BeeAvatar } from "./chat/bee-avatar"
import { WorkerAvatar } from "./worker-avatar"

vi.mock("@/lib/avatars", () => ({ avatarUrl: (ref: string) => "/api/avatars/" + ref }))

const markup = (status?: WorkerStatus, avatar?: string, name = "Lin", workerId = "w1") =>
  renderToStaticMarkup(createElement(WorkerAvatar, { workerId, name, status, avatar }))

const paths = (html: string) => [...html.matchAll(/ d="([^"]+)"/g)].map((match) => match[1])

describe("WorkerAvatar", () => {
  it("uses Bee's head and eyes with individual antennae", () => {
    const [head, , eyes] = paths(renderToStaticMarkup(createElement(BeeAvatar)))
    const variants = new Set<string>()
    for (const id of ["w1", "w2", "w3", "w4", "w5", "w6"]) {
      const portrait = paths(markup("idle", "", "Lin", id))
      expect(portrait).toEqual([head, expect.any(String), eyes])
      variants.add(portrait[1])
    }
    expect(variants.size).toBeGreaterThan(1)
  })

  it("leaves Bee's antennae and eye color to Bee", () => {
    const [, beeAntennae] = paths(renderToStaticMarkup(createElement(BeeAvatar)))
    for (let i = 0; i < 60; i++) {
      const html = markup("idle", "", "Lin", `worker-${i}`)
      expect(paths(html)[1]).not.toBe(beeAntennae)
      expect(html).toContain('stroke="var(--avatar-foreground)"')
    }
  })

  it("keeps a worker's shape and color while changing their expression", () => {
    const states = ["idle", "working", "error"] as const
    const faces = states.map((status) => markup(status))
    expect(new Set(faces.map((html) => paths(html)[0])).size).toBe(1)
    expect(new Set(faces.map((html) => paths(html)[1])).size).toBe(1)
    expect(new Set(faces.map((html) => paths(html)[2])).size).toBe(3)
    for (const html of faces) expect(html).toContain(`var(--avatar-${avatarColorIndex("w1")})`)
    expect(paths(markup("idle", "", "New name"))).toEqual(paths(faces[0]))
  })

  it("announces status on the whole avatar without a corner badge", () => {
    const html = markup("working")
    expect(html).toContain('data-status="working"')
    expect(html).toContain('aria-label="Lin · working"')
    expect(html).toContain('title="working"')
    expect(html).not.toMatch(/animate-ping|ring-surface|bottom-/)
  })

  it("keeps history portraits static and decorative", () => {
    const html = markup()
    expect(paths(html)).toEqual(paths(markup("idle")))
    expect(html).not.toMatch(/title=|data-status=|data-expression=/)
  })

  it("keeps the selected plugin picture and exposes status", () => {
    const html = markup("error", "team/ada")
    expect(html).toContain('src="/api/avatars/team/ada"')
    expect(html).toContain('data-status="error"')
    expect(html).not.toContain("<svg")
  })
})
