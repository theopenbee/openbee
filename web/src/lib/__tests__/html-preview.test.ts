import { describe, expect, it } from "vitest"
import { HTML_LINK_SCRIPT, HTML_PREVIEW_SANDBOX, htmlPreviewDocument } from "../html-preview"

describe("HTML_PREVIEW_SANDBOX", () => {
  it("keeps the page off the app's origin", () => {
    const flags = HTML_PREVIEW_SANDBOX.split(" ")
    expect(flags).toContain("allow-scripts")
    expect(flags).not.toContain("allow-same-origin")
    expect(flags).not.toContain("allow-top-navigation")
    expect(flags).not.toContain("allow-downloads")
  })
})

describe("htmlPreviewDocument", () => {
  it("appends the link handler after the page", () => {
    const page = "<!doctype html><html><body><p>Hi</p></body></html>"
    const doc = htmlPreviewDocument(page)
    expect(doc.startsWith(page)).toBe(true)
    expect(doc.endsWith(HTML_LINK_SCRIPT)).toBe(true)
  })
})
