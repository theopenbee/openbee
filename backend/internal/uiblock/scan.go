package uiblock

import (
	"strings"
)

type Segment struct {
	Text   string
	Code   string
	Block  bool
	Closed bool
}

type fence struct {
	char   byte
	length int
	ui     bool
	start  int
	body   int
}

func Has(content string) bool {
	return strings.Contains(content, Lang)
}

func Split(content string) []Segment {
	if !Has(content) {
		return []Segment{{Text: content}}
	}
	var segs []Segment
	textStart := 0
	var open *fence
	pos := 0
	for pos < len(content) {
		end := strings.IndexByte(content[pos:], '\n')
		next := len(content)
		if end >= 0 {
			next = pos + end + 1
		}
		line := strings.TrimRight(content[pos:next], "\r\n")
		switch {
		case open == nil:
			if f, ok := opening(line); ok {
				f.start, f.body = pos, next
				open = &f
			}
		case closing(line, *open):
			if open.ui {
				if open.start > textStart {
					segs = append(segs, Segment{Text: content[textStart:open.start]})
				}
				segs = append(segs, Segment{Code: trimNewline(content[open.body:pos]), Block: true, Closed: true})
				textStart = next
			}
			open = nil
		}
		pos = next
	}
	if open != nil && open.ui {
		if open.start > textStart {
			segs = append(segs, Segment{Text: content[textStart:open.start]})
		}
		segs = append(segs, Segment{Code: trimNewline(content[open.body:]), Block: true})
		textStart = len(content)
	}
	if textStart < len(content) {
		segs = append(segs, Segment{Text: content[textStart:]})
	}
	return segs
}

func trimNewline(s string) string {
	return strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r")
}

func indent(line string) (int, bool) {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n, n <= 3
}

func opening(line string) (fence, bool) {
	n, ok := indent(line)
	if !ok {
		return fence{}, false
	}
	s := line[n:]
	if len(s) < 3 || s[0] != '`' && s[0] != '~' {
		return fence{}, false
	}
	m := 0
	for m < len(s) && s[m] == s[0] {
		m++
	}
	if m < 3 {
		return fence{}, false
	}
	info := strings.TrimSpace(s[m:])
	if s[0] == '`' && strings.Contains(info, "`") {
		return fence{}, false
	}
	word, _, _ := strings.Cut(info, " ")
	return fence{char: s[0], length: m, ui: word == Lang}, true
}

func closing(line string, f fence) bool {
	n, ok := indent(line)
	if !ok {
		return false
	}
	s := line[n:]
	m := 0
	for m < len(s) && s[m] == f.char {
		m++
	}
	return m >= f.length && strings.TrimSpace(s[m:]) == ""
}

func Fence(code string) string {
	longest, run := 0, 0
	for i := 0; i < len(code); i++ {
		if code[i] == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	marker := strings.Repeat("`", max(3, longest+1))
	return marker + Lang + "\n" + code + "\n" + marker
}
