import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { I18nextProvider } from "react-i18next"
import { describe, expect, it } from "vitest"
import type { AppConfig, EnvConfig } from "@/lib/types"
import { testI18n } from "@/test/i18n"
import { BeePanel } from "./bee-panel"

const APP_CONFIG: AppConfig = {
  language: "en",
  enabled_engines: ["pi", "codex"],
  engines: [
    { id: "pi", name: { en: "Pi" } },
    { id: "codex", name: { en: "Codex" } },
  ],
}

const BEE_ENV: EnvConfig = {
  id: "b1",
  scope: "bee",
  scope_id: "default",
  key: "BEE_WEBHOOK_URL",
  masked: "http****c3d4",
  created_at: 0,
  updated_at: 0,
}

const render = (configs: Record<string, string>, lng: "en" | "zh" = "en", envs?: EnvConfig[]) => {
  const client = new QueryClient()
  client.setQueryData(["config"], APP_CONFIG)
  client.setQueryData(["system-configs"], configs)
  if (envs) client.setQueryData(["envs", "bee", "default"], envs)
  return renderToStaticMarkup(
    createElement(
      QueryClientProvider,
      { client },
      createElement(I18nextProvider, { i18n: testI18n(lng) }, createElement(BeePanel)),
    ),
  )
}

describe("BeePanel", () => {
  it("shows the Bee engine, model and settings of that engine", () => {
    const html = render({
      default_engine: "codex",
      engine_models_bee: '{"codex":"gpt-x","pi":"a/b"}',
      engine_efforts_bee: '{"codex":"xhigh"}',
      engine_args_bee: '{"codex":"--search","pi":"--verbose"}',
    })
    expect(html).toContain(">Bee<")
    expect(html).toContain("Codex · gpt-x")
    expect(html).toContain("Routes incoming messages to the right worker.")
    expect(html).toContain(">Edit<")
    expect(html).toContain("Extra high")
    expect(html).toContain("--search")
    expect(html).not.toContain("a/b")
    expect(html).not.toContain("--verbose")
    expect(html).not.toContain("Not set")
  })

  it("shows unset values and falls back to an installed engine", () => {
    const html = render({ default_engine: "claude" }, "zh")
    expect(html).toContain(">Pi<")
    expect(html.match(/未设置/g)).toHaveLength(3)
  })

  it("lists the Bee variables under the summary", () => {
    const html = render({ default_engine: "codex" }, "en", [BEE_ENV])
    expect(html).toContain("Bee variables")
    expect(html).toContain("A key set here overrides the global value.")
    expect(html).toContain("BEE_WEBHOOK_URL")
    expect(html).toContain("http****c3d4")
    expect(html.indexOf("Engine args")).toBeLessThan(html.indexOf("Bee variables"))
  })

  it("offers to add the first Bee variable", () => {
    const html = render({ default_engine: "codex" }, "zh", [])
    expect(html).toContain("Bee 变量")
    expect(html).toContain("暂无变量")
    expect(html).toContain("添加变量")
  })
})
