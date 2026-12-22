package kit

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

func Str[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case interface{ Get() string }:
		return x.Get
	}
	text := reflect.ValueOf(v).String()
	return func() string { return text }
}

func Flag[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case interface{ Get() bool }:
		return x.Get
	}
	on := reflect.ValueOf(v).Bool()
	return func() bool { return on }
}

func Static[V ui.StringValue](v V) (string, bool) {
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
		return rv.String(), true
	}
	return "", false
}

func isOn(fn func() bool) bool { return fn != nil && fn() }

func Not(fn func() bool) func() bool { return func() bool { return !isOn(fn) } }

func Either(fns ...func() bool) func() bool {
	return func() bool {
		for _, fn := range fns {
			if isOn(fn) {
				return true
			}
		}
		return false
	}
}

func List[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case interface{ Get() []T }:
		return x.Get
	}
	return func() []T { return nil }
}
