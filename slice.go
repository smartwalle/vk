package vk

// Empty 验证切片是否为空。
func Empty[S ~[]T, T any](value S) Rule[S] {
	return NewRule(value, func(v S) bool {
		return len(v) == 0
	})
}

// NotEmpty 验证切片是否至少包含一个元素。
func NotEmpty[S ~[]T, T any](value S) Rule[S] {
	return NewRule(value, func(v S) bool {
		return len(v) > 0
	})
}

// MinItems 验证切片的元素数量是否达到最小值。
func MinItems[S ~[]T, T any](value S, min int) Rule[S] {
	return NewRule(value, func(v S) bool {
		return len(v) >= min
	})
}

// MaxItems 验证切片的元素数量是否超过最大值。
func MaxItems[S ~[]T, T any](value S, max int) Rule[S] {
	return NewRule(value, func(v S) bool {
		return len(v) <= max
	})
}

// ItemCount 验证切片的元素数量是否等于指定值。
func ItemCount[S ~[]T, T any](value S, count int) Rule[S] {
	return NewRule(value, func(v S) bool {
		return len(v) == count
	})
}

// Unique 验证切片中的元素是否全部唯一。
func Unique[S ~[]T, T comparable](value S) Rule[S] {
	return NewRule(value, func(v S) bool {
		seen := make(map[T]struct{}, len(v))

		for _, item := range v {
			if _, exists := seen[item]; exists {
				return false
			}

			seen[item] = struct{}{}
		}

		return true
	})
}

// Each 对切片中的每个元素执行指定的验证规则。
// 每个元素按顺序执行 validators，遇到第一个错误时立即返回。
func Each[S ~[]T, T any](values S, fns ...func(T) Validator) Validator {
	return validFunc(func() error {
		for _, value := range values {
			for _, fn := range fns {
				if err := fn(value).Validate(); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
