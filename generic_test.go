package vk_test

import (
	"math"
	"testing"

	"github.com/smartwalle/vk"
)

type customString string

type customInt int

type customStruct struct {
	ID int
}

func TestRequired(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		wantValid bool
	}{
		{"非空字符串", "hello", true},
		{"空字符串", "", false},
		{"空格", " ", true},
		{"制表符", "\t", true},
		{"换行符", "\n", true},
		{"中文字符串", "你好", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Required(tt.value), tt.wantValid)
		})
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"相等", vk.Equal(1, 1), true},
		{"不相等", vk.Equal(1, 2), false},
		{"字符串相等", vk.Equal("hello", "hello"), true},
		{"自定义字符串类型", vk.Equal(customString("hello"), customString("hello")), true},
		{"自定义整数类型", vk.Equal(customInt(1), customInt(1)), true},
		{"自定义结构体", vk.Equal(customStruct{ID: 1}, customStruct{ID: 1}), true},
		{"浮点数 NaN", vk.Equal(math.NaN(), math.NaN()), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestNotEqual(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"不相等", vk.NotEqual(1, 2), true},
		{"相等", vk.NotEqual(1, 1), false},
		{"字符串不相等", vk.NotEqual("hello", "world"), true},
		{"自定义类型", vk.NotEqual(customInt(1), customInt(2)), true},
		{"浮点数 NaN", vk.NotEqual(math.NaN(), math.NaN()), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestIn(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"属于列表", vk.In(2, 1, 2, 3), true},
		{"属于列表首项", vk.In(1, 1, 2, 3), true},
		{"属于列表末项", vk.In(3, 1, 2, 3), true},
		{"不属于列表", vk.In(4, 1, 2, 3), false},
		{"空列表", vk.In(1), false},
		{"空字符串", vk.In("", "hello", ""), true},
		{"自定义类型", vk.In(customInt(2), customInt(1), customInt(2)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}

func TestNotIn(t *testing.T) {
	tests := []struct {
		name      string
		rule      vk.Validator
		wantValid bool
	}{
		{"不属于列表", vk.NotIn(4, 1, 2, 3), true},
		{"属于列表", vk.NotIn(2, 1, 2, 3), false},
		{"空列表", vk.NotIn(1), true},
		{"空字符串", vk.NotIn("", "hello", ""), false},
		{"自定义类型", vk.NotIn(customInt(4), customInt(1), customInt(2)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, tt.rule, tt.wantValid)
		})
	}
}
