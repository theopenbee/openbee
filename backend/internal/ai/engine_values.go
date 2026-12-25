package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxModelLength  = 200
	MaxEffortLength = 64
)

var effortFlags = map[string]string{
	"claude": "--effort",
	"codex":  "--effort",
	"pi":     "--thinking",
}

func ValidateModel(value string) error {
	return validateEngineValue("model", value, MaxModelLength)
}

func ValidateEffort(value string) error {
	return validateEngineValue("effort", value, MaxEffortLength)
}

func validateEngineValue(field, value string, maxLength int) error {
	if utf8.RuneCountInString(value) > maxLength {
		return fmt.Errorf("%s is longer than %d characters", field, maxLength)
	}
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf(`%s must not start with "-"`, field)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%s must not contain whitespace or control characters", field)
		}
	}
	return nil
}

func CleanEngineValues(raw map[string]string) map[string]string {
	out := make(map[string]string, len(raw))
	for engine, value := range raw {
		if value = strings.TrimSpace(value); engine != "" && value != "" {
			out[engine] = value
		}
	}
	return out
}

func ParseEngineValuesJSON(value string) map[string]string {
	var raw map[string]string
	if value == "" || json.Unmarshal([]byte(value), &raw) != nil {
		return nil
	}
	return CleanEngineValues(raw)
}

func TakeFlagArg(raw, flag string) (value, rest string, ok bool) {
	tokens, err := splitCLIArgs(raw)
	if err != nil {
		return "", "", false
	}
	kept := make([]string, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		switch token := tokens[i]; {
		case token == flag && i+1 < len(tokens):
			value, ok = tokens[i+1], true
			i++
		case strings.HasPrefix(token, flag+"="):
			value, ok = strings.TrimPrefix(token, flag+"="), true
		default:
			kept = append(kept, token)
		}
	}
	if !ok || value == "" {
		return "", "", false
	}
	return value, JoinCLIArgs(kept), true
}

func MoveModelArgs(args, models map[string]string) bool {
	return moveFlagArgs(args, models, func(string) string { return "--model" }, ValidateModel)
}

func MoveEffortArgs(args, efforts map[string]string) bool {
	return moveFlagArgs(args, efforts, func(engine string) string { return effortFlags[engine] }, ValidateEffort)
}

func moveFlagArgs(args, values map[string]string, flagFor func(engine string) string, validate func(string) error) bool {
	moved := false
	for engine, raw := range args {
		flag := flagFor(engine)
		if flag == "" || strings.TrimSpace(values[engine]) != "" {
			continue
		}
		value, rest, ok := TakeFlagArg(raw, flag)
		if !ok || validate(value) != nil {
			continue
		}
		values[engine] = value
		if rest == "" {
			delete(args, engine)
		} else {
			args[engine] = rest
		}
		moved = true
	}
	return moved
}

func JoinCLIArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = quoteCLIArg(arg)
	}
	return strings.Join(quoted, " ")
}

func quoteCLIArg(arg string) string {
	plain := arg != "" && !strings.ContainsFunc(arg, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(`'"\`, r)
	})
	if plain {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}
