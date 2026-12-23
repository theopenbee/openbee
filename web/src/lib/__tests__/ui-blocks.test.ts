import { describe, expect, it, vi } from "vitest"
import {
  checkedItems,
  clampStep,
  formReady,
  formValues,
  hasUiBlocks,
  isSubmitted,
  parseUiBlock,
  splitUiBlocks,
  toggleItem,
  uiBlocksPreview,
  uiBlocksToMarkdown,
  uiLabels,
  withOverrides,
  type UiChecklistBlock,
  type UiFormBlock,
  type UiLabels,
} from "../ui-blocks"
import { testI18n } from "@/test/i18n"

const labels: UiLabels = {
  reply: "Reply with:",
  yes: "Yes",
  no: "No",
  chart: "Chart",
  steps: "Steps",
  cards: "Cards",
  swatches: "Colors",
  metrics: "Metrics",
  checklist: "Checklist",
  form: "Form",
}

const ui = (body: string) => "```openbee-ui\n" + body + "\n```"

const form = (body: string) => parseUiBlock(body) as UiFormBlock

describe("splitUiBlocks", () => {
  it("finds top-level blocks between text", () => {
    const segments = splitUiBlocks("Intro\n" + ui('{"type":"checklist","items":["a"]}') + "\nOutro")

    expect(segments).toHaveLength(3)
    expect(segments[0]).toMatchObject({ block: false, text: "Intro\n" })
    expect(segments[1]).toMatchObject({ block: true, closed: true, code: '{"type":"checklist","items":["a"]}' })
    expect(segments[2]).toMatchObject({ block: false, text: "Outro" })
  })

  it("skips blocks inside other fences", () => {
    const segments = splitUiBlocks("````markdown\n" + ui("{}") + "\n````\n")

    expect(segments).toHaveLength(1)
    expect(segments[0].block).toBe(false)
  })

  it("reads tilde fences and unclosed blocks", () => {
    const segments = splitUiBlocks('~~~openbee-ui\n{}\n~~~\n```openbee-ui\n{"a":1}')

    expect(segments).toHaveLength(2)
    expect(segments[0].closed).toBe(true)
    expect(segments[1]).toMatchObject({ closed: false, code: '{"a":1}' })
  })

  it("tells whether content holds a block", () => {
    expect(hasUiBlocks("plain text")).toBe(false)
    expect(hasUiBlocks("```js\nx\n```")).toBe(false)
    expect(hasUiBlocks(ui("{}"))).toBe(true)
  })
})

describe("parseUiBlock", () => {
  it("reads every block type", () => {
    const specs = [
      '{"type":"chart","chart":"bar","labels":["a","b"],"series":[{"values":[1,2]}]}',
      '{"type":"steps","steps":[{"title":"Open"}]}',
      '{"type":"cards","cards":[{"title":"A","url":"https://example.com"}]}',
      '{"type":"swatches","colors":[{"hex":"#fff"}]}',
      '{"type":"metrics","metrics":[{"label":"Users","value":42}]}',
      '{"type":"checklist","id":"b1","items":["a"]}',
      '{"type":"form","id":"b2","fields":[{"name":"a","label":"A"}]}',
    ]

    expect(specs.map((spec) => parseUiBlock(spec)?.type)).toEqual([
      "chart",
      "steps",
      "cards",
      "swatches",
      "metrics",
      "checklist",
      "form",
    ])
  })

  it("normalizes items, values, tones and inputs", () => {
    const checklist = parseUiBlock('{"type":"checklist","id":"b1","title":"Pack","items":["Passport",{"label":"Charger","checked":true}]}')
    const metrics = parseUiBlock('{"type":"metrics","metrics":[{"label":"Users","value":42}]}')

    expect(checklist).toMatchObject({
      id: "b1",
      title: "Pack",
      items: [
        { label: "Passport", checked: false },
        { label: "Charger", checked: true },
      ],
    })
    expect(metrics).toMatchObject({ metrics: [{ label: "Users", value: "42", tone: "neutral" }] })
    expect(form('{"type":"form","fields":[{"name":"a","label":"A"}]}').fields[0].input).toBe("text")
  })

  it("ignores fields it does not know", () => {
    expect(parseUiBlock('{"type":"checklist","items":["a"],"colour":"red"}')?.type).toBe("checklist")
  })

  it("rejects specs that cannot be drawn safely", () => {
    const broken = [
      "not json",
      "[]",
      '{"type":"table"}',
      '{"type":"chart","chart":"area","labels":["a"],"series":[{"values":[1]}]}',
      '{"type":"chart","chart":"bar","labels":["a","b"],"series":[{"values":[1]}]}',
      '{"type":"chart","chart":"bar","labels":["a"],"series":[{"values":[1]},{"values":[2]}]}',
      '{"type":"chart","chart":"pie","labels":["a"],"series":[{"values":[-1]}]}',
      '{"type":"chart","chart":"pie","labels":["a"],"series":[{"values":[0]}]}',
      '{"type":"cards","cards":[{"title":"A","url":"javascript:alert(1)"}]}',
      '{"type":"cards","cards":[{"title":"A","image":"data:image/png;base64,AAAA"}]}',
      '{"type":"swatches","colors":[{"hex":"blue"}]}',
      '{"type":"form","fields":[{"name":"a","label":"A","input":"slider"}]}',
      '{"type":"form","fields":[{"name":"a","label":"A","input":"select","options":["x","y"],"value":"z"}]}',
      '{"type":"form","fields":[{"name":"a","label":"A"},{"name":"a","label":"B"}]}',
      '{"type":"checklist","items":[]}',
    ]

    expect(broken.map((spec) => parseUiBlock(spec))).toEqual(broken.map(() => null))
  })
})

describe("uiBlocksToMarkdown", () => {
  it("writes charts, checklists, forms and swatches as Markdown", () => {
    const content =
      "Summary\n" +
      ui('{"type":"chart","chart":"line","title":"Sales","unit":"k","labels":["Jan","Feb"],"series":[{"name":"2025","values":[1,2.5]},{"name":"2026","values":[3,4]}]}') +
      "\n" +
      ui('{"type":"checklist","items":["Passport",{"label":"Charger","checked":true}]}') +
      "\n" +
      ui('{"type":"form","title":"Split","fields":[{"name":"total","label":"Total","input":"number","unit":"$"},{"name":"tip","label":"Tip","input":"select","options":["10%","15%"]}]}') +
      "\n" +
      ui('{"type":"swatches","colors":[{"name":"Sea","hex":"#2c67c5","note":"calm"}]}')

    expect(uiBlocksToMarkdown(content, labels)).toBe(
      "Summary\n" +
        "**Sales**\n\n- Jan: 2025 1 k · 2026 3 k\n- Feb: 2025 2.5 k · 2026 4 k\n" +
        "- [ ] Passport\n- [x] Charger\n" +
        "**Split**\n\nReply with:\n- Total ($)\n- Tip: 10% / 15%\n" +
        "- Sea `#2C67C5` calm",
    )
  })

  it("writes steps, cards and metrics as Markdown", () => {
    const content =
      ui('{"type":"steps","steps":[{"title":"Open","body":"Lift the lid\\nGently"},{"title":"Close"}]}') +
      "\n" +
      ui('{"type":"cards","cards":[{"title":"Alcatraz","subtitle":"Island","tag":"Must see","body":"Ferry","url":"https://example.com"}]}') +
      "\n" +
      ui('{"type":"metrics","metrics":[{"label":"Revenue","value":"$12k","change":"+12%","tone":"positive"}]}')

    expect(uiBlocksToMarkdown(content, labels)).toBe(
      "1. **Open**\n   Lift the lid\n   Gently\n2. **Close**\n" +
        "- **Alcatraz** · Island · Must see\n  Ferry\n  https://example.com\n" +
        "- Revenue: **$12k** (+12%)",
    )
  })

  it("keeps broken blocks and plain content as they are", () => {
    const broken = ui('{"type":"nope"}')

    expect(uiBlocksToMarkdown(broken, labels)).toBe(broken)
    expect(uiBlocksToMarkdown("just text\n", labels)).toBe("just text\n")
  })

  it("uses the reply label of the current language", () => {
    const zh = uiLabels(testI18n("zh").t)
    const content = ui('{"type":"form","fields":[{"name":"veg","label":"Veg","input":"toggle"}]}')

    expect(zh.reply).not.toBe(labels.reply)
    expect(uiBlocksToMarkdown(content, zh)).toBe(`${zh.reply}\n- Veg`)
  })
})

describe("uiBlocksPreview", () => {
  it("uses the block title or its type name", () => {
    const content =
      "Look \n" +
      ui('{"type":"chart","chart":"pie","title":"Budget","labels":["a"],"series":[{"values":[1]}]}') +
      "\n" +
      ui('{"type":"checklist","items":["a"]}')

    expect(uiBlocksPreview(content, labels)).toBe("Look \nBudget\nChecklist")
  })
})

describe("checklist state", () => {
  const block = parseUiBlock('{"type":"checklist","id":"b1","items":["a",{"label":"b","checked":true},"c"]}') as UiChecklistBlock

  it("starts from the spec and follows the saved state", () => {
    expect(checkedItems(block)).toEqual([false, true, false])
    expect(checkedItems(block, { checked: [true, false, true] })).toEqual([true, false, true])
    expect(checkedItems(block, { checked: [true] })).toEqual([false, true, false])
  })

  it("lays pending toggles over the saved state", () => {
    expect(withOverrides([false, true, false], { 0: true, 1: false })).toEqual([true, false, false])
  })

  it("shows a toggle at once and clears it once the server answers", async () => {
    const override = vi.fn()
    const send = vi.fn().mockResolvedValue(undefined)

    await expect(toggleItem(2, true, { override, send })).resolves.toBe(true)
    expect(send).toHaveBeenCalledWith(2, true)
    expect(override.mock.calls).toEqual([
      [2, true],
      [2, undefined],
    ])
  })

  it("reverts a toggle the server refused", async () => {
    const override = vi.fn()
    const send = vi.fn().mockRejectedValue(new Error("offline"))

    await expect(toggleItem(0, true, { override, send })).resolves.toBe(false)
    expect(override.mock.calls).toEqual([
      [0, true],
      [0, undefined],
    ])
  })
})

describe("form state", () => {
  const block = form(
    '{"type":"form","id":"b1","fields":[' +
      '{"name":"total","label":"Total","input":"number","min":5,"required":true},' +
      '{"name":"people","label":"People","input":"slider","min":1,"max":20},' +
      '{"name":"tip","label":"Tip","input":"select","options":["10%","15%"],"value":"15%"},' +
      '{"name":"veg","label":"Vegetarian","input":"toggle"},' +
      '{"name":"note","label":"Note","required":true}]}',
  )

  it("starts from defaults and field ranges", () => {
    expect(formValues(block)).toEqual({ total: "5", people: "1", tip: "15%", veg: "false", note: "" })
  })

  it("shows the saved values once submitted", () => {
    const state = { values: { total: "120.5", people: "4", tip: "10%", veg: "true", note: "hi" } }

    expect(isSubmitted(state)).toBe(true)
    expect(isSubmitted({})).toBe(false)
    expect(formValues(block, state)).toEqual(state.values)
  })

  it("waits for every required field", () => {
    expect(formReady(block, formValues(block))).toBe(false)
    expect(formReady(block, { ...formValues(block), note: "  " })).toBe(false)
    expect(formReady(block, { ...formValues(block), note: "hi" })).toBe(true)
  })
})

describe("clampStep", () => {
  it("keeps the step inside the list", () => {
    expect(clampStep(-1, 3)).toBe(0)
    expect(clampStep(1, 3)).toBe(1)
    expect(clampStep(5, 3)).toBe(2)
    expect(clampStep(0, 0)).toBe(0)
  })
})
