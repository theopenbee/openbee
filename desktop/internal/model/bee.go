package model

import (
	"encoding/json"
	"maps"
)

const (
	KeyDefaultEngine = "default_engine"
	KeyBeeArgs       = "engine_args_bee"
	KeyBeeModels     = "engine_models_bee"
	KeyBeeEfforts    = "engine_efforts_bee"
)

type BeeConfig struct {
	Engine                string
	Args, Models, Efforts map[string]string
}

type BeeValues struct {
	Model, Effort, Args string
}

type BeeForm struct {
	Engine string
	BeeValues
}

func ParseBeeConfig(data map[string]string) BeeConfig {
	return BeeConfig{
		Engine:  data[KeyDefaultEngine],
		Args:    CleanEngineArgs(ParseEngineArgsConfig(data[KeyBeeArgs])),
		Models:  ParseEngineModelsConfig(data[KeyBeeModels]),
		Efforts: ParseEngineEffortsConfig(data[KeyBeeEfforts]),
	}
}

func (c BeeConfig) For(engine string) BeeValues {
	return BeeValues{Model: c.Models[engine], Effort: c.Efforts[engine], Args: c.Args[engine]}
}

func BeeChanges(saved BeeConfig, f BeeForm) map[string]string {
	changes := map[string]string{}
	if f.Engine == "" {
		return changes
	}
	if f.Engine != saved.Engine {
		changes[KeyDefaultEngine] = f.Engine
	}
	entry := func(key string, stored map[string]string, value string, clean func(map[string]string) map[string]string) {
		next := maps.Clone(stored)
		if next == nil {
			next = map[string]string{}
		}
		next[f.Engine] = value
		if next = clean(next); !maps.Equal(next, clean(stored)) {
			out, _ := json.Marshal(next)
			changes[key] = string(out)
		}
	}
	entry(KeyBeeModels, saved.Models, f.Model, CleanEngineModels)
	entry(KeyBeeEfforts, saved.Efforts, f.Effort, CleanEngineEfforts)
	entry(KeyBeeArgs, saved.Args, f.Args, CleanEngineArgs)
	return changes
}
