package l10n

import "github.com/theopenbee/openbee/desktop/locales"

func EffortLabel(level string) string {
	switch level {
	case "off", "none":
		return locales.WorkersFormEffortLevelsOff()
	case "minimal":
		return locales.WorkersFormEffortLevelsMinimal()
	case "low":
		return locales.WorkersFormEffortLevelsLow()
	case "medium":
		return locales.WorkersFormEffortLevelsMedium()
	case "high":
		return locales.WorkersFormEffortLevelsHigh()
	case "xhigh":
		return locales.WorkersFormEffortLevelsXhigh()
	case "max":
		return locales.WorkersFormEffortLevelsMax()
	}
	return level
}
