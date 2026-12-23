package uiblock

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"
)

var (
	ErrBlockNotFound = errors.New("block not found")
	ErrFormSubmitted = errors.New("form already submitted")
	ErrInvalidItem   = errors.New("invalid item index")
)

type InvalidValuesError struct{ Err error }

func (e InvalidValuesError) Error() string { return e.Err.Error() }
func (e InvalidValuesError) Unwrap() error { return e.Err }

type Part struct {
	Text  string `json:"text,omitempty"`
	Block *Block `json:"block,omitempty"`
	State *State `json:"state,omitempty"`
}

func Check(content string, state map[string]State, id string, item int, checked bool) (map[string]State, error) {
	b, ok := Find(content, id)
	if !ok || b.Type != TypeChecklist {
		return nil, ErrBlockNotFound
	}
	if item < 0 || item >= len(b.Items) {
		return nil, ErrInvalidItem
	}
	next := maps.Clone(state)
	if next == nil {
		next = map[string]State{}
	}
	marks := slices.Clone(next[id].Checked)
	if len(marks) != len(b.Items) {
		marks = make([]bool, len(b.Items))
		for i, it := range b.Items {
			marks[i] = it.Checked
		}
	}
	marks[item] = checked
	next[id] = State{Checked: marks}
	return next, nil
}

func Submit(content string, state map[string]State, id string, in map[string]string) (map[string]State, Block, map[string]string, error) {
	b, ok := Find(content, id)
	if !ok || b.Type != TypeForm {
		return nil, Block{}, nil, ErrBlockNotFound
	}
	if len(state[id].Values) > 0 {
		return nil, Block{}, nil, ErrFormSubmitted
	}
	values, err := Values(b, in)
	if err != nil {
		return nil, Block{}, nil, InvalidValuesError{err}
	}
	next := maps.Clone(state)
	if next == nil {
		next = map[string]State{}
	}
	next[id] = State{Values: values}
	return next, b, values, nil
}

func Unsubmit(state map[string]State, id string) map[string]State {
	next := maps.Clone(state)
	delete(next, id)
	return next
}

func SubmitText(b Block, values map[string]string, l Labels) string {
	return cmp.Or(Reply(b, values, l), b.Submit, l.Form)
}

func Parts(content string, state map[string]State, l Labels) []Part {
	var parts []Part
	text := func(s string) {
		if strings.TrimSpace(s) == "" {
			return
		}
		if n := len(parts); n > 0 && parts[n-1].Block == nil {
			parts[n-1].Text += "\n" + s
			return
		}
		parts = append(parts, Part{Text: s})
	}
	for _, s := range Split(content) {
		if !s.Block {
			text(strings.Trim(s.Text, "\r\n"))
			continue
		}
		b, err := Parse(s.Code)
		if err != nil {
			text(strings.TrimSuffix(Fence(s.Code), "\n"))
			continue
		}
		p := Part{Text: markdown(b, l), Block: &b}
		if st, ok := state[b.ID]; ok && b.ID != "" {
			p.State = &st
		}
		parts = append(parts, p)
	}
	return parts
}
