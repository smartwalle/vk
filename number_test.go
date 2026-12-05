package vk_test

import (
	"math"
	"testing"

	"github.com/smartwalle/vk"
)

func TestMin(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"等于最小值", vk.Min(10, 10), true},
		{"大于最小值", vk.Min(11, 10), true},
		{"小于最小值", vk.Min(9, 10), false},
		{"负数", vk.Min(-5, -10), true},
		{"无符号整数", vk.Min(uint(10), uint(5)), true},
		{"浮点数", vk.Min(10.5, 10.0), true},
		{"自定义整数类型", vk.Min(customInt(10), customInt(5)), true},
		{"NaN", vk.Min(math.NaN(), 0.0), false},
		{"正无穷", vk.Min(math.Inf(1), 0.0), true},
		{"负无穷", vk.Min(math.Inf(-1), 0.0), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"等于最大值", vk.Max(10, 10), true},
		{"小于最大值", vk.Max(9, 10), true},
		{"大于最大值", vk.Max(11, 10), false},
		{"负数", vk.Max(-10, -5), true},
		{"无符号整数", vk.Max(uint(5), uint(10)), true},
		{"浮点数", vk.Max(9.5, 10.0), true},
		{"自定义整数类型", vk.Max(customInt(5), customInt(10)), true},
		{"NaN", vk.Max(math.NaN(), 0.0), false},
		{"正无穷", vk.Max(math.Inf(1), 0.0), false},
		{"负无穷", vk.Max(math.Inf(-1), 0.0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestGreaterThan(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"大于指定值", vk.GreaterThan(11, 10), true},
		{"等于指定值", vk.GreaterThan(10, 10), false},
		{"小于指定值", vk.GreaterThan(9, 10), false},
		{"负数", vk.GreaterThan(-5, -10), true},
		{"浮点数", vk.GreaterThan(10.5, 10.0), true},
		{"自定义整数类型", vk.GreaterThan(customInt(11), customInt(10)), true},
		{"NaN", vk.GreaterThan(math.NaN(), 0.0), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestLessThan(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"小于指定值", vk.LessThan(9, 10), true},
		{"等于指定值", vk.LessThan(10, 10), false},
		{"大于指定值", vk.LessThan(11, 10), false},
		{"负数", vk.LessThan(-11, -10), true},
		{"浮点数", vk.LessThan(9.5, 10.0), true},
		{"自定义整数类型", vk.LessThan(customInt(9), customInt(10)), true},
		{"NaN", vk.LessThan(math.NaN(), 0.0), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestRange(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"等于最小值", vk.Range(10, 10, 20), true},
		{"等于最大值", vk.Range(20, 10, 20), true},
		{"位于区间内", vk.Range(15, 10, 20), true},
		{"小于最小值", vk.Range(9, 10, 20), false},
		{"大于最大值", vk.Range(21, 10, 20), false},
		{"最小值等于最大值", vk.Range(10, 10, 10), true},
		{"小于无效区间", vk.Range(10, 20, 10), false},
		{"负数区间", vk.Range(-5, -10, 0), true},
		{"浮点数位于区间内", vk.Range(10.5, 10.0, 20.0), true},
		{"浮点数等于边界", vk.Range(10.0, 10.0, 20.0), true},
		{"无符号整数", vk.Range(uint(15), uint(10), uint(20)), true},
		{"自定义整数类型", vk.Range(customInt(15), customInt(10), customInt(20)), true},
		{"NaN", vk.Range(math.NaN(), 10.0, 20.0), false},
		{"正无穷", vk.Range(math.Inf(1), 10.0, 20.0), false},
		{"负无穷", vk.Range(math.Inf(-1), 10.0, 20.0), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestFinite(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"正数", vk.Finite(1.5), true},
		{"负数", vk.Finite(-1.5), true},
		{"零", vk.Finite(0.0), true},
		{"正无穷", vk.Finite(math.Inf(1)), false},
		{"负无穷", vk.Finite(math.Inf(-1)), false},
		{"NaN", vk.Finite(math.NaN()), false},
		{"float32 正常值", vk.Finite(float32(1.5)), true},
		{"float32 正无穷", vk.Finite(float32(math.Inf(1))), false},
		{"float32 NaN", vk.Finite(float32(math.NaN())), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}
