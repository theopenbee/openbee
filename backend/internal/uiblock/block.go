package uiblock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const Lang = "openbee-ui"

const (
	TypeChart     = "chart"
	TypeSteps     = "steps"
	TypeCards     = "cards"
	TypeSwatches  = "swatches"
	TypeMetrics   = "metrics"
	TypeChecklist = "checklist"
	TypeForm      = "form"
)

const (
	ChartBar  = "bar"
	ChartLine = "line"
	ChartPie  = "pie"
)

const (
	InputText   = "text"
	InputNumber = "number"
	InputSlider = "slider"
	InputSelect = "select"
	InputToggle = "toggle"
)

const (
	TonePositive = "positive"
	ToneNegative = "negative"
	ToneNeutral  = "neutral"
)

const (
	MaxBlocks      = 8
	maxTitle       = 120
	maxLabel       = 60
	maxShort       = 200
	maxBody        = 2000
	maxChartLabels = 60
	maxLineSeries  = 6
	maxSteps       = 20
	maxCards       = 12
	maxColors      = 24
	maxMetrics     = 8
	maxItems       = 50
	maxFields      = 10
	maxOptions     = 20
	maxText        = 1000
	maxSubmit      = 40
)

var (
	hexPattern   = regexp.MustCompile(`^#(?:[0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$`)
	fieldPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,31}$`)
)

type Block struct {
	Type    string   `json:"type"`
	ID      string   `json:"id,omitempty"`
	Title   string   `json:"title,omitempty"`
	Chart   string   `json:"chart,omitempty"`
	Unit    string   `json:"unit,omitempty"`
	Labels  []string `json:"labels,omitempty"`
	Series  []Series `json:"series,omitempty"`
	Steps   []Step   `json:"steps,omitempty"`
	Cards   []Card   `json:"cards,omitempty"`
	Colors  []Color  `json:"colors,omitempty"`
	Metrics []Metric `json:"metrics,omitempty"`
	Items   []Item   `json:"items,omitempty"`
	Fields  []Field  `json:"fields,omitempty"`
	Submit  string   `json:"submit,omitempty"`
}

type Series struct {
	Name   string    `json:"name,omitempty"`
	Values []float64 `json:"values"`
}

type Step struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Image string `json:"image,omitempty"`
}

type Card struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Body     string `json:"body,omitempty"`
	Image    string `json:"image,omitempty"`
	URL      string `json:"url,omitempty"`
	Tag      string `json:"tag,omitempty"`
}

type Color struct {
	Name string `json:"name,omitempty"`
	Hex  string `json:"hex"`
	Note string `json:"note,omitempty"`
}

type Metric struct {
	Label  string     `json:"label"`
	Value  FlexString `json:"value"`
	Change string     `json:"change,omitempty"`
	Tone   string     `json:"tone,omitempty"`
	Note   string     `json:"note,omitempty"`
}

type Item struct {
	Label   string `json:"label"`
	Checked bool   `json:"checked,omitempty"`
}

type Field struct {
	Name        string     `json:"name"`
	Label       string     `json:"label"`
	Input       string     `json:"input"`
	Placeholder string     `json:"placeholder,omitempty"`
	Options     []string   `json:"options,omitempty"`
	Min         *float64   `json:"min,omitempty"`
	Max         *float64   `json:"max,omitempty"`
	Step        *float64   `json:"step,omitempty"`
	Unit        string     `json:"unit,omitempty"`
	Value       FlexString `json:"value,omitempty"`
	Required    bool       `json:"required,omitempty"`
}

type FlexString string

func (f *FlexString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&n); err == nil {
		*f = FlexString(n.String())
		return nil
	}
	var b bool
	if err := json.Unmarshal(data, &b); err == nil {
		*f = FlexString(strconv.FormatBool(b))
		return nil
	}
	return errors.New("must be a string or a number")
}

func (it *Item) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*it = Item{Label: s}
		return nil
	}
	type plain Item
	var p plain
	if err := strictDecode(data, &p); err != nil {
		return err
	}
	*it = Item(p)
	return nil
}

func strictDecode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("unexpected data after the JSON object")
	}
	return nil
}

func Parse(code string) (Block, error) {
	var b Block
	if err := strictDecode([]byte(code), &b); err != nil {
		return Block{}, fmt.Errorf("invalid JSON: %w", err)
	}
	b.trim()
	if err := b.validate(); err != nil {
		return Block{}, err
	}
	return b, nil
}

func (b *Block) trim() {
	b.Type = strings.TrimSpace(b.Type)
	b.Title = strings.TrimSpace(b.Title)
	b.Chart = strings.TrimSpace(b.Chart)
	b.Submit = strings.TrimSpace(b.Submit)
	for i := range b.Fields {
		f := &b.Fields[i]
		f.Name = strings.TrimSpace(f.Name)
		f.Input = strings.TrimSpace(f.Input)
		if f.Input == "" {
			f.Input = InputText
		}
	}
	for i := range b.Metrics {
		if b.Metrics[i].Tone == "" {
			b.Metrics[i].Tone = ToneNeutral
		}
	}
}

func (b *Block) validate() error {
	if err := maxRunes("title", b.Title, maxTitle); err != nil {
		return err
	}
	if b.Type != TypeChart && (b.Chart != "" || b.Unit != "" || len(b.Labels) > 0 || len(b.Series) > 0) {
		return fmt.Errorf("chart, unit, labels and series belong to a chart")
	}
	if b.Type != TypeForm && (len(b.Fields) > 0 || b.Submit != "") {
		return fmt.Errorf("fields and submit belong to a form")
	}
	checks := map[string]bool{
		TypeSteps: len(b.Steps) > 0, TypeCards: len(b.Cards) > 0, TypeSwatches: len(b.Colors) > 0,
		TypeMetrics: len(b.Metrics) > 0, TypeChecklist: len(b.Items) > 0,
	}
	for t, set := range checks {
		if set && t != b.Type {
			return fmt.Errorf("%s belongs to a %s block", listField(t), t)
		}
	}
	switch b.Type {
	case TypeChart:
		return b.validateChart()
	case TypeSteps:
		return b.validateSteps()
	case TypeCards:
		return b.validateCards()
	case TypeSwatches:
		return b.validateSwatches()
	case TypeMetrics:
		return b.validateMetrics()
	case TypeChecklist:
		return b.validateChecklist()
	case TypeForm:
		return b.validateForm()
	case "":
		return errors.New("type is required")
	}
	return fmt.Errorf("unknown type %q: use chart, steps, cards, swatches, metrics, checklist or form", b.Type)
}

func listField(t string) string {
	switch t {
	case TypeSteps:
		return "steps"
	case TypeCards:
		return "cards"
	case TypeSwatches:
		return "colors"
	case TypeMetrics:
		return "metrics"
	}
	return "items"
}

func (b *Block) validateChart() error {
	switch b.Chart {
	case ChartBar, ChartLine, ChartPie:
	case "":
		return errors.New("chart is required: bar, line or pie")
	default:
		return fmt.Errorf("unknown chart %q: use bar, line or pie", b.Chart)
	}
	if err := maxRunes("unit", b.Unit, maxLabel); err != nil {
		return err
	}
	if err := count("labels", len(b.Labels), 1, maxChartLabels); err != nil {
		return err
	}
	for i, l := range b.Labels {
		if err := required(fmt.Sprintf("labels[%d]", i), l, maxLabel); err != nil {
			return err
		}
	}
	most := maxLineSeries
	if b.Chart != ChartLine {
		most = 1
	}
	if len(b.Series) > most {
		if b.Chart == ChartBar {
			return errors.New("a bar chart takes one series: use a line chart to compare several")
		}
		return fmt.Errorf("a %s chart takes at most %d series", b.Chart, most)
	}
	if err := count("series", len(b.Series), 1, most); err != nil {
		return err
	}
	for i, s := range b.Series {
		if err := maxRunes(fmt.Sprintf("series[%d].name", i), s.Name, maxLabel); err != nil {
			return err
		}
		if len(s.Values) != len(b.Labels) {
			return fmt.Errorf("series[%d].values has %d values for %d labels", i, len(s.Values), len(b.Labels))
		}
		sum := 0.0
		for j, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("series[%d].values[%d] is not a finite number", i, j)
			}
			if b.Chart == ChartPie && v < 0 {
				return fmt.Errorf("series[%d].values[%d] is negative: pie values must be zero or more", i, j)
			}
			sum += v
		}
		if b.Chart == ChartPie && sum <= 0 {
			return errors.New("pie values must add up to more than zero")
		}
	}
	return nil
}

func (b *Block) validateSteps() error {
	if err := count("steps", len(b.Steps), 1, maxSteps); err != nil {
		return err
	}
	for i, s := range b.Steps {
		p := fmt.Sprintf("steps[%d]", i)
		if err := required(p+".title", s.Title, maxTitle); err != nil {
			return err
		}
		if err := maxRunes(p+".body", s.Body, maxBody); err != nil {
			return err
		}
		if err := link(p+".image", s.Image); err != nil {
			return err
		}
	}
	return nil
}

func (b *Block) validateCards() error {
	if err := count("cards", len(b.Cards), 1, maxCards); err != nil {
		return err
	}
	for i, c := range b.Cards {
		p := fmt.Sprintf("cards[%d]", i)
		if err := required(p+".title", c.Title, maxTitle); err != nil {
			return err
		}
		for _, f := range []struct {
			name, value string
			most        int
		}{{"subtitle", c.Subtitle, maxShort}, {"body", c.Body, maxBody}, {"tag", c.Tag, maxLabel}} {
			if err := maxRunes(p+"."+f.name, f.value, f.most); err != nil {
				return err
			}
		}
		if err := link(p+".image", c.Image); err != nil {
			return err
		}
		if err := link(p+".url", c.URL); err != nil {
			return err
		}
	}
	return nil
}

func (b *Block) validateSwatches() error {
	if err := count("colors", len(b.Colors), 1, maxColors); err != nil {
		return err
	}
	for i, c := range b.Colors {
		p := fmt.Sprintf("colors[%d]", i)
		if !hexPattern.MatchString(c.Hex) {
			return fmt.Errorf("%s.hex %q is not a #RGB or #RRGGBB color", p, c.Hex)
		}
		if err := maxRunes(p+".name", c.Name, maxLabel); err != nil {
			return err
		}
		if err := maxRunes(p+".note", c.Note, maxShort); err != nil {
			return err
		}
	}
	return nil
}

func (b *Block) validateMetrics() error {
	if err := count("metrics", len(b.Metrics), 1, maxMetrics); err != nil {
		return err
	}
	for i, m := range b.Metrics {
		p := fmt.Sprintf("metrics[%d]", i)
		if err := required(p+".label", m.Label, maxLabel); err != nil {
			return err
		}
		if err := required(p+".value", string(m.Value), maxLabel); err != nil {
			return err
		}
		if err := maxRunes(p+".change", m.Change, maxLabel); err != nil {
			return err
		}
		if err := maxRunes(p+".note", m.Note, maxShort); err != nil {
			return err
		}
		switch m.Tone {
		case TonePositive, ToneNegative, ToneNeutral:
		default:
			return fmt.Errorf("%s.tone %q: use positive, negative or neutral", p, m.Tone)
		}
	}
	return nil
}

func (b *Block) validateChecklist() error {
	if err := count("items", len(b.Items), 1, maxItems); err != nil {
		return err
	}
	for i, it := range b.Items {
		if err := required(fmt.Sprintf("items[%d].label", i), it.Label, maxShort); err != nil {
			return err
		}
	}
	return nil
}

func (b *Block) validateForm() error {
	if err := count("fields", len(b.Fields), 1, maxFields); err != nil {
		return err
	}
	if err := maxRunes("submit", b.Submit, maxSubmit); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, f := range b.Fields {
		p := fmt.Sprintf("fields[%d]", i)
		if !fieldPattern.MatchString(f.Name) {
			return fmt.Errorf("%s.name %q must start with a letter and use only letters, digits and _ (at most 32)", p, f.Name)
		}
		if seen[f.Name] {
			return fmt.Errorf("%s.name %q is used twice", p, f.Name)
		}
		seen[f.Name] = true
		if err := required(p+".label", f.Label, maxLabel); err != nil {
			return err
		}
		if err := maxRunes(p+".placeholder", f.Placeholder, maxShort); err != nil {
			return err
		}
		if err := maxRunes(p+".unit", f.Unit, maxLabel); err != nil {
			return err
		}
		if err := f.validate(p); err != nil {
			return err
		}
	}
	return nil
}

func (f Field) validate(p string) error {
	if f.Input != InputSelect && len(f.Options) > 0 {
		return fmt.Errorf("%s.options belong to a select", p)
	}
	if f.Input != InputNumber && f.Input != InputSlider && (f.Min != nil || f.Max != nil || f.Step != nil) {
		return fmt.Errorf("%s: min, max and step belong to a number or a slider", p)
	}
	for _, n := range []*float64{f.Min, f.Max, f.Step} {
		if n != nil && (math.IsNaN(*n) || math.IsInf(*n, 0)) {
			return fmt.Errorf("%s: min, max and step must be finite numbers", p)
		}
	}
	if f.Step != nil && *f.Step <= 0 {
		return fmt.Errorf("%s.step must be more than zero", p)
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return fmt.Errorf("%s.min is more than max", p)
	}
	switch f.Input {
	case InputText:
		return maxRunes(p+".value", string(f.Value), maxText)
	case InputNumber:
		return f.checkNumber(p+".value", string(f.Value))
	case InputSlider:
		if f.Min == nil || f.Max == nil || *f.Min >= *f.Max {
			return fmt.Errorf("%s: a slider needs min and max, with min less than max", p)
		}
		return f.checkNumber(p+".value", string(f.Value))
	case InputSelect:
		if err := count(p+".options", len(f.Options), 2, maxOptions); err != nil {
			return err
		}
		seen := map[string]bool{}
		for j, o := range f.Options {
			if err := required(fmt.Sprintf("%s.options[%d]", p, j), o, maxLabel); err != nil {
				return err
			}
			if seen[o] {
				return fmt.Errorf("%s.options has %q twice", p, o)
			}
			seen[o] = true
		}
		if f.Value != "" && !seen[string(f.Value)] {
			return fmt.Errorf("%s.value %q is not one of the options", p, f.Value)
		}
	case InputToggle:
		if f.Value != "" && f.Value != "true" && f.Value != "false" {
			return fmt.Errorf("%s.value must be true or false", p)
		}
	default:
		return fmt.Errorf("%s.input %q: use text, number, slider, select or toggle", p, f.Input)
	}
	return nil
}

func (f Field) checkNumber(name, v string) error {
	if v == "" {
		return nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return fmt.Errorf("%s %q is not a number", name, v)
	}
	if f.Min != nil && n < *f.Min || f.Max != nil && n > *f.Max {
		return fmt.Errorf("%s %s is out of range", name, v)
	}
	return nil
}

func count(name string, n, least, most int) error {
	if n < least {
		if least == 1 {
			return fmt.Errorf("%s is required", name)
		}
		return fmt.Errorf("%s needs at least %d entries", name, least)
	}
	if n > most {
		return fmt.Errorf("%s has %d entries, at most %d are allowed", name, n, most)
	}
	return nil
}

func required(name, v string, most int) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("%s is required", name)
	}
	return maxRunes(name, v, most)
}

func maxRunes(name, v string, most int) error {
	if utf8.RuneCountInString(v) > most {
		return fmt.Errorf("%s is longer than %d characters", name, most)
	}
	return nil
}

func link(name, v string) error {
	if v == "" {
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s %q must be an http or https URL", name, v)
	}
	return nil
}

func (b Block) Interactive() bool {
	return b.Type == TypeChecklist || b.Type == TypeForm
}
