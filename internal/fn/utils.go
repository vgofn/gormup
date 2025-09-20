package fn

import (
	"database/sql/driver"
	"encoding/json"
	"reflect"

	"github.com/shockerli/cvt"
)

func ToString(v any) string {
	if dv, ok := v.(driver.Valuer); ok && dv != nil {
		if xv, err := dv.Value(); err == nil {
			v = xv
		}
	}

	if v == nil {
		return ""
	}
	rfv := reflect.ValueOf(v)
	if rfv.Kind() == reflect.Ptr && rfv.IsNil() {
		return ""
	}

	strVal, err := cvt.StringE(v)
	if err == nil {
		return strVal
	}

	byteVal, err := json.Marshal(v)
	if err == nil {
		return string(byteVal)
	}

	return ""
}

func GetModelType(v reflect.Value) reflect.Type {
	t := v.Type()
	for {
		switch t.Kind() {
		case reflect.Ptr, reflect.Slice, reflect.Array:
			t = t.Elem()
		default:
			return t
		}
	}
}

func IsValidEntityStruct(v reflect.Value) bool {
	if IsStruct(v.Type()) {
		return true
	}
	if !IsPointerOfStruct(v.Type()) {
		return false
	}
	return !v.IsZero() && !v.IsNil() && v.IsValid()
}

func IsArray(v reflect.Type) bool {
	return v.Kind() == reflect.Array ||
		v.Kind() == reflect.Slice
}

func IsPointerOfArray(v reflect.Type) bool {
	return v.Kind() == reflect.Ptr && IsArray(v.Elem())
}

func IsStruct(v reflect.Type) bool {
	return v.Kind() == reflect.Struct
}

func IsPointerOfStruct(v reflect.Type) bool {
	return v.Kind() == reflect.Ptr && IsStruct(v.Elem())
}

func Is2PointerOfStruct(v reflect.Type) bool {
	return v.Kind() == reflect.Ptr && IsPointerOfStruct(v.Elem())
}

func SetValue(target reflect.Value, values ...reflect.Value) {
	if target.Kind() == reflect.Interface {
		target = target.Elem()
	}

	if len(values) == 0 {
		return
	}

	if IsPointerOfArray(target.Type()) {
		newVal := reflect.MakeSlice(target.Elem().Type(), len(values), len(values))
		for i, v := range values {
			el := newVal.Index(i).Interface()
			SetValue(reflect.ValueOf(&el), v)
		}
		target.Elem().Set(newVal)
	} else {
		value := values[0]
		if value.Kind() == reflect.Interface {
			value = value.Elem()
		}

		if Is2PointerOfStruct(target.Type()) {
			if IsPointerOfStruct(value.Type()) {
				target.Elem().Set(value)
			} else if IsStruct(value.Type()) {
				p := reflect.New(target.Type().Elem())
				p.Elem().Set(value)
				target.Elem().Set(p)
			}
		} else if IsPointerOfStruct(target.Type()) {
			if target.IsNil() {
				target.Set(reflect.New(target.Type().Elem()))
			}
			if IsPointerOfStruct(value.Type()) {
				target.Elem().Set(value.Elem())
			} else if IsStruct(value.Type()) {
				target.Elem().Set(value)
			}
		}
	}
}
