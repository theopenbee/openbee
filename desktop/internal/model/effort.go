package model

import (
	"slices"
	"strings"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

type EffortMode int

const (
	EffortHidden EffortMode = iota
	EffortFree
	EffortChoice
)

type EffortSource struct {
	Catalog api.EngineCatalog
	Listed  bool
	Model   string
	Saved   string
	Value   string
}

type EffortView struct {
	Mode        EffortMode
	Levels      []string
	Default     string
	Unsupported string
}

func (v EffortView) Equal(o EffortView) bool {
	return v.Mode == o.Mode && v.Default == o.Default && v.Unsupported == o.Unsupported && slices.Equal(v.Levels, o.Levels)
}

func CleanEngineEfforts(m map[string]string) map[string]string {
	return CleanEngineModels(m)
}

func ChangedEngineEfforts(stored, edited map[string]string) map[string]string {
	return ChangedEngineModels(stored, edited)
}

func ParseEngineEffortsConfig(raw string) map[string]string {
	return ParseEngineModelsConfig(raw)
}

func EffortSupported(c api.EngineCatalog) bool {
	return c.Efforts != nil || slices.ContainsFunc(c.Models, func(m api.EngineModel) bool { return m.Efforts != nil })
}

func EffortLevels(c api.EngineCatalog, modelID string) (levels []string, modelDefault string) {
	if modelID = strings.TrimSpace(modelID); modelID != "" {
		if i := slices.IndexFunc(c.Models, func(m api.EngineModel) bool { return m.ID == modelID }); i >= 0 {
			m := c.Models[i]
			if m.Efforts != nil {
				return m.Efforts, m.DefaultEffort
			}
			return c.Efforts, m.DefaultEffort
		}
	}
	return c.Efforts, ""
}

func ResolveEffort(src EffortSource) EffortView {
	value := strings.TrimSpace(src.Value)
	kept := value != "" || strings.TrimSpace(src.Saved) != ""
	if !src.Listed || !EffortSupported(src.Catalog) {
		if kept {
			return EffortView{Mode: EffortFree}
		}
		return EffortView{}
	}
	levels, modelDefault := EffortLevels(src.Catalog, src.Model)
	if len(levels) == 0 {
		return EffortView{Mode: EffortFree}
	}
	view := EffortView{Mode: EffortChoice, Levels: slices.Clone(levels), Default: modelDefault}
	if value != "" && !slices.Contains(levels, value) {
		view.Unsupported = value
	}
	return view
}
