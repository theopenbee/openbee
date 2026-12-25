import { describe, expect, it } from "vitest"
import {
  beeEngine,
  beeEngineValues,
  beeSettingsWrites,
  readBeeSettings,
  withEngineValue,
  type BeeDraft,
  type BeeSettings,
} from "../bee-settings"

const SAVED: BeeSettings = {
  engine: "pi",
  models: { pi: "deepseek/deepseek-flash", claude: "opus" },
  efforts: { pi: "high", codex: "low" },
  args: { pi: "--verbose", claude: " --add-dir ~/x " },
}

const draft = (over: Partial<BeeDraft> = {}): BeeDraft => ({
  engine: "pi",
  ...beeEngineValues(SAVED, over.engine ?? "pi"),
  ...over,
})

describe("readBeeSettings", () => {
  it("reads the default engine and the Bee maps", () => {
    expect(
      readBeeSettings({
        default_engine: "pi",
        engine_models_bee: '{"pi":" a/b ","claude":""}',
        engine_efforts_bee: '{"pi":"max"}',
        engine_args_bee: '{"pi":"--x","codex":3}',
        engine_models_global: '{"pi":"ignored"}',
      }),
    ).toEqual({ engine: "pi", models: { pi: "a/b" }, efforts: { pi: "max" }, args: { pi: "--x" } })
  })

  it("is empty without configs", () => {
    expect(readBeeSettings(undefined)).toEqual({ engine: "", models: {}, efforts: {}, args: {} })
    expect(readBeeSettings({ engine_args_bee: "{", engine_models_bee: "[]" })).toEqual({
      engine: "",
      models: {},
      efforts: {},
      args: {},
    })
  })
})

describe("beeEngine", () => {
  it("resolves the default engine like new workers do", () => {
    expect(beeEngine(SAVED, ["claude", "pi"])).toBe("pi")
    expect(beeEngine({ ...SAVED, engine: "codex" }, ["claude", "pi"])).toBe("claude")
    expect(beeEngine({ ...SAVED, engine: "" }, ["claude"])).toBe("claude")
    expect(beeEngine(SAVED, [])).toBe("")
  })
})

describe("beeEngineValues", () => {
  it("reads the values stored for one engine", () => {
    expect(beeEngineValues(SAVED, "pi")).toEqual({ model: "deepseek/deepseek-flash", effort: "high", args: "--verbose" })
    expect(beeEngineValues(SAVED, "claude")).toEqual({ model: "opus", effort: "", args: "--add-dir ~/x" })
    expect(beeEngineValues(SAVED, "")).toEqual({ model: "", effort: "", args: "" })
  })
})

describe("withEngineValue", () => {
  it("sets the trimmed value and keeps the other engines", () => {
    expect(withEngineValue({ pi: "a", claude: "b" }, "pi", " c ")).toEqual({ pi: "c", claude: "b" })
    expect(withEngineValue({ claude: "b" }, "pi", "c")).toEqual({ claude: "b", pi: "c" })
  })

  it("removes the entry for an empty value", () => {
    expect(withEngineValue({ pi: "a", claude: "b" }, "pi", " ")).toEqual({ claude: "b" })
    expect(withEngineValue({ claude: "b" }, "pi", "")).toEqual({ claude: "b" })
  })
})

describe("beeSettingsWrites", () => {
  it("writes nothing when nothing changed", () => {
    expect(beeSettingsWrites(SAVED, draft())).toEqual({})
    expect(beeSettingsWrites(SAVED, draft({ model: " deepseek/deepseek-flash ", args: "--verbose " }))).toEqual({})
  })

  it("writes only the changed keys", () => {
    expect(beeSettingsWrites(SAVED, draft({ model: "deepseek/deepseek-pro" }))).toEqual({
      engine_models_bee: JSON.stringify({ pi: "deepseek/deepseek-pro", claude: "opus" }),
    })
    expect(beeSettingsWrites(SAVED, draft({ effort: "low" }))).toEqual({
      engine_efforts_bee: JSON.stringify({ pi: "low", codex: "low" }),
    })
    expect(beeSettingsWrites(SAVED, draft({ args: "--quiet" }))).toEqual({
      engine_args_bee: JSON.stringify({ pi: "--quiet", claude: " --add-dir ~/x " }),
    })
  })

  it("writes the default engine when it changed", () => {
    expect(beeSettingsWrites(SAVED, draft({ engine: "claude" }))).toEqual({ default_engine: "claude" })
    expect(beeSettingsWrites(SAVED, draft({ engine: "claude", model: "sonnet" }))).toEqual({
      default_engine: "claude",
      engine_models_bee: JSON.stringify({ pi: "deepseek/deepseek-flash", claude: "sonnet" }),
    })
  })

  it("writes the shown engine when the stored one is not installed", () => {
    expect(beeSettingsWrites({ ...SAVED, engine: "codex" }, draft())).toEqual({ default_engine: "pi" })
  })

  it("removes the entry of a cleared value", () => {
    const writes = beeSettingsWrites(SAVED, draft({ model: "", effort: " ", args: "" }))
    expect(writes).toEqual({
      engine_models_bee: JSON.stringify({ claude: "opus" }),
      engine_efforts_bee: JSON.stringify({ codex: "low" }),
      engine_args_bee: JSON.stringify({ claude: " --add-dir ~/x " }),
    })
  })

  it("updates the latest maps without reverting values changed elsewhere", () => {
    const latest: BeeSettings = { ...SAVED, models: { pi: "deepseek/deepseek-flash", claude: "haiku", codex: "o3" } }
    expect(beeSettingsWrites(SAVED, draft(), latest)).toEqual({})
    expect(beeSettingsWrites(SAVED, draft({ model: "a/b" }), latest)).toEqual({
      engine_models_bee: JSON.stringify({ pi: "a/b", claude: "haiku", codex: "o3" }),
    })
  })

  it("writes nothing without an engine", () => {
    expect(beeSettingsWrites({ engine: "", models: {}, efforts: {}, args: {} }, { engine: "", model: "x", effort: "", args: "" })).toEqual({})
  })
})
