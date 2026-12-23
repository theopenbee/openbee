import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { I18nextProvider } from "react-i18next"
import { describe, expect, it } from "vitest"
import { MessageBubble } from "@/components/chat/message-bubble"
import type { ChatMessage, UiBlockState } from "@/lib/types"
import { parseUiBlock, type UiStepsBlock } from "@/lib/ui-blocks"
import { testI18n } from "@/test/i18n"
import { UiSteps } from "./ui-steps"

const ui = (body: string) => "```openbee-ui\n" + body + "\n```"

const message = (content: string, extra: Partial<ChatMessage> = {}): ChatMessage => ({
  id: "m1",
  sender: { type: "worker", id: "w1" },
  kind: "message",
  content,
  ts: 1_000,
  ...extra,
})

const worker = { name: "Lin", avatar: null }

const render = (msg: ChatMessage, sender: { name: string; avatar: null } | null = worker, language: "en" | "zh" = "en") =>
  renderToStaticMarkup(
    createElement(
      I18nextProvider,
      { i18n: testI18n(language) },
      createElement(MessageBubble, {
        message: msg,
        sender,
        isGroupStart: true,
        onExpandToggle: () => {},
        onCheckItem: async () => {},
        onSubmitForm: async () => {},
      }),
    ),
  )

const tags = (html: string, name: string) => html.match(new RegExp(`<${name}[^>]*>`, "g")) ?? []

const checklist = ui('{"type":"checklist","id":"b1","title":"Pack","items":["Passport",{"label":"Charger","checked":true},"Tickets"]}')

const splitForm = ui(
  '{"type":"form","id":"b2","title":"Split","submit":"Split it","fields":[' +
    '{"name":"total","label":"Total","input":"number","unit":"$"},' +
    '{"name":"payer","label":"Paid by","required":true},' +
    '{"name":"tip","label":"Tip","input":"select","options":["10%","15%"]}]}',
)

const blocks = [
  ui('{"type":"chart","chart":"bar","title":"Visits","labels":["Mon","Tue"],"series":[{"name":"Visits","values":[3,5]}]}'),
  ui('{"type":"chart","chart":"line","title":"Trend","labels":["Jan","Feb"],"series":[{"name":"A","values":[1,2]},{"name":"B","values":[2,1]}]}'),
  ui('{"type":"chart","chart":"pie","title":"Budget","labels":["Rent","Food"],"series":[{"values":[60,40]}]}'),
  ui('{"type":"steps","title":"Setup","steps":[{"title":"Install"},{"title":"Run"}]}'),
  ui('{"type":"cards","cards":[{"title":"Alcatraz","tag":"Must see","url":"https://example.com"}]}'),
  ui('{"type":"swatches","title":"Palette","colors":[{"name":"Sea","hex":"#2c67c5"}]}'),
  ui('{"type":"metrics","metrics":[{"label":"Revenue","value":"$12k","change":"+12%","tone":"positive"}]}'),
  checklist,
  splitForm,
]

describe("openbee-ui blocks in a message", () => {
  it("draws every block type in a worker reply", () => {
    const html = render(message(blocks.join("\n\n")))

    expect(html.match(/data-ui-block="/g)).toHaveLength(blocks.length)
    for (const type of ["chart", "steps", "cards", "swatches", "metrics", "checklist", "form"]) {
      expect(html).toContain(`data-ui-block="${type}"`)
    }
    expect(html).not.toContain("openbee-ui")
  })

  it("leaves a block in a user message as code", () => {
    const html = render(message(checklist, { sender: { type: "user" } }), null)

    expect(html).not.toContain("data-ui-block")
    expect(html).toContain("openbee-ui")
  })

  it("shows an invalid block as a code block", () => {
    const html = render(message(ui('{"type":"table","rows":[]}')))

    expect(html).not.toContain("data-ui-block")
    expect(html).toContain("table")
  })
})

describe("chart block", () => {
  it("names the unit of a line chart", () => {
    const html = render(
      message(ui('{"type":"chart","chart":"line","title":"Latency","unit":"ms","labels":["W1","W2"],"series":[{"values":[120,98]}]}')),
    )

    expect(html).toContain("Unit: ms")
  })

  it("reads a pie chart in the chat language", () => {
    const html = render(
      message(ui('{"type":"chart","chart":"pie","title":"Traffic","labels":["Search","Ads"],"series":[{"values":[60,40]}]}')),
      worker,
      "zh",
    )

    expect(html).toContain("各部分")
    expect(html).toContain("占比")
    expect(html).not.toContain("segments")
    expect(html).not.toContain(">Share<")
  })
})

describe("checklist block", () => {
  const checkboxes = (state?: UiBlockState) =>
    tags(render(message(checklist, state ? { ui_state: { b1: state } } : {})), "button").filter((tag) =>
      tag.includes('role="checkbox"'),
    )

  it("starts from the spec", () => {
    const boxes = checkboxes()

    expect(boxes.map((tag) => tag.includes('aria-checked="true"'))).toEqual([false, true, false])
    expect(boxes.every((tag) => !tag.includes("disabled"))).toBe(true)
  })

  it("follows the saved state and counts progress", () => {
    const state = { checked: [true, true, false] }
    const html = render(message(checklist, { ui_state: { b1: state } }))

    expect(checkboxes(state).map((tag) => tag.includes('aria-checked="true"'))).toEqual([true, true, false])
    expect(html).toContain("2 of 3 done")
  })

  it("is read-only without a block id", () => {
    const boxes = tags(render(message(ui('{"type":"checklist","items":["a"]}'))), "button").filter((tag) =>
      tag.includes('role="checkbox"'),
    )

    expect(boxes).toHaveLength(1)
    expect(boxes[0]).toContain("disabled")
  })
})

describe("form block", () => {
  it("waits for required fields before it can be sent", () => {
    const html = render(message(splitForm))
    const submit = tags(html, "button").find((tag) => tag.includes('type="submit"'))

    expect(html).toContain("Split it")
    expect(submit).toContain("disabled")
    expect(html).not.toContain("Sent")
    expect(html).toContain("Required")
  })

  it("drops the required hint once the field has a value", () => {
    const html = render(message(splitForm.replace('"required":true', '"required":true,"value":"Mia"')))

    expect(html).not.toContain("Required")
  })

  it("turns read-only with the sent values once submitted", () => {
    const html = render(message(splitForm, { ui_state: { b2: { values: { total: "120.5", payer: "Mia", tip: "15%" } } } }))

    expect(html).toContain("Sent")
    expect(html).not.toContain('type="submit"')
    expect(html).toContain('value="Mia"')
    expect(html).toContain("15%")
    expect(tags(html, "input").every((tag) => tag.includes("disabled"))).toBe(true)
  })
})

describe("steps block", () => {
  const block = parseUiBlock(
    '{"type":"steps","steps":[{"title":"Install","body":"Run **make**"},{"title":"Configure"},{"title":"Launch"}]}',
  ) as UiStepsBlock

  const renderSteps = (initialStep?: number) =>
    renderToStaticMarkup(createElement(I18nextProvider, { i18n: testI18n("en") }, createElement(UiSteps, { block, initialStep })))

  const navButton = (html: string, label: string) => {
    const at = html.indexOf(`>${label}<`)
    return html.slice(html.lastIndexOf("<button", at), at)
  }

  it("opens on the first step with Back disabled", () => {
    const html = renderSteps()

    expect(html).toContain("Step 1 of 3")
    expect(html).toContain("Install")
    expect(html).toContain('data-streamdown="strong"')
    expect(html).not.toContain("Configure</")
    expect(navButton(html, "Back")).toContain("disabled")
    expect(navButton(html, "Next")).not.toContain("disabled")
  })

  it("disables Next on the last step and clamps out-of-range steps", () => {
    const html = renderSteps(9)

    expect(html).toContain("Step 3 of 3")
    expect(html).toContain("Launch")
    expect(navButton(html, "Next")).toContain("disabled")
    expect(navButton(html, "Back")).not.toContain("disabled")
  })
})
