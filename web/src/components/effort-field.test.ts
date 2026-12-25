import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { I18nextProvider } from "react-i18next"
import { describe, expect, it } from "vitest"
import type { ModelListStatus } from "@/lib/engine-models"
import type { EngineModelCatalog } from "@/lib/types"
import { testI18n } from "@/test/i18n"
import { EffortField } from "./effort-field"

const CATALOG: EngineModelCatalog = {
  models: [{ id: "gpt-x", efforts: ["low", "medium", "high"], default_effort: "high" }],
  efforts: ["low", "medium", "high", "xhigh"],
}

interface Over {
  catalog?: EngineModelCatalog
  status?: ModelListStatus
  model?: string
  value?: string
  description?: string
  lng?: "en" | "zh"
}

const render = ({ lng = "zh", ...over }: Over = {}) =>
  renderToStaticMarkup(
    createElement(
      I18nextProvider,
      { i18n: testI18n(lng) },
      createElement(EffortField, {
        id: "e",
        engine: { id: "codex", name: "Codex" },
        catalog: over.catalog ?? CATALOG,
        status: over.status ?? "ready",
        model: over.model ?? "gpt-x",
        value: over.value ?? "",
        description: over.description,
        onChange: () => {},
      }),
    ),
  )

describe("EffortField", () => {
  it("shows a select with the model default", () => {
    const html = render()
    expect(html).toContain("思考深度")
    expect(html).toContain('role="combobox"')
    expect(html).toContain("默认（高）")
    expect(html).toContain("思考越深，回答越慢、用量越多。")
  })

  it("names no level when the model has no default", () => {
    expect(render({ model: "custom", lng: "en" })).toContain("Default")
    expect(render({ model: "custom", lng: "en" })).not.toContain("Default (")
  })

  it("shows the saved level and warns when the model does not list it", () => {
    expect(render({ value: "medium" })).toContain(">中<")
    const html = render({ value: "xhigh" })
    expect(html).toContain(">很高<")
    expect(html).toContain("当前模型不支持「很高」。")
    expect(html).not.toContain("思考越深")
  })

  it("uses a text input when the levels cannot be listed", () => {
    const html = render({ catalog: { models: [], efforts: [] }, lng: "en" })
    expect(html).toContain("<input")
    expect(html).toContain('placeholder="Engine default"')
    expect(html).toContain("Type a level Codex supports.")
    expect(render({ catalog: { models: [{ id: "gpt-x", efforts: [], default_effort: "high" }] } })).toContain(
      'placeholder="默认（高）"',
    )
  })

  it("is hidden for engines without efforts and while loading", () => {
    expect(render({ catalog: { models: [{ id: "gpt-x" }] } })).toBe("")
    expect(render({ status: "loading" })).toBe("")
    expect(render({ status: "error" })).toBe("")
  })

  it("keeps a saved value editable when the list is missing", () => {
    const html = render({ status: "error", value: "turbo" })
    expect(html).toContain("<input")
    expect(html).toContain('value="turbo"')
  })

  it("drops the helper when asked but keeps the warning", () => {
    expect(render({ description: "" })).not.toContain("思考越深")
    expect(render({ description: "", value: "xhigh" })).toContain("当前模型不支持「很高」。")
  })
})
