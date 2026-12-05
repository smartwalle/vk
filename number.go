package vk

import "math"

// Integer 定义整数类型约束。
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Float 定义浮点数类型约束。
type Float interface {
	~float32 | ~float64
}

// Number 定义数值类型约束。
type Number interface {
	Integer | Float
}

// Min 验证数值是否不小于指定值。
func Min[T Number](value, min T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v >= min
	})
}

// Max 验证数值是否不大于指定值。
func Max[T Number](value, max T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v <= max
	})
}

// GreaterThan 验证数值是否大于指定值。
func GreaterThan[T Number](value, target T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v > target
	})
}

// LessThan 验证数值是否小于指定值。
func LessThan[T Number](value, target T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v < target
	})
}

// Range 验证数值是否处于指定范围内，包含最小值和最大值。
func Range[T Number](value, min, max T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v >= min && v <= max
	})
}

// Finite 验证浮点数是否为有限数值。
func Finite[T Float](value T) Rule[T] {
	return NewRule(value, func(v T) bool {
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	})
}
