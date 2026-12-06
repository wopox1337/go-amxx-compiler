package ccruntime

import "math"

// Numeric conversions used by the ccgo translation.
func Float64FromFloat64(v float64) float64 { return float64(v) }
func Float64FromInt32(v int32) float64     { return float64(v) }
func Int16FromInt32(v int32) int16         { return int16(v) }
func Int32FromInt32(v int32) int32         { return int32(v) }
func Int32FromUint16(v uint16) int32       { return int32(v) }
func Int32FromUint32(v uint32) int32       { return int32(v) }
func Int32FromUint64(v uint64) int32       { return int32(v) }
func Int32FromUint8(v uint8) int32         { return int32(v) }
func Int64FromInt32(v int32) int64         { return int64(v) }
func Int64FromUint32(v uint32) int64       { return int64(v) }
func Int64FromUint64(v uint64) int64       { return int64(v) }
func Int8FromInt32(v int32) int8           { return int8(v) }
func Int8FromUint8(v uint8) int8           { return int8(v) }
func Uint16FromInt32(v int32) uint16       { return uint16(v) }
func Uint32FromInt32(v int32) uint32       { return uint32(v) }
func Uint32FromInt64(v int64) uint32       { return uint32(v) }
func Uint32FromInt8(v int8) uint32         { return uint32(v) }
func Uint32FromUint8(v uint8) uint32       { return uint32(v) }
func Uint64FromInt16(v int16) uint64       { return uint64(v) }
func Uint64FromInt32(v int32) uint64       { return uint64(v) }
func Uint64FromInt64(v int64) uint64       { return uint64(v) }
func Uint64FromUint64(v uint64) uint64     { return uint64(v) }
func Uint8FromInt32(v int32) uint8         { return uint8(v) }
func Uint8FromInt8(v int8) uint8           { return uint8(v) }
func UintptrFromInt32(v int32) uintptr     { return uintptr(v) }
func Bool(value bool) bool                 { return value }

func BoolInt32(value bool) int32 {
	if value {
		return 1
	}
	return 0
}

func BoolInt8(value bool) int8 { return int8(BoolInt32(value)) }

func Xpow(_ *TLS, x, y float64) float64 { return math.Pow(x, y) }

func Uint64FromUint32(v uint32) uint64 { return uint64(v) }

func Int32FromInt64(v int64) int32 { return int32(v) }
