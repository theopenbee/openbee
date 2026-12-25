import { parseEngineArgs } from "./engine-args"
import { engineEffort, parseEngineEfforts } from "./engine-efforts"
import { engineModel, parseEngineModels } from "./engine-models"
import {
  SYSTEM_CONFIG_KEY_DEFAULT_ENGINE,
  SYSTEM_CONFIG_KEY_ENGINE_ARGS_BEE,
  SYSTEM_CONFIG_KEY_ENGINE_EFFORTS_BEE,
  SYSTEM_CONFIG_KEY_ENGINE_MODELS_BEE,
  newWorkerEngine,
  type Engine,
} from "./types"

export interface BeeSettings {
  engine: Engine
  models: Record<string, string>
  efforts: Record<string, string>
  args: Record<string, string>
}

export interface BeeEngineValues {
  model: string
  effort: string
  args: string
}

export interface BeeDraft extends BeeEngineValues {
  engine: Engine
}

export function readBeeSettings(configs: Record<string, string> | undefined): BeeSettings {
  return {
    engine: configs?.[SYSTEM_CONFIG_KEY_DEFAULT_ENGINE] ?? "",
    models: parseEngineModels(configs?.[SYSTEM_CONFIG_KEY_ENGINE_MODELS_BEE]),
    efforts: parseEngineEfforts(configs?.[SYSTEM_CONFIG_KEY_ENGINE_EFFORTS_BEE]),
    args: parseEngineArgs(configs?.[SYSTEM_CONFIG_KEY_ENGINE_ARGS_BEE]),
  }
}

export function beeEngine(settings: BeeSettings, enabled: readonly Engine[]): Engine {
  return newWorkerEngine(settings.engine, enabled)
}

export function beeEngineValues(settings: BeeSettings, engine: Engine): BeeEngineValues {
  return {
    model: engineModel(settings.models, engine),
    effort: engineEffort(settings.efforts, engine),
    args: engine ? (settings.args[engine] ?? "").trim() : "",
  }
}

export function withEngineValue(values: Record<string, string>, engine: Engine, value: string): Record<string, string> {
  const trimmed = value.trim()
  if (trimmed) return { ...values, [engine]: trimmed }
  return Object.fromEntries(Object.entries(values).filter(([key]) => key !== engine))
}

export function beeSettingsWrites(
  opened: BeeSettings,
  draft: BeeDraft,
  latest: BeeSettings = opened,
): Record<string, string> {
  const writes: Record<string, string> = {}
  if (!draft.engine) return writes
  if (draft.engine !== opened.engine) writes[SYSTEM_CONFIG_KEY_DEFAULT_ENGINE] = draft.engine
  const before = beeEngineValues(opened, draft.engine)
  const maps: [string, Record<string, string>, string, string][] = [
    [SYSTEM_CONFIG_KEY_ENGINE_MODELS_BEE, latest.models, before.model, draft.model],
    [SYSTEM_CONFIG_KEY_ENGINE_EFFORTS_BEE, latest.efforts, before.effort, draft.effort],
    [SYSTEM_CONFIG_KEY_ENGINE_ARGS_BEE, latest.args, before.args, draft.args],
  ]
  for (const [key, values, saved, edited] of maps) {
    if (edited.trim() !== saved) writes[key] = JSON.stringify(withEngineValue(values, draft.engine, edited))
  }
  return writes
}
