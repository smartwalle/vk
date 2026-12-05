package vk_test

import (
	"testing"

	"github.com/smartwalle/vk"
)

type customInts []int

func TestEmpty(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		wantValid bool
	}{
		{"nil切片", nil, true},
		{"空切片", []int{}, true},
		{"单个元素", []int{1}, false},
		{"多个元素", []int{1, 2, 3}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Empty(tt.value), tt.wantValid)
		})
	}
}

func TestNotEmpty(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		wantValid bool
	}{
		{"nil切片", nil, false},
		{"空切片", []int{}, false},
		{"单个元素", []int{1}, true},
		{"多个元素", []int{1, 2, 3}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.NotEmpty(tt.value), tt.wantValid)
		})
	}
}

func TestMinItems(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		min       int
		wantValid bool
	}{
		{"nil切片", nil, 0, true},
		{"空切片", []int{}, 1, false},
		{"达到最小数量", []int{1, 2}, 2, true},
		{"超过最小数量", []int{1, 2, 3}, 2, true},
		{"不足最小数量", []int{1}, 2, false},
		{"最小数量为零", []int{1}, 0, true},
		{"最小数量为负数", []int{1}, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.MinItems(tt.value, tt.min), tt.wantValid)
		})
	}
}

func TestMaxItems(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		max       int
		wantValid bool
	}{
		{"nil切片", nil, 0, true},
		{"空切片", []int{}, 1, true},
		{"达到最大数量", []int{1, 2}, 2, true},
		{"不足最大数量", []int{1}, 2, true},
		{"超过最大数量", []int{1, 2, 3}, 2, false},
		{"最大数量为零", []int{}, 0, true},
		{"最大数量为负数", []int{}, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.MaxItems(tt.value, tt.max), tt.wantValid)
		})
	}
}

func TestItemCount(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		count     int
		wantValid bool
	}{
		{"nil切片数量为零", nil, 0, true},
		{"空切片数量为零", []int{}, 0, true},
		{"数量相等", []int{1, 2}, 2, true},
		{"数量不相等", []int{1, 2}, 3, false},
		{"数量为负数", []int{1}, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.ItemCount(tt.value, tt.count), tt.wantValid)
		})
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name      string
		value     []int
		wantValid bool
	}{
		{"nil切片", nil, true},
		{"空切片", []int{}, true},
		{"单个元素", []int{1}, true},
		{"所有元素唯一", []int{1, 2, 3}, true},
		{"存在重复元素", []int{1, 2, 1}, false},
		{"连续重复元素", []int{1, 1}, false},
		{"多个重复元素", []int{1, 2, 2, 3, 3}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Unique(tt.value), tt.wantValid)
		})
	}
}

func TestUniqueString(t *testing.T) {
	checkRule(t, vk.Unique([]string{"a", "b", "c"}), true)
	checkRule(t, vk.Unique([]string{"a", "b", "a"}), false)
}

func TestUniqueCustomType(t *testing.T) {
	type customInt int

	checkRule(t, vk.Unique([]customInt{1, 2, 3}), true)
	checkRule(t, vk.Unique([]customInt{1, 2, 1}), false)
}

func TestNamedSlice(t *testing.T) {
	value := customInts{1, 2, 3}

	checkRule(t, vk.NotEmpty(value), true)
	checkRule(t, vk.MinItems(value, 2), true)
	checkRule(t, vk.MaxItems(value, 3), true)
	checkRule(t, vk.ItemCount(value, 3), true)
	checkRule(t, vk.Unique(value), true)
}

func TestEach(t *testing.T) {
	tests := []struct {
		name       string
		values     []int
		validators []func(int) vk.Validator
		wantValid  bool
	}{
		{
			name:   "所有元素均满足条件",
			values: []int{1, 2, 3},
			validators: []func(int) vk.Validator{
				func(v int) vk.Validator {
					return vk.GreaterThan(v, 0)
				},
			},
			wantValid: true,
		},
		{
			name:   "存在不满足条件的元素",
			values: []int{1, 0, 3},
			validators: []func(int) vk.Validator{
				func(v int) vk.Validator {
					return vk.GreaterThan(v, 0)
				},
			},
			wantValid: false,
		},
		{
			name:      "空切片",
			values:    []int{},
			wantValid: true,
		},
		{
			name:      "nil切片",
			values:    nil,
			wantValid: true,
		},
		{
			name:      "没有验证规则",
			values:    []int{1, 2, 3},
			wantValid: true,
		},
		{
			name:   "每个元素执行多个规则",
			values: []int{1, 5, 10},
			validators: []func(int) vk.Validator{
				func(v int) vk.Validator {
					return vk.Min(v, 1)
				},
				func(v int) vk.Validator {
					return vk.Max(v, 10)
				},
			},
			wantValid: true,
		},
		{
			name:   "多个规则中存在失败项",
			values: []int{1, 5, 11},
			validators: []func(int) vk.Validator{
				func(v int) vk.Validator {
					return vk.Min(v, 1)
				},
				func(v int) vk.Validator {
					return vk.Max(v, 10)
				},
			},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Each(tt.values, tt.validators...), tt.wantValid)
		})
	}
}

func TestEachNamedSlice(t *testing.T) {
	values := customInts{1, 2, 3}

	validator := vk.Each(values,
		func(v int) vk.Validator {
			return vk.GreaterThan(v, 0)
		},
	)

	checkRule(t, validator, true)
}
