package vk

import (
	"errors"
)

// ErrInvalid 表示验证失败。
var ErrInvalid = errors.New("vk: validation failed")

// Validator 定义验证规则。
type Validator interface {
	Validate() error
}

// Run 按顺序执行所有验证规则，返回遇到的第一个错误。
func Run(validators ...Validator) error {
	return And(validators...).Validate()
}

// RunGuard 根据前置验证规则决定是否执行后续验证规则。
// condition 验证通过时，调用 fn 构造并执行后续验证规则；
// condition 验证失败时，跳过后续规则并返回 condition 的错误。
// condition 或 fn 为 nil 时，跳过对应规则。
func RunGuard(condition Validator, fn func() Validator) error {
	if condition != nil {
		if err := condition.Validate(); err != nil {
			return err
		}
	}

	if fn == nil {
		return nil
	}

	if validator := fn(); validator != nil {
		return validator.Validate()
	}

	return nil
}

// validFunc 是基于函数实现的验证规则。
type validFunc func() error

func (f validFunc) Validate() error {
	return f()
}

// If 根据条件决定是否执行验证规则。
// condition 为 true 时，按顺序执行 validators；
// condition 为 false 时，跳过所有规则并返回 nil。
// 执行过程中遇到第一个错误时立即返回。
func If(condition bool, validators ...Validator) Validator {
	return validFunc(func() error {
		if !condition {
			return nil
		}
		return Run(validators...)
	})
}

// When 根据条件决定是否构造并执行验证规则。
// condition 为 true 时，调用 fn 构造并执行验证规则；
// condition 为 false 时，跳过规则构造并返回 nil。
// fn 为 nil 或返回 nil 时，跳过验证并返回 nil。
func When(condition bool, fn func() Validator) Validator {
	return validFunc(func() error {
		if !condition || fn == nil {
			return nil
		}

		if validator := fn(); validator != nil {
			return validator.Validate()
		}

		return nil
	})
}

// And 将多个验证规则组合为一个验证规则，所有规则均验证通过时才算通过。
// 按顺序执行所有规则，遇到第一个错误时立即返回。
func And(validators ...Validator) Validator {
	return validFunc(func() error {
		for _, validator := range validators {
			if validator != nil {
				if err := validator.Validate(); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Or 将多个验证规则组合为一个验证规则，至少一个规则验证通过时才算通过。
// 按顺序执行所有规则，遇到第一个通过的规则时立即返回。
func Or(validators ...Validator) Validator {
	return validFunc(func() error {
		var err error
		for _, validator := range validators {
			if validator != nil {
				var vErr = validator.Validate()
				if vErr != nil && err == nil {
					err = vErr
				}
				if vErr == nil {
					return nil
				}
			}
		}
		return err
	})
}
