import { describe, expect, it } from "vitest"
import { testI18n } from "@/test/i18n"
import {
  buildCreateEngineEfforts,
  changedEngineEfforts,
  defaultEffort,
  effortFieldView,
  effortLabel,
  effortLevels,
  effortSupported,
  engineEffort,
  parseEngineEfforts,
  type EffortFieldInput,
} from "../engine-efforts"
import type { EngineModelCatalog } from "../types"

const en = testI18n("en").t
const zh = testI18n("zh").t

const CATALOG: EngineModelCatalog = {
  models: [
    { id: "gpt-x", efforts: ["low", "medium", "high"], default_effort: "medium" },
    { id: "gpt-mini", efforts: [] },
    { id: "gpt-old" },
  ],
  efforts: ["low", "medium", "high", "xhigh"],
}

const view = (over: Partial<EffortFieldInput> = {}) =>
  effortFieldView({ catalog: CATALOG, status: "ready", model: "", value: "", ...over })

describe("effortLabel", () => {
  it("names the known levels in both languages", () => {
    expect(["off", "none", "minimal", "low", "medium", "high", "xhigh", "max"].map((level) => effortLabel(level, en))).toEqual([
      "Off",
      "Off",
      "Minimal",
      "Low",
      "Medium",
      "High",
      "Extra high",
      "Max",
    ])
    expect(["off", "none", "minimal", "low", "medium", "high", "xhigh", "max"].map((level) => effortLabel(level, zh))).toEqual([
      "关闭",
      "关闭",
      "极低",
      "低",
      "中",
      "高",
      "很高",
      "最高",
    ])
  })

  it("shows any other level as is", () => {
    expect(effortLabel("ultra", zh)).toBe("ultra")
    expect(effortLabel("High", en)).toBe("High")
    expect(effortLabel("constructor", en)).toBe("constructor")
  })
})

describe("effortSupported", () => {
  it("is true when the engine or any model lists efforts, even an empty list", () => {
    expect(effortSupported(CATALOG)).toBe(true)
    expect(effortSupported({ models: [], efforts: [] })).toBe(true)
    expect(effortSupported({ models: [{ id: "a" }, { id: "b", efforts: [] }] })).toBe(true)
  })

  it("is false for engines that do not report efforts", () => {
    expect(effortSupported({ models: [] })).toBe(false)
    expect(effortSupported({ models: [{ id: "a", default_effort: "high" }] })).toBe(false)
  })
})

describe("effortLevels", () => {
  it("uses the levels of the effective model", () => {
    expect(effortLevels(CATALOG, "gpt-x")).toEqual(["low", "medium", "high"])
    expect(effortLevels(CATALOG, " gpt-x ")).toEqual(["low", "medium", "high"])
    expect(effortLevels(CATALOG, "gpt-mini")).toEqual([])
  })

  it("falls back to the engine levels", () => {
    expect(effortLevels(CATALOG, "gpt-old")).toEqual(["low", "medium", "high", "xhigh"])
    expect(effortLevels(CATALOG, "custom/model")).toEqual(["low", "medium", "high", "xhigh"])
    expect(effortLevels(CATALOG, "")).toEqual(["low", "medium", "high", "xhigh"])
  })

  it("is empty when nothing is listed", () => {
    expect(effortLevels({ models: [{ id: "a" }] }, "a")).toEqual([])
  })
})

describe("defaultEffort", () => {
  it("uses the model default", () => {
    expect(defaultEffort(CATALOG, "gpt-x")).toBe("medium")
    expect(defaultEffort(CATALOG, " gpt-x ")).toBe("medium")
  })

  it("is unknown without a model default", () => {
    expect(defaultEffort(CATALOG, "gpt-old")).toBe("")
    expect(defaultEffort(CATALOG, "")).toBe("")
  })
})

describe("effortFieldView", () => {
  it("lists the model levels with its default", () => {
    expect(view({ model: "gpt-x" })).toEqual({
      kind: "select",
      levels: ["low", "medium", "high"],
      defaultLevel: "medium",
      selected: "",
      unsupported: "",
    })
  })

  it("selects a saved level", () => {
    expect(view({ model: "gpt-x", value: " high " })).toMatchObject({ kind: "select", selected: "high", unsupported: "" })
  })

  it("keeps a saved level the model does not list and flags it", () => {
    expect(view({ model: "gpt-x", value: "xhigh" })).toMatchObject({
      kind: "select",
      levels: ["low", "medium", "high"],
      selected: "xhigh",
      unsupported: "xhigh",
    })
  })

  it("keeps the model default for free text", () => {
    const freeText: EngineModelCatalog = { models: [{ id: "gpt-y", efforts: [], default_effort: "high" }] }
    expect(effortFieldView({ catalog: freeText, status: "ready", model: "gpt-y", value: "" })).toEqual({
      kind: "text",
      defaultLevel: "high",
    })
  })

  it("uses free text when the levels cannot be listed", () => {
    expect(view({ model: "gpt-mini" })).toEqual({ kind: "text", defaultLevel: "" })
    expect(effortFieldView({ catalog: { models: [], efforts: [] }, status: "ready", model: "", value: "" })).toEqual({
      kind: "text",
      defaultLevel: "",
    })
  })

  it("is hidden for engines without efforts unless a value is saved", () => {
    const old: EngineModelCatalog = { models: [{ id: "a" }] }
    expect(effortFieldView({ catalog: old, status: "ready", model: "a", value: "" })).toEqual({ kind: "hidden" })
    const shown = { kind: "text", defaultLevel: "" }
    expect(effortFieldView({ catalog: old, status: "ready", model: "a", value: "high" })).toEqual(shown)
    expect(effortFieldView({ catalog: old, status: "ready", model: "a", value: "", keepVisible: true })).toEqual(shown)
  })

  it("waits for the catalog unless a value is saved", () => {
    expect(view({ status: "loading" })).toEqual({ kind: "hidden" })
    expect(view({ status: "loading", value: "high" })).toEqual({ kind: "text", defaultLevel: "" })
  })

  it("falls back to free text for a saved value when listing fails", () => {
    expect(view({ status: "error" })).toEqual({ kind: "hidden" })
    expect(view({ status: "error", value: "high" })).toEqual({ kind: "text", defaultLevel: "" })
    expect(view({ status: "error", keepVisible: true })).toEqual({ kind: "text", defaultLevel: "" })
  })
})

describe("engine effort maps", () => {
  it("reads efforts like models", () => {
    expect(parseEngineEfforts('{"pi":" high ","claude":"","codex":3}')).toEqual({ pi: "high" })
    expect(parseEngineEfforts(undefined)).toEqual({})
    expect(engineEffort({ pi: " max " }, "pi")).toBe("max")
  })

  it("sends only the selected engine's effort on create", () => {
    expect(buildCreateEngineEfforts("pi", { pi: " high ", claude: "max" })).toEqual({ pi: "high" })
    expect(buildCreateEngineEfforts("pi", { pi: "", claude: "max" })).toBeUndefined()
  })

  it("reports changed and cleared efforts", () => {
    expect(changedEngineEfforts({ pi: "high" }, { pi: "high" })).toBeNull()
    expect(changedEngineEfforts({ pi: "high" }, { pi: " ", claude: "low" })).toEqual({ pi: "", claude: "low" })
  })
})
