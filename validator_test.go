package vk_test

import (
	"errors"
	"testing"

	"github.com/smartwalle/vk"
)

func checkRule(t *testing.T, rule vk.Validator, wantValid bool) {
	t.Helper()

	err := rule.Validate()

	if wantValid && err != nil {
		t.Fatalf("期望验证通过，实际返回错误：%v", err)
	}

	if !wantValid && err == nil {
		t.Fatal("期望验证失败，实际验证通过")
	}
}

func TestRuleError(t *testing.T) {
	customErr := errors.New("自定义错误")

	rule := vk.Equal(1, 2).Error(customErr)

	if err := rule.Validate(); !errors.Is(err, customErr) {
		t.Fatalf("期望返回自定义错误 %v，实际返回 %v", customErr, err)
	}
}

func TestRuleDefaultError(t *testing.T) {
	err := vk.Equal(1, 2).Validate()

	if !errors.Is(err, vk.ErrInvalid) {
		t.Fatalf("期望返回 ErrInvalid，实际返回 %v", err)
	}
}

func TestAll(t *testing.T) {
	t.Run("全部通过", func(t *testing.T) {
		err := vk.Run(
			vk.Equal(1, 1),
			vk.Min(10, 5),
			vk.Length("你好", 2),
		)

		if err != nil {
			t.Fatalf("期望验证通过，实际返回错误：%v", err)
		}
	})

	t.Run("存在失败规则", func(t *testing.T) {
		customErr := errors.New("验证失败")

		err := vk.Run(
			vk.Equal(1, 1),
			vk.Equal(1, 2).Error(customErr),
			vk.Equal(2, 2),
		)

		if !errors.Is(err, customErr) {
			t.Fatalf("期望返回第一个失败规则的错误 %v，实际返回 %v", customErr, err)
		}
	})

	t.Run("没有规则", func(t *testing.T) {
		if err := vk.Run(); err != nil {
			t.Fatalf("期望验证通过，实际返回错误：%v", err)
		}
	})
}

type whenTestValidator struct {
	err   error
	calls int
}

func (v *whenTestValidator) Validate() error {
	v.calls++
	return v.err
}

func TestWhen(t *testing.T) {
	t.Run("条件不成立时跳过规则构造", func(t *testing.T) {
		called := false

		validator := vk.When(false, func() vk.Validator {
			called = true
			return &whenTestValidator{}
		})

		if called {
			t.Fatal("构造 When 时不应调用 fn")
		}

		if err := validator.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}

		if called {
			t.Fatal("条件不成立时不应调用 fn")
		}
	})

	t.Run("条件成立时延迟构造并执行规则", func(t *testing.T) {
		wantErr := errors.New("验证失败")
		var rule *whenTestValidator

		called := false

		validator := vk.When(true, func() vk.Validator {
			called = true
			rule = &whenTestValidator{err: wantErr}
			return rule
		})

		if called {
			t.Fatal("构造 When 时不应调用 fn")
		}

		err := validator.Validate()
		if !errors.Is(err, wantErr) {
			t.Fatalf("Validate() error = %v, want %v", err, wantErr)
		}

		if !called {
			t.Fatal("条件成立时应调用 fn")
		}

		if rule.calls != 1 {
			t.Fatalf("Validate 调用次数 = %d, want 1", rule.calls)
		}
	})

	t.Run("条件成立且规则验证通过", func(t *testing.T) {
		rule := &whenTestValidator{}

		validator := vk.When(true, func() vk.Validator {
			return rule
		})

		if err := validator.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}

		if rule.calls != 1 {
			t.Fatalf("Validate 调用次数 = %d, want 1", rule.calls)
		}
	})

	t.Run("fn 为 nil", func(t *testing.T) {
		validator := vk.When(true, nil)

		if err := validator.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("fn 返回 nil", func(t *testing.T) {
		validator := vk.When(true, func() vk.Validator {
			return nil
		})

		if err := validator.Validate(); err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
	})
}
