import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, it } from "vitest"
import { BeeAvatar } from "./bee-avatar"

const markup = (busy?: boolean) => renderToStaticMarkup(createElement(BeeAvatar, { busy }))

describe("BeeAvatar", () => {
  it("keeps the head and antennae in one brand color in history", () => {
    const html = markup()
    expect(html).toContain('fill="var(--brand)"')
    expect(html).toContain('stroke="var(--brand)"')
    expect(html).toContain('stroke="var(--bee-foreground)"')
    expect(html.match(/<path /g)).toHaveLength(3)
    expect(html).not.toContain("data-expression")
  })

  it("uses live expressions only where activity is known", () => {
    expect(markup(false)).toContain('data-expression="idle"')
    expect(markup(true)).toContain('data-expression="working"')
  })
})
