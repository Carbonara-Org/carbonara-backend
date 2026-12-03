package types

import "reflect"

func Default[T comparable](arg T, def T) T {
	var val = reflect.Indirect(reflect.ValueOf(arg))
	if val.IsZero() {
		return def
	}

	return arg
}
