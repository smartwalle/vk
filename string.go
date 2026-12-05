package vk

import (
	"strings"
	"unicode/utf8"
)

// MinLength 验证字符串长度是否不小于指定长度。
func MinLength(value string, n int) Rule[string] {
	return NewRule(value, func(v string) bool {
		return utf8.RuneCountInString(v) >= n
	})
}

// MaxLength 验证字符串长度是否不大于指定长度。
func MaxLength(value string, n int) Rule[string] {
	return NewRule(value, func(v string) bool {
		return utf8.RuneCountInString(v) <= n
	})
}

// Length 验证字符串长度是否等于指定长度。
func Length(value string, n int) Rule[string] {
	return NewRule(value, func(v string) bool {
		return utf8.RuneCountInString(v) == n
	})
}

// LengthRange 验证字符串长度是否在指定范围内，包含最小值和最大值。
func LengthRange(value string, min, max int) Rule[string] {
	return NewRule(value, func(v string) bool {
		length := utf8.RuneCountInString(v)
		return length >= min && length <= max
	})
}

// Contains 验证字符串是否包含指定子串。
func Contains(value, substr string) Rule[string] {
	return NewRule(value, func(v string) bool {
		return strings.Contains(v, substr)
	})
}

// HasPrefix 验证字符串是否具有指定前缀。
func HasPrefix(value, prefix string) Rule[string] {
	return NewRule(value, func(v string) bool {
		return strings.HasPrefix(v, prefix)
	})
}

// HasSuffix 验证字符串是否具有指定后缀。
func HasSuffix(value, suffix string) Rule[string] {
	return NewRule(value, func(v string) bool {
		return strings.HasSuffix(v, suffix)
	})
}
