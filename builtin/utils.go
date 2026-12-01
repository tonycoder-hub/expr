package builtin

import (
	"fmt"
	"reflect"
	"time"

	"github.com/expr-lang/expr/internal/deref"
	"github.com/expr-lang/expr/vm/runtime"
)

var (
	anyType      = reflect.TypeOf(new(any)).Elem()
	integerType  = reflect.TypeOf(0)
	floatType    = reflect.TypeOf(float64(0))
	arrayType    = reflect.TypeOf([]any{})
	mapType      = reflect.TypeOf(map[any]any{})
	timeType     = reflect.TypeOf(new(time.Time)).Elem()
	locationType = reflect.TypeOf(new(time.Location))
)

func kind(t reflect.Type) reflect.Kind {
	if t == nil {
		return reflect.Invalid
	}
	t = deref.Type(t)
	return t.Kind()
}

func types(types ...any) []reflect.Type {
	ts := make([]reflect.Type, len(types))
	for i, t := range types {
		t := reflect.TypeOf(t)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if t.Kind() != reflect.Func {
			panic("not a function")
		}
		ts[i] = t
	}
	return ts
}

func toInt(val any) (int, error) {
	switch v := val.(type) {
	case int:
		return v, nil
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case uint:
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("cannot use %T as argument (type int)", val)
	}
}

func bitFunc(name string, fn func(x, y int) (any, error)) *Function {
	return &Function{
		Name: name,
		Func: func(args ...any) (any, error) {
			if len(args) != 2 {
				return nil, fmt.Errorf("invalid number of arguments for %s (expected 2, got %d)", name, len(args))
			}
			x, err := toInt(args[0])
			if err != nil {
				return nil, fmt.Errorf("%v to call %s", err, name)
			}
			y, err := toInt(args[1])
			if err != nil {
				return nil, fmt.Errorf("%v to call %s", err, name)
			}
			return fn(x, y)
		},
		Types: types(new(func(int, int) int)),
	}
}

func containsEqual(values []any, value any) bool {
	for _, v := range values {
		if runtime.Equal(value, v) {
			return true
		}
	}
	return false
}

// uniqIndex finds values equal under runtime.Equal without a linear scan for
// strings and numbers. Strings only equal strings. Signed integers equal each
// other as int64 and unsigned integers as uint64; mixed signedness compares
// as int. Integers are also keyed as float64 so they match floats. Everything
// else falls back to a scan.
type uniqIndex struct {
	strings     map[string]struct{}
	signed      map[int64]struct{}
	unsigned    map[uint64]struct{}
	signedInt   map[int]struct{}
	unsignedInt map[int]struct{}
	intFloats   map[float64]struct{}
	floats      map[float64]struct{}
	other       []any
}

func newUniqIndex(values []any) *uniqIndex {
	u := &uniqIndex{
		strings:     map[string]struct{}{},
		signed:      map[int64]struct{}{},
		unsigned:    map[uint64]struct{}{},
		signedInt:   map[int]struct{}{},
		unsignedInt: map[int]struct{}{},
		intFloats:   map[float64]struct{}{},
		floats:      map[float64]struct{}{},
	}
	for _, v := range values {
		u.add(v)
	}
	return u
}

func (u *uniqIndex) has(value any) bool {
	if s, ok := value.(string); ok {
		_, found := u.strings[s]
		return found
	}
	if k, ok := numberKey(value); ok {
		if k.signed {
			if _, found := u.signed[k.s]; found {
				return true
			}
			if _, found := u.unsignedInt[k.trunc]; found {
				return true
			}
		} else {
			if _, found := u.unsigned[k.u]; found {
				return true
			}
			if _, found := u.signedInt[k.trunc]; found {
				return true
			}
		}
		_, found := u.floats[k.float]
		return found
	}
	if f, ok := floatKey(value); ok {
		_, found := u.floats[f]
		if !found {
			_, found = u.intFloats[f]
		}
		return found
	}
	return containsEqual(u.other, value)
}

func (u *uniqIndex) add(value any) {
	if s, ok := value.(string); ok {
		u.strings[s] = struct{}{}
		return
	}
	if k, ok := numberKey(value); ok {
		u.intFloats[k.float] = struct{}{}
		if k.signed {
			u.signed[k.s] = struct{}{}
			u.signedInt[k.trunc] = struct{}{}
			return
		}
		u.unsigned[k.u] = struct{}{}
		u.unsignedInt[k.trunc] = struct{}{}
		return
	}
	if f, ok := floatKey(value); ok {
		u.floats[f] = struct{}{}
		return
	}
	u.other = append(u.other, value)
}

// integerKey mirrors the conversions runtime.Equal applies to integers.
type integerKey struct {
	signed bool
	s      int64
	u      uint64
	trunc  int
	float  float64
}

func numberKey(value any) (integerKey, bool) {
	switch x := value.(type) {
	case int:
		return integerKey{signed: true, s: int64(x), trunc: int(x), float: float64(x)}, true
	case int8:
		return integerKey{signed: true, s: int64(x), trunc: int(x), float: float64(x)}, true
	case int16:
		return integerKey{signed: true, s: int64(x), trunc: int(x), float: float64(x)}, true
	case int32:
		return integerKey{signed: true, s: int64(x), trunc: int(x), float: float64(x)}, true
	case int64:
		return integerKey{signed: true, s: x, trunc: int(x), float: float64(x)}, true
	case uint:
		return integerKey{signed: false, u: uint64(x), trunc: int(x), float: float64(x)}, true
	case uint8:
		return integerKey{signed: false, u: uint64(x), trunc: int(x), float: float64(x)}, true
	case uint16:
		return integerKey{signed: false, u: uint64(x), trunc: int(x), float: float64(x)}, true
	case uint32:
		return integerKey{signed: false, u: uint64(x), trunc: int(x), float: float64(x)}, true
	case uint64:
		return integerKey{signed: false, u: x, trunc: int(x), float: float64(x)}, true
	}
	return integerKey{}, false
}

func floatKey(value any) (float64, bool) {
	switch x := value.(type) {
	case float32:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}
