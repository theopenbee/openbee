import type { UiBlockState } from "@/lib/types"

export const UI_BLOCK_LANGUAGE = "openbee-ui"

export type UiBlockType = "chart" | "steps" | "cards" | "swatches" | "metrics" | "checklist" | "form"
export type UiChartKind = "bar" | "line" | "pie"
export type UiTone = "positive" | "negative" | "neutral"
export type UiInput = "text" | "number" | "slider" | "select" | "toggle"

export interface UiSeries {
  name?: string
  values: number[]
}

export interface UiStep {
  title: string
  body?: string
  image?: string
}

export interface UiCard {
  title: string
  subtitle?: string
  body?: string
  image?: string
  url?: string
  tag?: string
}

export interface UiColor {
  name?: string
  hex: string
  note?: string
}

export interface UiMetric {
  label: string
  value: string
  change?: string
  tone: UiTone
  note?: string
}

export interface UiItem {
  label: string
  checked: boolean
}

export interface UiField {
  name: string
  label: string
  input: UiInput
  placeholder?: string
  options?: string[]
  min?: number
  max?: number
  step?: number
  unit?: string
  value?: string
  required?: boolean
}

interface UiBase {
  id?: string
  title?: string
}

export type UiChartBlock = UiBase & { type: "chart"; chart: UiChartKind; unit?: string; labels: string[]; series: UiSeries[] }
export type UiStepsBlock = UiBase & { type: "steps"; steps: UiStep[] }
export type UiCardsBlock = UiBase & { type: "cards"; cards: UiCard[] }
export type UiSwatchesBlock = UiBase & { type: "swatches"; colors: UiColor[] }
export type UiMetricsBlock = UiBase & { type: "metrics"; metrics: UiMetric[] }
export type UiChecklistBlock = UiBase & { type: "checklist"; items: UiItem[] }
export type UiFormBlock = UiBase & { type: "form"; fields: UiField[]; submit?: string }

export type UiBlock =
  | UiChartBlock
  | UiStepsBlock
  | UiCardsBlock
  | UiSwatchesBlock
  | UiMetricsBlock
  | UiChecklistBlock
  | UiFormBlock

export interface UiLabels {
  reply: string
  yes: string
  no: string
  chart: string
  steps: string
  cards: string
  swatches: string
  metrics: string
  checklist: string
  form: string
}

export interface UiSegment {
  text?: string
  code?: string
  block: boolean
  closed: boolean
}

const HEX = /^#(?:[0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$/
const FIELD_NAME = /^[A-Za-z][A-Za-z0-9_]{0,31}$/
const CHARTS: UiChartKind[] = ["bar", "line", "pie"]
const TONES: UiTone[] = ["positive", "negative", "neutral"]
const INPUTS: UiInput[] = ["text", "number", "slider", "select", "toggle"]

type Raw = Record<string, unknown>

class Invalid extends Error {}

function isObject(value: unknown): value is Raw {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

function optionalString(raw: Raw, key: string): string | undefined {
  const value = raw[key]
  if (value === undefined || value === null) return undefined
  if (typeof value !== "string") throw new Invalid(key)
  const text = value.trim()
  return text === "" ? undefined : value
}

function requiredString(raw: Raw, key: string): string {
  const value = optionalString(raw, key)
  if (value === undefined) throw new Invalid(key)
  return value
}

function optionalNumber(raw: Raw, key: string): number | undefined {
  const value = raw[key]
  if (value === undefined || value === null) return undefined
  if (typeof value !== "number" || !Number.isFinite(value)) throw new Invalid(key)
  return value
}

function flexString(value: unknown, key: string): string | undefined {
  if (value === undefined || value === null) return undefined
  if (typeof value === "string") return value
  if (typeof value === "number" && Number.isFinite(value)) return formatNumber(value)
  if (typeof value === "boolean") return String(value)
  throw new Invalid(key)
}

function list(raw: Raw, key: string): unknown[] {
  const value = raw[key]
  if (!Array.isArray(value) || value.length === 0) throw new Invalid(key)
  return value
}

function objects(raw: Raw, key: string): Raw[] {
  return list(raw, key).map((item) => {
    if (!isObject(item)) throw new Invalid(key)
    return item
  })
}

function optionalUrl(raw: Raw, key: string): string | undefined {
  const value = optionalString(raw, key)
  if (value === undefined) return undefined
  let url: URL
  try {
    url = new URL(value)
  } catch {
    throw new Invalid(key)
  }
  if ((url.protocol !== "http:" && url.protocol !== "https:") || !url.host) throw new Invalid(key)
  return value
}

function parseChart(raw: Raw): UiChartBlock {
  const chart = raw.chart
  if (!CHARTS.includes(chart as UiChartKind)) throw new Invalid("chart")
  const labels = list(raw, "labels").map((label) => {
    if (typeof label !== "string" || label.trim() === "") throw new Invalid("labels")
    return label
  })
  const series = objects(raw, "series").map((item) => {
    const values = list(item, "values").map((value) => {
      if (typeof value !== "number" || !Number.isFinite(value)) throw new Invalid("values")
      return value
    })
    if (values.length !== labels.length) throw new Invalid("values")
    return { name: optionalString(item, "name"), values }
  })
  if (chart !== "line" && series.length !== 1) throw new Invalid("series")
  if (chart === "pie" && (series[0].values.some((value) => value < 0) || series[0].values.reduce((a, b) => a + b, 0) <= 0)) {
    throw new Invalid("values")
  }
  return { type: "chart", chart: chart as UiChartKind, unit: optionalString(raw, "unit"), labels, series }
}

function parseField(raw: Raw): UiField {
  const name = requiredString(raw, "name").trim()
  if (!FIELD_NAME.test(name)) throw new Invalid("name")
  const input = (optionalString(raw, "input")?.trim() ?? "text") as UiInput
  if (!INPUTS.includes(input)) throw new Invalid("input")
  const field: UiField = {
    name,
    label: requiredString(raw, "label"),
    input,
    placeholder: optionalString(raw, "placeholder"),
    min: optionalNumber(raw, "min"),
    max: optionalNumber(raw, "max"),
    step: optionalNumber(raw, "step"),
    unit: optionalString(raw, "unit"),
    value: flexString(raw.value, "value"),
    required: raw.required === true,
  }
  if (input === "select") {
    const options = list(raw, "options").map((option) => {
      if (typeof option !== "string" || option.trim() === "") throw new Invalid("options")
      return option
    })
    if (options.length < 2) throw new Invalid("options")
    field.options = options
    if (field.value !== undefined && field.value !== "" && !options.includes(field.value)) throw new Invalid("value")
  }
  if (input === "slider" && (field.min === undefined || field.max === undefined || field.min >= field.max)) {
    throw new Invalid("slider")
  }
  if (field.step !== undefined && field.step <= 0) throw new Invalid("step")
  return field
}

function parseFields(raw: Raw): UiField[] {
  const fields = objects(raw, "fields").map(parseField)
  const names = new Set(fields.map((field) => field.name))
  if (names.size !== fields.length) throw new Invalid("fields")
  return fields
}

function parseBlock(raw: Raw): UiBlock {
  switch (raw.type) {
    case "chart":
      return parseChart(raw)
    case "steps":
      return {
        type: "steps",
        steps: objects(raw, "steps").map((step) => ({
          title: requiredString(step, "title"),
          body: optionalString(step, "body"),
          image: optionalUrl(step, "image"),
        })),
      }
    case "cards":
      return {
        type: "cards",
        cards: objects(raw, "cards").map((card) => ({
          title: requiredString(card, "title"),
          subtitle: optionalString(card, "subtitle"),
          body: optionalString(card, "body"),
          image: optionalUrl(card, "image"),
          url: optionalUrl(card, "url"),
          tag: optionalString(card, "tag"),
        })),
      }
    case "swatches":
      return {
        type: "swatches",
        colors: objects(raw, "colors").map((color) => {
          const hex = requiredString(color, "hex")
          if (!HEX.test(hex)) throw new Invalid("hex")
          return { name: optionalString(color, "name"), hex, note: optionalString(color, "note") }
        }),
      }
    case "metrics":
      return {
        type: "metrics",
        metrics: objects(raw, "metrics").map((metric) => {
          const value = flexString(metric.value, "value")
          if (value === undefined || value.trim() === "") throw new Invalid("value")
          const tone = (optionalString(metric, "tone") ?? "neutral") as UiTone
          if (!TONES.includes(tone)) throw new Invalid("tone")
          return {
            label: requiredString(metric, "label"),
            value,
            change: optionalString(metric, "change"),
            tone,
            note: optionalString(metric, "note"),
          }
        }),
      }
    case "checklist":
      return {
        type: "checklist",
        items: list(raw, "items").map((item) => {
          if (typeof item === "string") {
            if (item.trim() === "") throw new Invalid("items")
            return { label: item, checked: false }
          }
          if (!isObject(item)) throw new Invalid("items")
          return { label: requiredString(item, "label"), checked: item.checked === true }
        }),
      }
    case "form":
      return { type: "form", fields: parseFields(raw), submit: optionalString(raw, "submit") }
  }
  throw new Invalid("type")
}

export function parseUiBlock(code: string): UiBlock | null {
  let raw: unknown
  try {
    raw = JSON.parse(code)
  } catch {
    return null
  }
  if (!isObject(raw)) return null
  try {
    const block = parseBlock(raw)
    const title = optionalString(raw, "title")
    const id = optionalString(raw, "id")
    return { ...block, ...(title ? { title } : {}), ...(id ? { id } : {}) }
  } catch (error) {
    if (error instanceof Invalid) return null
    throw error
  }
}

interface Fence {
  char: string
  length: number
  ui: boolean
  start: number
  body: number
}

function leadingSpaces(line: string): number | null {
  let n = 0
  while (n < line.length && line[n] === " ") n++
  return n <= 3 ? n : null
}

function opening(line: string): Omit<Fence, "start" | "body"> | null {
  const indent = leadingSpaces(line)
  if (indent === null) return null
  const rest = line.slice(indent)
  const char = rest[0]
  if (rest.length < 3 || (char !== "`" && char !== "~")) return null
  let length = 0
  while (length < rest.length && rest[length] === char) length++
  if (length < 3) return null
  const info = rest.slice(length).trim()
  if (char === "`" && info.includes("`")) return null
  return { char, length, ui: info.split(" ")[0] === UI_BLOCK_LANGUAGE }
}

function closing(line: string, fence: Fence): boolean {
  const indent = leadingSpaces(line)
  if (indent === null) return false
  const rest = line.slice(indent)
  let length = 0
  while (length < rest.length && rest[length] === fence.char) length++
  return length >= fence.length && rest.slice(length).trim() === ""
}

function trimNewline(text: string): string {
  const once = text.endsWith("\n") ? text.slice(0, -1) : text
  return once.endsWith("\r") ? once.slice(0, -1) : once
}

export function splitUiBlocks(content: string): UiSegment[] {
  if (!content.includes(UI_BLOCK_LANGUAGE)) return [{ text: content, block: false, closed: false }]
  const segments: UiSegment[] = []
  let textStart = 0
  let open: Fence | null = null
  let pos = 0
  while (pos < content.length) {
    const end = content.indexOf("\n", pos)
    const next = end === -1 ? content.length : end + 1
    const line = content.slice(pos, next).replace(/[\r\n]+$/, "")
    if (open === null) {
      const fence = opening(line)
      if (fence) open = { ...fence, start: pos, body: next }
    } else if (closing(line, open)) {
      if (open.ui) {
        if (open.start > textStart) segments.push({ text: content.slice(textStart, open.start), block: false, closed: false })
        segments.push({ code: trimNewline(content.slice(open.body, pos)), block: true, closed: true })
        textStart = next
      }
      open = null
    }
    pos = next
  }
  if (open?.ui) {
    if (open.start > textStart) segments.push({ text: content.slice(textStart, open.start), block: false, closed: false })
    segments.push({ code: trimNewline(content.slice(open.body)), block: true, closed: false })
    textStart = content.length
  }
  if (textStart < content.length) segments.push({ text: content.slice(textStart), block: false, closed: false })
  return segments
}

export function hasUiBlocks(content: string): boolean {
  return splitUiBlocks(content).some((segment) => segment.block)
}

export function fenceUiBlock(code: string): string {
  let longest = 0
  let run = 0
  for (const char of code) {
    run = char === "`" ? run + 1 : 0
    longest = Math.max(longest, run)
  }
  const marker = "`".repeat(Math.max(3, longest + 1))
  return `${marker}${UI_BLOCK_LANGUAGE}\n${code}\n${marker}`
}

export function formatNumber(value: number): string {
  return String(value)
}

function withUnit(value: string, unit?: string): string {
  return unit ? `${value} ${unit}` : value
}

function indented(body: string | undefined, prefix: string): string[] {
  const text = (body ?? "").trim()
  if (text === "") return []
  return text.split("\n").map((line) => (line.trim() === "" ? "" : prefix + line))
}

function blockMarkdown(block: UiBlock, labels: UiLabels): string {
  const lines: string[] = []
  if (block.title) lines.push(`**${block.title}**`, "")
  switch (block.type) {
    case "chart":
      block.labels.forEach((label, i) => {
        if (block.series.length === 1) {
          lines.push(`- ${label}: ${withUnit(formatNumber(block.series[0].values[i]), block.unit)}`)
          return
        }
        const parts = block.series.map((series) =>
          `${series.name ?? ""} ${withUnit(formatNumber(series.values[i]), block.unit)}`.trim(),
        )
        lines.push(`- ${label}: ${parts.join(" · ")}`)
      })
      break
    case "steps":
      block.steps.forEach((step, i) => {
        lines.push(`${i + 1}. **${step.title}**`, ...indented(step.body, "   "))
      })
      break
    case "cards":
      for (const card of block.cards) {
        let head = `- **${card.title}**`
        if (card.subtitle) head += ` · ${card.subtitle}`
        if (card.tag) head += ` · ${card.tag}`
        lines.push(head, ...indented(card.body, "  "))
        if (card.url) lines.push(`  ${card.url}`)
      }
      break
    case "swatches":
      for (const color of block.colors) {
        let line = "- "
        if (color.name) line += `${color.name} `
        line += `\`${color.hex.toUpperCase()}\``
        if (color.note) line += ` ${color.note}`
        lines.push(line)
      }
      break
    case "metrics":
      for (const metric of block.metrics) {
        let line = `- ${metric.label}: **${metric.value}**`
        if (metric.change) line += ` (${metric.change})`
        if (metric.note) line += ` ${metric.note}`
        lines.push(line)
      }
      break
    case "checklist":
      for (const item of block.items) lines.push(`- ${item.checked ? "[x]" : "[ ]"} ${item.label}`)
      break
    case "form":
      lines.push(labels.reply)
      for (const field of block.fields) {
        let line = `- ${field.label}`
        if (field.input === "select") line += `: ${(field.options ?? []).join(" / ")}`
        else if (field.unit) line += ` (${field.unit})`
        lines.push(line)
      }
      break
  }
  return lines.join("\n")
}

function replaceBlocks(content: string, render: (block: UiBlock) => string): string {
  if (!content.includes(UI_BLOCK_LANGUAGE)) return content
  let out = ""
  for (const segment of splitUiBlocks(content)) {
    if (!segment.block) {
      out += segment.text ?? ""
      continue
    }
    const block = parseUiBlock(segment.code ?? "")
    out += `${block ? render(block) : fenceUiBlock(segment.code ?? "")}\n`
  }
  return (out.endsWith("\n") ? out.slice(0, -1) : out) + (content.endsWith("\n") ? "\n" : "")
}

export function uiBlocksToMarkdown(content: string, labels: UiLabels): string {
  return replaceBlocks(content, (block) => blockMarkdown(block, labels))
}

export function uiBlocksPreview(content: string, labels: UiLabels): string {
  return replaceBlocks(content, (block) => block.title ?? labels[block.type])
}

type Translate = (key: string) => string

export function uiLabels(t: Translate): UiLabels {
  return {
    reply: t("uiBlock.reply"),
    yes: t("uiBlock.yes"),
    no: t("uiBlock.no"),
    chart: t("uiBlock.chart"),
    steps: t("uiBlock.steps"),
    cards: t("uiBlock.cards"),
    swatches: t("uiBlock.swatches"),
    metrics: t("uiBlock.metrics"),
    checklist: t("uiBlock.checklist"),
    form: t("uiBlock.form"),
  }
}

export function checkedItems(block: UiChecklistBlock, state?: UiBlockState): boolean[] {
  const saved = state?.checked
  if (saved && saved.length === block.items.length) return saved
  return block.items.map((item) => item.checked)
}

export function withOverrides(checked: boolean[], overrides: Record<number, boolean>): boolean[] {
  return checked.map((value, index) => overrides[index] ?? value)
}

export async function toggleItem(
  index: number,
  checked: boolean,
  hooks: {
    override: (index: number, checked: boolean | undefined) => void
    send: (index: number, checked: boolean) => Promise<void>
  },
): Promise<boolean> {
  hooks.override(index, checked)
  try {
    await hooks.send(index, checked)
    return true
  } catch {
    return false
  } finally {
    hooks.override(index, undefined)
  }
}

export function isSubmitted(state?: UiBlockState): boolean {
  return Object.keys(state?.values ?? {}).length > 0
}

function startValue(field: UiField): string {
  if (field.value !== undefined) return field.value
  switch (field.input) {
    case "toggle":
      return "false"
    case "slider":
      return formatNumber(field.min ?? 0)
    case "number":
      return formatNumber(Math.min(Math.max(0, field.min ?? 0), field.max ?? Number.POSITIVE_INFINITY))
    default:
      return ""
  }
}

export function formValues(block: UiFormBlock, state?: UiBlockState): Record<string, string> {
  const saved = state?.values
  return Object.fromEntries(block.fields.map((field) => [field.name, saved ? (saved[field.name] ?? "") : startValue(field)]))
}

export function formReady(block: UiFormBlock, values: Record<string, string>): boolean {
  return block.fields.every((field) => !field.required || (values[field.name] ?? "").trim() !== "")
}

export function clampStep(index: number, total: number): number {
  return Math.min(Math.max(index, 0), Math.max(total - 1, 0))
}
