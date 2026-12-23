package uiblock

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Labels struct {
	Reply      string
	Yes        string
	No         string
	Chart      string
	Steps      string
	Cards      string
	Swatches   string
	Metrics    string
	Checklist  string
	Form       string
	Required   string
	OutOfRange string
	NotNumber  string
	NotOption  string
	TooLong    string
}

const (
	ProblemRequired   = "required"
	ProblemOutOfRange = "out_of_range"
	ProblemNotNumber  = "not_number"
	ProblemNotOption  = "not_option"
	ProblemTooLong    = "too_long"
)

type FieldError struct {
	Field   Field
	Problem string
	msg     string
}

func (e FieldError) Error() string { return e.msg }

func (e FieldError) Text(l Labels) string {
	switch e.Problem {
	case ProblemRequired:
		return fmt.Sprintf(l.Required, e.Field.Label)
	case ProblemOutOfRange:
		return fmt.Sprintf(l.OutOfRange, e.Field.Label, Range(e.Field))
	case ProblemNotNumber:
		return fmt.Sprintf(l.NotNumber, e.Field.Label)
	case ProblemTooLong:
		return fmt.Sprintf(l.TooLong, e.Field.Label, maxText)
	}
	return fmt.Sprintf(l.NotOption, e.Field.Label)
}

func Range(f Field) string {
	switch {
	case f.Min != nil && f.Max != nil:
		return Number(*f.Min) + " – " + Number(*f.Max)
	case f.Min != nil:
		return "≥ " + Number(*f.Min)
	case f.Max != nil:
		return "≤ " + Number(*f.Max)
	}
	return ""
}

type State struct {
	Checked []bool            `json:"checked,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
}

func Normalize(content string) (string, error) {
	segs := Split(content)
	n := 0
	for _, s := range segs {
		if s.Block {
			n++
		}
	}
	if n == 0 {
		return content, nil
	}
	if n > MaxBlocks {
		return "", fmt.Errorf("a message takes at most %d %s blocks, this one has %d", MaxBlocks, Lang, n)
	}
	var b strings.Builder
	index := 0
	for _, s := range segs {
		if !s.Block {
			b.WriteString(s.Text)
			continue
		}
		index++
		if !s.Closed {
			return "", fmt.Errorf("%s block %d is not closed with a fence", Lang, index)
		}
		block, err := Parse(s.Code)
		if err != nil {
			return "", fmt.Errorf("%s block %d: %w", Lang, index, err)
		}
		block.ID = ""
		if block.Interactive() {
			block.ID = "b" + strconv.Itoa(index)
		}
		code, err := json.MarshalIndent(block, "", "  ")
		if err != nil {
			return "", err
		}
		b.WriteString(Fence(string(code)))
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n") + trailingNewline(content), nil
}

func trailingNewline(content string) string {
	if strings.HasSuffix(content, "\n") {
		return "\n"
	}
	return ""
}

func Find(content, id string) (Block, bool) {
	if id == "" {
		return Block{}, false
	}
	for _, s := range Split(content) {
		if !s.Block {
			continue
		}
		b, err := Parse(s.Code)
		if err == nil && b.ID == id {
			return b, true
		}
	}
	return Block{}, false
}

func Markdown(content string, l Labels) string {
	return replace(content, func(b Block) string { return markdown(b, l) })
}

func Preview(content string, l Labels) string {
	return replace(content, func(b Block) string {
		if b.Title != "" {
			return b.Title
		}
		return l.name(b.Type)
	})
}

func replace(content string, render func(Block) string) string {
	if !Has(content) {
		return content
	}
	var out strings.Builder
	for _, s := range Split(content) {
		if !s.Block {
			out.WriteString(s.Text)
			continue
		}
		b, err := Parse(s.Code)
		if err != nil {
			out.WriteString(Fence(s.Code))
			out.WriteString("\n")
			continue
		}
		out.WriteString(render(b))
		out.WriteString("\n")
	}
	return strings.TrimSuffix(out.String(), "\n") + trailingNewline(content)
}

func (l Labels) name(t string) string {
	switch t {
	case TypeChart:
		return l.Chart
	case TypeSteps:
		return l.Steps
	case TypeCards:
		return l.Cards
	case TypeSwatches:
		return l.Swatches
	case TypeMetrics:
		return l.Metrics
	case TypeChecklist:
		return l.Checklist
	case TypeForm:
		return l.Form
	}
	return t
}

func Number(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func withUnit(v, unit string) string {
	if unit == "" {
		return v
	}
	return v + " " + unit
}

func markdown(b Block, l Labels) string {
	var lines []string
	if b.Title != "" {
		lines = append(lines, "**"+b.Title+"**", "")
	}
	switch b.Type {
	case TypeChart:
		for i, label := range b.Labels {
			if len(b.Series) == 1 {
				lines = append(lines, "- "+label+": "+withUnit(Number(b.Series[0].Values[i]), b.Unit))
				continue
			}
			parts := make([]string, 0, len(b.Series))
			for _, s := range b.Series {
				parts = append(parts, strings.TrimSpace(s.Name+" "+withUnit(Number(s.Values[i]), b.Unit)))
			}
			lines = append(lines, "- "+label+": "+strings.Join(parts, " · "))
		}
	case TypeSteps:
		for i, s := range b.Steps {
			lines = append(lines, fmt.Sprintf("%d. **%s**", i+1, s.Title))
			lines = append(lines, indented(s.Body, "   ")...)
		}
	case TypeCards:
		for _, c := range b.Cards {
			head := "- **" + c.Title + "**"
			if c.Subtitle != "" {
				head += " · " + c.Subtitle
			}
			if c.Tag != "" {
				head += " · " + c.Tag
			}
			lines = append(lines, head)
			lines = append(lines, indented(c.Body, "  ")...)
			if c.URL != "" {
				lines = append(lines, "  "+c.URL)
			}
		}
	case TypeSwatches:
		for _, c := range b.Colors {
			line := "- "
			if c.Name != "" {
				line += c.Name + " "
			}
			line += "`" + strings.ToUpper(c.Hex) + "`"
			if c.Note != "" {
				line += " " + c.Note
			}
			lines = append(lines, line)
		}
	case TypeMetrics:
		for _, m := range b.Metrics {
			line := "- " + m.Label + ": **" + string(m.Value) + "**"
			if m.Change != "" {
				line += " (" + m.Change + ")"
			}
			if m.Note != "" {
				line += " " + m.Note
			}
			lines = append(lines, line)
		}
	case TypeChecklist:
		for _, it := range b.Items {
			mark := "[ ]"
			if it.Checked {
				mark = "[x]"
			}
			lines = append(lines, "- "+mark+" "+it.Label)
		}
	case TypeForm:
		lines = append(lines, l.Reply)
		for _, f := range b.Fields {
			line := "- " + f.Label
			if f.Input == InputSelect {
				line += ": " + strings.Join(f.Options, " / ")
			} else if f.Input == InputToggle {
				line += ": " + l.Yes + " / " + l.No
			} else if f.Unit != "" {
				line += " (" + f.Unit + ")"
			}
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func indented(body, prefix string) []string {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	parts := strings.Split(body, "\n")
	for i, p := range parts {
		if strings.TrimSpace(p) == "" {
			parts[i] = ""
			continue
		}
		parts[i] = prefix + p
	}
	return parts
}

func Values(b Block, in map[string]string) (map[string]string, error) {
	if b.Type != TypeForm {
		return nil, errors.New("not a form")
	}
	out := make(map[string]string, len(b.Fields))
	for _, f := range b.Fields {
		v := strings.TrimSpace(in[f.Name])
		fail := func(problem, format string, args ...any) error {
			return FieldError{Field: f, Problem: problem, msg: fmt.Sprintf(format, append([]any{f.Name}, args...)...)}
		}
		switch f.Input {
		case InputToggle:
			if v == "" {
				v = "false"
			}
			if v != "true" && v != "false" {
				return nil, fail(ProblemNotOption, "%s must be true or false")
			}
		case InputNumber, InputSlider:
			if v == "" {
				break
			}
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
				return nil, fail(ProblemNotNumber, "%s is not a number")
			}
			if f.Min != nil && n < *f.Min || f.Max != nil && n > *f.Max {
				return nil, fail(ProblemOutOfRange, "%s is out of range")
			}
			v = Number(n)
		case InputSelect:
			if v != "" && !slices.Contains(f.Options, v) {
				return nil, fail(ProblemNotOption, "%s is not one of the options")
			}
		default:
			if utf8.RuneCountInString(v) > maxText {
				return nil, fail(ProblemTooLong, "%s is longer than %d characters", maxText)
			}
		}
		if v == "" && f.Required {
			return nil, fail(ProblemRequired, "%s is required")
		}
		out[f.Name] = v
	}
	return out, nil
}

func Reply(b Block, values map[string]string, l Labels) string {
	var lines []string
	if b.Title != "" {
		lines = append(lines, b.Title)
	}
	for _, f := range b.Fields {
		v := values[f.Name]
		if f.Input == InputToggle {
			v = l.No
			if values[f.Name] == "true" {
				v = l.Yes
			}
		}
		if v == "" {
			continue
		}
		if f.Input == InputNumber || f.Input == InputSlider {
			v = withUnit(v, f.Unit)
		}
		lines = append(lines, "- "+f.Label+": "+v)
	}
	return strings.Join(lines, "\n")
}
