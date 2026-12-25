import type { ModelListStatus } from "./engine-models"
import type { EngineModel, EngineModelCatalog } from "./types"

export {
  buildCreateEngineModels as buildCreateEngineEfforts,
  changedEngineModels as changedEngineEfforts,
  engineModel as engineEffort,
  parseEngineModels as parseEngineEfforts,
} from "./engine-models"

type Translate = (key: string) => string

export const DEFAULT_EFFORT_OPTION = ":default"

const LEVEL_LABEL_KEYS = new Map<string, string>([
  ["off", "workers.form.effortLevels.off"],
  ["none", "workers.form.effortLevels.off"],
  ["minimal", "workers.form.effortLevels.minimal"],
  ["low", "workers.form.effortLevels.low"],
  ["medium", "workers.form.effortLevels.medium"],
  ["high", "workers.form.effortLevels.high"],
  ["xhigh", "workers.form.effortLevels.xhigh"],
  ["max", "workers.form.effortLevels.max"],
])

export function effortLabel(level: string, t: Translate): string {
  const key = LEVEL_LABEL_KEYS.get(level)
  return key ? t(key) : level
}

function catalogModel(catalog: EngineModelCatalog, model: string): EngineModel | undefined {
  const id = model.trim()
  return id ? catalog.models.find((entry) => entry.id === id) : undefined
}

export function effortSupported(catalog: EngineModelCatalog): boolean {
  return catalog.efforts !== undefined || catalog.models.some((entry) => entry.efforts !== undefined)
}

export function effortLevels(catalog: EngineModelCatalog, model: string): string[] {
  return catalogModel(catalog, model)?.efforts ?? catalog.efforts ?? []
}

export function defaultEffort(catalog: EngineModelCatalog, model: string): string {
  return catalogModel(catalog, model)?.default_effort ?? ""
}

export type EffortFieldView =
  | { kind: "hidden" }
  | { kind: "text"; defaultLevel: string }
  | { kind: "select"; levels: string[]; defaultLevel: string; selected: string; unsupported: string }

export interface EffortFieldInput {
  catalog: EngineModelCatalog
  status: ModelListStatus
  model: string
  value: string
  keepVisible?: boolean
}

export function effortFieldView({ catalog, status, model, value, keepVisible }: EffortFieldInput): EffortFieldView {
  const saved = value.trim()
  const ready = status === "ready"
  if (!keepVisible && saved === "" && !(ready && effortSupported(catalog))) return { kind: "hidden" }
  const levels = ready ? effortLevels(catalog, model) : []
  const defaultLevel = defaultEffort(catalog, model)
  if (levels.length === 0) return { kind: "text", defaultLevel }
  return {
    kind: "select",
    levels,
    defaultLevel,
    selected: saved,
    unsupported: saved && !levels.includes(saved) ? saved : "",
  }
}
