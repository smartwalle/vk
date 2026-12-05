package vk

import "errors"

// Rule 表示一条验证规则。
type Rule[T any] struct {
	value T
	check func(T) bool
	err   error
}

// NewRule 创建一条验证规则。
func NewRule[T any](value T, check func(T) bool) Rule[T] {
	return Rule[T]{
		value: value,
		check: check,
	}
}

// Error 设置验证失败时返回的错误。
func (r Rule[T]) Error(err error) Rule[T] {
	r.err = err
	return r
}

func (r Rule[T]) Message(msg string) Rule[T] {
	if msg != "" {
		r.err = errors.New(msg)
	}
	return r
}

// Validate 执行验证。
func (r Rule[T]) Validate() error {
	if r.check == nil || !r.check(r.value) {
		if r.err != nil {
			return r.err
		}
		return ErrInvalid
	}
	return nil
}
