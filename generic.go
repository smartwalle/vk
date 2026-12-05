package vk

// Required 验证值是否不等于类型的零值。
func Required[T comparable](value T) Rule[T] {
	return NewRule(value, func(v T) bool {
		var zero T
		return v != zero
	})
}

// Equal 验证值是否等于指定值。
func Equal[T comparable](value, expected T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v == expected
	})
}

// NotEqual 验证值是否不等于指定值。
func NotEqual[T comparable](value, expected T) Rule[T] {
	return NewRule(value, func(v T) bool {
		return v != expected
	})
}

// In 验证值是否属于指定集合。
func In[T comparable](value T, values ...T) Rule[T] {
	return NewRule(value, func(v T) bool {
		for _, item := range values {
			if v == item {
				return true
			}
		}
		return false
	})
}

// NotIn 验证值是否不属于指定集合。
func NotIn[T comparable](value T, values ...T) Rule[T] {
	return NewRule(value, func(v T) bool {
		for _, item := range values {
			if v == item {
				return false
			}
		}
		return true
	})
}
