package cacheit

import (
	"fmt"

	"github.com/spf13/cast"
)

type numberKind int

const (
	notNumber numberKind = iota
	signedNumber
	unsignedNumber
	floatNumber
)

func classifyNumber(v any) numberKind {
	switch v.(type) {
	case int, int8, int16, int32, int64:
		return signedNumber
	case uint, uint8, uint16, uint32, uint64:
		return unsignedNumber
	case float32, float64:
		return floatNumber
	default:
		return notNumber
	}
}

func isNumeric(v any) bool {
	return classifyNumber(v) != notNumber
}

func numericCacheValue[V any](value V) (any, error) {
	switch classifyNumber(value) {
	case signedNumber:
		return mustInt64(value), nil
	case unsignedNumber:
		return mustUint64(value), nil
	case floatNumber:
		return mustFloat64(value), nil
	default:
		return nil, fmt.Errorf("the value for %v is not a number", value)
	}
}

func mustInt64(v any) int64 {
	return cast.ToInt64(v)
}

func mustUint64(v any) uint64 {
	return cast.ToUint64(v)
}

func mustFloat64(v any) float64 {
	return cast.ToFloat64(v)
}

func convertCachedValue[V any](value any) (V, bool, error) {
	if result, ok := value.(V); ok {
		return result, true, nil
	}

	var zero V
	if classifyNumber(zero) == notNumber || classifyNumber(value) == notNumber {
		return zero, false, nil
	}

	result, err := toAnyE[V](value)
	return result, true, err
}
