// Package valuecheck uses Validate for active-path cycle/depth admission before
// encoding. It borrows reflection graphs, owns invocation-local traversal state
// and executes no custom codec callbacks. It is not an allocation/time quota or
// codec support check; no workers or shared traversal state are introduced.
package valuecheck

import (
	"errors"
	"reflect"
)

// MaxDepth is the maximum traversed application-value depth.
const MaxDepth = 1_000

// ErrCycle identifies a cyclic application value.
var ErrCycle = errors.New("cyclic value")

// ErrDepth identifies an application value that exceeds MaxDepth.
var ErrDepth = errors.New("value nesting limit exceeded")

// Validate rejects cycles and excessive nesting before a codec recursively
// traverses an application-owned value. Nil is accepted, unexported fields are
// skipped and shared acyclic references are allowed. Keep input stable; custom
// marshalers may traverse other data and remain caller-owned work.
func Validate(value any) error {
	return walk(reflect.ValueOf(value), make(map[identity]struct{}), 0)
}

type identity struct {
	kind    reflect.Kind
	typeOf  reflect.Type
	pointer uintptr
}

func walk(value reflect.Value, path map[identity]struct{}, depth int) error {
	if !value.IsValid() {
		return nil
	}
	if depth > MaxDepth {
		return ErrDepth
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil
		}
		return walk(value.Elem(), path, depth)
	}

	var current identity
	switch value.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice:
		if value.IsNil() {
			return nil
		}
		current = identity{kind: value.Kind(), typeOf: value.Type(), pointer: value.Pointer()}
		if current.pointer != 0 {
			if _, exists := path[current]; exists {
				return ErrCycle
			}
			path[current] = struct{}{}
			// Active-path ownership rejects cycles but permits the same acyclic
			// object in independent branches; a global visited set changes that policy.
			defer delete(path, current)
		}
	case reflect.Invalid, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan,
		reflect.Func, reflect.Interface, reflect.String, reflect.Struct, reflect.UnsafePointer:
		// Other values need no handling here.
	}

	switch value.Kind() {
	case reflect.Pointer:
		return walk(value.Elem(), path, depth+1)
	case reflect.Map:
		iterator := value.MapRange()
		for iterator.Next() {
			if err := walk(iterator.Key(), path, depth+1); err != nil {
				return err
			}
			if err := walk(iterator.Value(), path, depth+1); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for index := range value.Len() {
			if err := walk(value.Index(index), path, depth+1); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for index := range value.NumField() {
			if !value.Type().Field(index).IsExported() {
				continue
			}
			if err := walk(value.Field(index), path, depth+1); err != nil {
				return err
			}
		}
	case reflect.Invalid, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.Chan, reflect.Func,
		reflect.Interface, reflect.String, reflect.UnsafePointer:
		// Other values need no handling here.
	}
	return nil
}
