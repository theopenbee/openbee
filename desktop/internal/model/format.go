package model

import (
	"math"
	"strconv"
	"strings"
	"time"
)

type Relative struct {
	Unit string
	N    int
}

func isZh(lang string) bool {
	return strings.HasPrefix(lang, "zh")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func ListTime(ts int64, now time.Time, lang string) (string, bool) {
	t := time.UnixMilli(ts).In(now.Location())
	if sameDay(t, now) {
		return t.Format("15:04"), false
	}
	if sameDay(t, now.AddDate(0, 0, -1)) {
		return "", true
	}
	if t.Year() == now.Year() {
		return t.Format("1/2"), false
	}
	if isZh(lang) {
		return t.Format("2006/1/2"), false
	}
	return t.Format("1/2/2006"), false
}

func MessageTime(ts int64, now time.Time, lang string) string {
	if ts == 0 {
		return ""
	}
	t := time.UnixMilli(ts).In(now.Location())
	switch {
	case sameDay(t, now):
		return t.Format("15:04")
	case isZh(lang):
		return t.Format("1月2日 15:04")
	}
	return t.Format("Jan 2, 15:04")
}

func RelativeTime(ts int64, now time.Time) Relative {
	if ts == 0 {
		return Relative{}
	}
	seconds := (now.UnixMilli() - ts) / 1000
	if seconds < 60 {
		return Relative{Unit: "now"}
	}
	minutes := seconds / 60
	if minutes < 60 {
		return Relative{Unit: "minutes", N: int(minutes)}
	}
	hours := minutes / 60
	if hours < 24 {
		return Relative{Unit: "hours", N: int(hours)}
	}
	return Relative{Unit: "days", N: int(hours / 24)}
}

var (
	compactUnitsEn = []string{"K", "M", "B", "T"}
	compactUnitsZh = []string{"万", "亿", "万亿"}
)

func CompactCount(n int64, lang string) string {
	step, units := int64(1000), compactUnitsEn
	if isZh(lang) {
		step, units = 10000, compactUnitsZh
	}
	if n < step {
		return strconv.FormatInt(n, 10)
	}
	unit := int64(1)
	for i, suffix := range units {
		unit *= step
		if tenths := (n*10 + unit/2) / unit; tenths < 100 {
			whole, frac := tenths/10, tenths%10
			if frac == 0 {
				return strconv.FormatInt(whole, 10) + suffix
			}
			return strconv.FormatInt(whole, 10) + "." + strconv.FormatInt(frac, 10) + suffix
		}
		if whole := (n + unit/2) / unit; whole < step || i == len(units)-1 {
			return strconv.FormatInt(whole, 10) + suffix
		}
	}
	return strconv.FormatInt(n, 10)
}

func GroupedCount(n int64) string {
	if n < 0 {
		return "-" + GroupedCount(-n)
	}
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

var byteUnits = []string{"B", "KB", "MB", "GB", "TB"}

func FormatBytes(n int64) string {
	value := float64(max(n, 0))
	unit := 0
	for value >= 1024 && unit < len(byteUnits)-1 {
		value /= 1024
		unit++
	}
	if unit == 0 || value >= 100 {
		return GroupedCount(int64(math.Round(value))) + " " + byteUnits[unit]
	}
	text := strconv.FormatFloat(math.Round(value*10)/10, 'f', -1, 64)
	return text + " " + byteUnits[unit]
}
