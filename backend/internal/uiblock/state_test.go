package uiblock

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stateContent(t *testing.T) string {
	t.Helper()
	out, err := Normalize("Plan\n\n" + ui(`{"type":"checklist","title":"Pack","items":["Passport",{"label":"Charger","checked":true}]}`) +
		"\n" + ui(`{"type":"form","title":"Trip","fields":[{"name":"city","label":"City","required":true}]}`) + "\nThanks\n")
	require.NoError(t, err)
	return out
}

func TestCheckStartsFromItemDefaults(t *testing.T) {
	content := stateContent(t)
	state, err := Check(content, nil, "b1", 0, true)
	require.NoError(t, err)
	assert.Equal(t, map[string]State{"b1": {Checked: []bool{true, true}}}, state)

	state, err = Check(content, state, "b1", 1, false)
	require.NoError(t, err)
	assert.Equal(t, []bool{true, false}, state["b1"].Checked)

	_, err = Check(content, state, "b1", 2, true)
	assert.ErrorIs(t, err, ErrInvalidItem)
	_, err = Check(content, state, "b2", 0, true)
	assert.ErrorIs(t, err, ErrBlockNotFound)
}

func TestSubmitOnceWithValidValues(t *testing.T) {
	content := stateContent(t)
	_, _, _, err := Submit(content, nil, "b2", map[string]string{})
	var invalid InvalidValuesError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "city is required", err.Error())

	state, b, values, err := Submit(content, nil, "b2", map[string]string{"city": " Paris "})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"city": "Paris"}, values)
	assert.Equal(t, "Trip\n- City: Paris", SubmitText(b, values, testLabels))

	_, _, _, err = Submit(content, state, "b2", map[string]string{"city": "Rome"})
	assert.ErrorIs(t, err, ErrFormSubmitted)
	assert.Empty(t, Unsubmit(state, "b2"))
	_, _, _, err = Submit(content, nil, "b1", nil)
	assert.ErrorIs(t, err, ErrBlockNotFound)
}

func TestSubmitTextFallsBack(t *testing.T) {
	b := Block{Type: TypeForm, Submit: "Send"}
	assert.Equal(t, "Send", SubmitText(b, nil, testLabels))
	assert.Equal(t, "Form", SubmitText(Block{Type: TypeForm}, nil, testLabels))
}

func TestPartsSplitTextAndBlocks(t *testing.T) {
	content := stateContent(t)
	parts := Parts(content, map[string]State{"b1": {Checked: []bool{false, false}}}, testLabels)
	require.Len(t, parts, 4)
	assert.Equal(t, Part{Text: "Plan"}, parts[0])
	require.NotNil(t, parts[1].Block)
	assert.Equal(t, "b1", parts[1].Block.ID)
	assert.Equal(t, "**Pack**\n\n- [ ] Passport\n- [x] Charger", parts[1].Text)
	assert.Equal(t, &State{Checked: []bool{false, false}}, parts[1].State)
	require.NotNil(t, parts[2].Block)
	assert.Nil(t, parts[2].State)
	assert.Equal(t, Part{Text: "Thanks"}, parts[3])
}

func TestPartsKeepBrokenBlocksAsText(t *testing.T) {
	parts := Parts("Before\n"+ui(`{"type":"nope"}`)+"\nAfter", nil, testLabels)
	require.Len(t, parts, 1)
	assert.Equal(t, "Before\n"+ui(`{"type":"nope"}`)+"\nAfter", parts[0].Text)
	assert.Equal(t, []Part{{Text: "plain"}}, Parts("plain", nil, testLabels))
	assert.Empty(t, Parts("\n\n", nil, testLabels))
}

func TestFieldErrorsSpeakTheUsersLanguage(t *testing.T) {
	l := testLabels
	l.Required, l.OutOfRange, l.NotNumber, l.NotOption, l.TooLong = "fill %s", "%s outside %s", "%s needs a number", "%s not allowed", "%s over %d"
	b, err := Parse(`{"type":"form","id":"b1","fields":[
		{"name":"budget","label":"Budget","input":"number","min":100,"max":5000,"required":true},
		{"name":"low","label":"Low","input":"number","min":1},
		{"name":"room","label":"Room","input":"select","options":["A","C"]}]}`)
	require.NoError(t, err)
	for in, want := range map[string]map[string]string{
		"fill Budget":               {},
		"Budget outside 100 – 5000": {"budget": "12000"},
		"Budget needs a number":     {"budget": "lots"},
		"Low outside ≥ 1":           {"budget": "200", "low": "0"},
		"Room not allowed":          {"budget": "200", "room": "B"},
	} {
		_, err := Values(b, want)
		var fe FieldError
		require.ErrorAs(t, err, &fe, in)
		assert.Equal(t, in, fe.Text(l))
	}
	_, err = Values(b, map[string]string{"budget": "12000"})
	assert.Equal(t, "budget is out of range", err.Error())
}
