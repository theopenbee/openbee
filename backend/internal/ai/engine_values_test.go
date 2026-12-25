package ai

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTakeFlagArg(t *testing.T) {
	cases := []struct {
		raw, flag, value, rest string
		ok                     bool
	}{
		{"--model opus", "--model", "opus", "", true},
		{"--effort high --model opus --verbose", "--model", "opus", "--effort high --verbose", true},
		{"--model=deepseek/deepseek-flash", "--model", "deepseek/deepseek-flash", "", true},
		{"--model a --model=b", "--model", "b", "", true},
		{`--model "opus" --append-system-prompt "be brief" --name 'it'"'"'s'`, "--model", "opus", `--append-system-prompt 'be brief' --name 'it'\''s'`, true},
		{"-m o3", "--model", "", "", false},
		{"--model", "--model", "", "", false},
		{"--model=", "--model", "", "", false},
		{"--models opus", "--model", "", "", false},
		{`--model "opus`, "--model", "", "", false},
		{"", "--model", "", "", false},
		{"--effort high --verbose", "--effort", "high", "--verbose", true},
		{"--verbose --effort=max", "--effort", "max", "--verbose", true},
		{"--thinking xhigh", "--thinking", "xhigh", "", true},
		{"--efforts high", "--effort", "", "", false},
	}
	for _, tc := range cases {
		value, rest, ok := TakeFlagArg(tc.raw, tc.flag)
		assert.Equal(t, tc.ok, ok, tc.raw)
		assert.Equal(t, tc.value, value, tc.raw)
		assert.Equal(t, tc.rest, rest, tc.raw)
	}
}

func TestJoinCLIArgsRoundTrips(t *testing.T) {
	args := []string{"--x", "", "two words", `quo"te`, "it's", `back\slash`, "tab\there", "多字节"}
	parsed, err := splitCLIArgs(JoinCLIArgs(args))
	require.NoError(t, err)
	assert.Equal(t, args, parsed)
}

func TestMoveModelArgs(t *testing.T) {
	args := map[string]string{
		"claude":   "--model opus",
		"pi":       "--model deepseek/deepseek-flash --thinking high",
		"codex":    "--model o3",
		"opencode": "--model " + strings.Repeat("m", MaxModelLength+1),
		"gemini":   "--sandbox",
	}
	models := map[string]string{"codex": "o4-mini", "gemini": ""}

	assert.True(t, MoveModelArgs(args, models))
	assert.Equal(t, map[string]string{
		"pi":       "--thinking high",
		"codex":    "--model o3",
		"opencode": "--model " + strings.Repeat("m", MaxModelLength+1),
		"gemini":   "--sandbox",
	}, args)
	assert.Equal(t, map[string]string{"claude": "opus", "pi": "deepseek/deepseek-flash", "codex": "o4-mini", "gemini": ""}, models)

	assert.False(t, MoveModelArgs(map[string]string{"pi": "--thinking high"}, map[string]string{}))
}

func TestMoveEffortArgs(t *testing.T) {
	args := map[string]string{
		"claude":   "--effort high --verbose",
		"codex":    "--effort=low",
		"pi":       "--thinking xhigh",
		"opencode": "--effort high",
		"gemini":   "--thinking high",
	}
	efforts := map[string]string{}

	assert.True(t, MoveEffortArgs(args, efforts))
	assert.Equal(t, map[string]string{
		"claude":   "--verbose",
		"opencode": "--effort high",
		"gemini":   "--thinking high",
	}, args)
	assert.Equal(t, map[string]string{"claude": "high", "codex": "low", "pi": "xhigh"}, efforts)

	args = map[string]string{
		"claude": "--effort max",
		"codex":  "--effort " + strings.Repeat("e", MaxEffortLength+1),
		"pi":     "--effort high",
	}
	efforts = map[string]string{"claude": "low", "pi": ""}
	assert.False(t, MoveEffortArgs(args, efforts))
	assert.Equal(t, map[string]string{
		"claude": "--effort max",
		"codex":  "--effort " + strings.Repeat("e", MaxEffortLength+1),
		"pi":     "--effort high",
	}, args)
	assert.Equal(t, map[string]string{"claude": "low", "pi": ""}, efforts)
}

func TestValidateEffort(t *testing.T) {
	for _, ok := range []string{"", "high", "xhigh", "medium-2", strings.Repeat("思", MaxEffortLength)} {
		assert.NoError(t, ValidateEffort(ok), ok)
	}
	cases := map[string]string{
		"-high":                                "must not start with \"-\"",
		"very high":                            "whitespace or control characters",
		"hi\x00gh":                             "whitespace or control characters",
		strings.Repeat("e", MaxEffortLength+1): "effort is longer than 64 characters",
	}
	for value, want := range cases {
		err := ValidateEffort(value)
		require.Error(t, err, value)
		assert.Contains(t, err.Error(), want, value)
		assert.True(t, strings.HasPrefix(err.Error(), "effort "), err.Error())
	}
}

func TestParseEngineValuesJSON(t *testing.T) {
	assert.Equal(t, map[string]string{"pi": "x"}, ParseEngineValuesJSON(`{"pi":" x ","claude":"","":"y"}`))
	assert.Nil(t, ParseEngineValuesJSON(""))
	assert.Nil(t, ParseEngineValuesJSON("{"))
}

func TestModelListJSON(t *testing.T) {
	cases := []struct {
		list ModelList
		want string
	}{
		{ModelList{Models: []ModelInfo{}}, `{"models":[]}`},
		{ModelList{Models: []ModelInfo{}, Efforts: []string{}}, `{"models":[],"efforts":[]}`},
		{
			ModelList{Models: []ModelInfo{{ID: "a", Efforts: []string{"low"}, DefaultEffort: "low"}, {ID: "b"}}, Efforts: []string{"low", "high"}},
			`{"models":[{"id":"a","efforts":["low"],"default_effort":"low"},{"id":"b"}],"efforts":["low","high"]}`,
		},
	}
	for _, tc := range cases {
		b, err := json.Marshal(tc.list)
		require.NoError(t, err)
		assert.JSONEq(t, tc.want, string(b))
	}
}
