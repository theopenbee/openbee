package uiblock

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testLabels = Labels{
	Reply: "Reply with:", Yes: "Yes", No: "No",
	Chart: "Chart", Steps: "Steps", Cards: "Cards", Swatches: "Colors",
	Metrics: "Metrics", Checklist: "Checklist", Form: "Form",
}

func ui(body string) string {
	return "```openbee-ui\n" + body + "\n```"
}

func TestSplitFindsTopLevelBlocks(t *testing.T) {
	content := "Intro\n" + ui(`{"type":"checklist","items":["a"]}`) + "\nOutro"
	segs := Split(content)
	require.Len(t, segs, 3)
	assert.Equal(t, "Intro\n", segs[0].Text)
	assert.True(t, segs[1].Block)
	assert.True(t, segs[1].Closed)
	assert.Equal(t, `{"type":"checklist","items":["a"]}`, segs[1].Code)
	assert.Equal(t, "Outro", segs[2].Text)
}

func TestSplitSkipsBlocksInsideOtherFences(t *testing.T) {
	content := "````markdown\n" + ui(`{}`) + "\n````\n"
	segs := Split(content)
	require.Len(t, segs, 1)
	assert.False(t, segs[0].Block)
}

func TestSplitTildeFenceAndUnclosed(t *testing.T) {
	segs := Split("~~~openbee-ui\n{}\n~~~\n```openbee-ui\n{\"a\":1}")
	require.Len(t, segs, 2)
	assert.True(t, segs[0].Closed)
	assert.False(t, segs[1].Closed)
	assert.Equal(t, `{"a":1}`, segs[1].Code)
}

func TestNormalizeAssignsIDsAndKeepsText(t *testing.T) {
	content := "Here\n" + ui(`{"type":"metrics","metrics":[{"label":"Users","value":42}]}`) +
		"\n" + ui(`{"type":"checklist","id":"x","items":["Passport",{"label":"Charger","checked":true}]}`) + "\nDone\n"
	out, err := Normalize(content)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "Here\n```openbee-ui\n"))
	assert.True(t, strings.HasSuffix(out, "\nDone\n"))
	segs := Split(out)
	require.Len(t, segs, 4)
	m, err := Parse(segs[1].Code)
	require.NoError(t, err)
	assert.Empty(t, m.ID)
	assert.Equal(t, FlexString("42"), m.Metrics[0].Value)
	assert.Equal(t, ToneNeutral, m.Metrics[0].Tone)
	c, err := Parse(segs[2].Code)
	require.NoError(t, err)
	assert.Equal(t, "b2", c.ID)
	assert.Equal(t, []Item{{Label: "Passport"}, {Label: "Charger", Checked: true}}, c.Items)
	again, err := Normalize(out)
	require.NoError(t, err)
	assert.Equal(t, out, again)
}

func TestNormalizeLeavesPlainContent(t *testing.T) {
	out, err := Normalize("just text")
	require.NoError(t, err)
	assert.Equal(t, "just text", out)
}

func TestNormalizeLengthensFenceAroundBackticks(t *testing.T) {
	out, err := Normalize(ui(`{"type":"steps","steps":[{"title":"Run","body":"` + "```sh\\nmake\\n```" + `"}]}`))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "````openbee-ui\n"))
	segs := Split(out)
	require.Len(t, segs, 1)
	b, err := Parse(segs[0].Code)
	require.NoError(t, err)
	assert.Equal(t, "```sh\nmake\n```", b.Steps[0].Body)
}

func TestNormalizeErrors(t *testing.T) {
	cases := map[string]string{
		ui(`{"type":"chart","chart":"bar","labels":["a","b"],"series":[{"values":[1]}]}`):            "series[0].values has 1 values for 2 labels",
		ui(`{"type":"chart","chart":"bar","labels":["a"],"series":[{"values":[1]},{"values":[2]}]}`): "use a line chart",
		ui(`{"type":"chart","chart":"pie","labels":["a"],"series":[{"values":[-1]}]}`):               "negative",
		ui(`{"type":"chart","chart":"area","labels":["a"],"series":[{"values":[1]}]}`):               `unknown chart "area"`,
		ui(`{"type":"table"}`): `unknown type "table"`,
		ui(`{"type":"cards","cards":[{"title":"A","url":"javascript:alert(1)"}]}`):                                 "must be an http or https URL",
		ui(`{"type":"swatches","colors":[{"hex":"blue"}]}`):                                                        "not a #RGB or #RRGGBB color",
		ui(`{"type":"form","fields":[{"name":"a","label":"A","input":"slider"}]}`):                                 "needs min and max",
		ui(`{"type":"form","fields":[{"name":"a","label":"A","input":"select","options":["x","y"],"value":"z"}]}`): "not one of the options",
		ui(`{"type":"form","fields":[{"name":"a","label":"A"},{"name":"a","label":"B"}]}`):                         "used twice",
		ui(`{"type":"checklist","items":["a"],"colour":"red"}`):                                                    `unknown field "colour"`,
		ui(`{"type":"checklist","items":["a"],"steps":[{"title":"x"}]}`):                                           "steps belongs to a steps block",
		"```openbee-ui\n{}": "not closed",
	}
	for content, want := range cases {
		_, err := Normalize(content)
		require.Error(t, err, content)
		assert.Contains(t, err.Error(), want, content)
	}
}

func TestNormalizeLimitsBlocks(t *testing.T) {
	block := ui(`{"type":"checklist","items":["a"]}`)
	_, err := Normalize(strings.Repeat(block+"\n", MaxBlocks+1))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at most 8")
}

func TestMarkdownFallback(t *testing.T) {
	content := "Summary\n" +
		ui(`{"type":"chart","chart":"line","title":"Sales","unit":"k","labels":["Jan","Feb"],"series":[{"name":"2025","values":[1,2.5]},{"name":"2026","values":[3,4]}]}`) + "\n" +
		ui(`{"type":"checklist","items":["Passport",{"label":"Charger","checked":true}]}`) + "\n" +
		ui(`{"type":"form","title":"Split","fields":[{"name":"total","label":"Total","input":"number","unit":"$"},{"name":"tip","label":"Tip","input":"select","options":["10%","15%"]},{"name":"veg","label":"Vegetarian","input":"toggle"}]}`) + "\n" +
		ui(`{"type":"swatches","colors":[{"name":"Sea","hex":"#2c67c5","note":"calm"}]}`)
	got := Markdown(content, testLabels)
	want := "Summary\n" +
		"**Sales**\n\n- Jan: 2025 1 k · 2026 3 k\n- Feb: 2025 2.5 k · 2026 4 k\n" +
		"- [ ] Passport\n- [x] Charger\n" +
		"**Split**\n\nReply with:\n- Total ($)\n- Tip: 10% / 15%\n- Vegetarian: Yes / No\n" +
		"- Sea `#2C67C5` calm"
	assert.Equal(t, want, got)
}

func TestMarkdownStepsAndCards(t *testing.T) {
	content := ui(`{"type":"steps","steps":[{"title":"Open","body":"Lift the lid\nGently"},{"title":"Close"}]}`) + "\n" +
		ui(`{"type":"cards","cards":[{"title":"Alcatraz","subtitle":"Island","tag":"Must see","body":"Ferry","url":"https://example.com"}]}`) + "\n" +
		ui(`{"type":"metrics","metrics":[{"label":"Revenue","value":"$12k","change":"+12%","tone":"positive"}]}`)
	got := Markdown(content, testLabels)
	want := "1. **Open**\n   Lift the lid\n   Gently\n2. **Close**\n" +
		"- **Alcatraz** · Island · Must see\n  Ferry\n  https://example.com\n" +
		"- Revenue: **$12k** (+12%)"
	assert.Equal(t, want, got)
}

func TestMarkdownKeepsBrokenBlocks(t *testing.T) {
	content := ui(`{"type":"nope"}`)
	assert.Equal(t, content, Markdown(content, testLabels))
}

func TestPreviewUsesTitleOrTypeName(t *testing.T) {
	content := "Look " + "\n" + ui(`{"type":"chart","chart":"pie","title":"Budget","labels":["a"],"series":[{"values":[1]}]}`) + "\n" +
		ui(`{"type":"checklist","items":["a"]}`)
	assert.Equal(t, "Look \nBudget\nChecklist", Preview(content, testLabels))
}

func TestFind(t *testing.T) {
	out, err := Normalize(ui(`{"type":"metrics","metrics":[{"label":"A","value":"1"}]}`) + "\n" + ui(`{"type":"form","fields":[{"name":"a","label":"A"}]}`))
	require.NoError(t, err)
	b, ok := Find(out, "b2")
	require.True(t, ok)
	assert.Equal(t, TypeForm, b.Type)
	_, ok = Find(out, "b1")
	assert.False(t, ok)
	_, ok = Find(out, "")
	assert.False(t, ok)
}

func TestValuesAndReply(t *testing.T) {
	b, err := Parse(`{"type":"form","id":"b1","title":"Split the bill","fields":[
		{"name":"total","label":"Total","input":"number","min":0,"unit":"$","required":true},
		{"name":"people","label":"People","input":"slider","min":1,"max":20},
		{"name":"tip","label":"Tip","input":"select","options":["10%","15%"]},
		{"name":"veg","label":"Vegetarian","input":"toggle"},
		{"name":"note","label":"Note"}]}`)
	require.NoError(t, err)
	values, err := Values(b, map[string]string{"total": " 120.50 ", "people": "4", "tip": "15%", "extra": "x"})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"total": "120.5", "people": "4", "tip": "15%", "veg": "false", "note": ""}, values)
	assert.Equal(t, "Split the bill\n- Total: 120.5 $\n- People: 4\n- Tip: 15%\n- Vegetarian: No", Reply(b, values, testLabels))

	for in, want := range map[string]map[string]string{
		"total is required":             {"total": ""},
		"total is out of range":         {"total": "-1"},
		"people is not a number":        {"total": "1", "people": "many"},
		"tip is not one of the options": {"total": "1", "tip": "50%"},
		"veg must be true or false":     {"total": "1", "veg": "yes"},
	} {
		_, err := Values(b, want)
		require.Error(t, err, in)
		assert.Equal(t, in, err.Error())
	}
}
