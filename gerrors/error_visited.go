package gerrors

import "reflect"

// errVisited хранит набор уже посещённых узлов дерева ошибок.
// Использует два набора:
//  1. comparable error-значения (можно класть как ключи в map)
//  2. pointer-key для некоторых non-comparable значений (slice/map/ptr/chan/func/unsafe ptr)
//
// Комментарии на русском, а код — на английском (как ты любишь).
type errVisited struct {
	cmp map[error]struct{}
	ptr map[uintptr]struct{}
}

// newErrVisited creates a new visited-set with a small initial capacity.
func newErrVisited() errVisited {
	return errVisited{
		cmp: make(map[error]struct{}, 16),
		ptr: make(map[uintptr]struct{}, 16),
	}
}

// Seen marks err as visited and returns true if it was already visited before.
func (v *errVisited) Seen(err error) bool {
	if err == nil {
		return false
	}

	// If dynamic type is comparable, we can store the interface value itself.
	t := reflect.TypeOf(err)
	if t != nil && t.Comparable() {
		if _, ok := v.cmp[err]; ok {
			return true
		}
		v.cmp[err] = struct{}{}
		return false
	}

	// Otherwise try to build a stable pointer-like identity for kinds that support it.
	rv := reflect.ValueOf(err)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		p := rv.Pointer()

		// For nil pointers / empty slice/map Pointer() can be 0: skip cycle check.
		if p == 0 {
			return false
		}

		if _, ok := v.ptr[p]; ok {
			return true
		}
		v.ptr[p] = struct{}{}
		return false
	default:
		// For other non-comparable types there's no safe identity without unsafe hashing.
		return false
	}
}
