package vk_test

import (
	"testing"

	"github.com/smartwalle/vk"
)

func TestMinLength(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		min       int
		wantValid bool
	}{
		{"达到最小长度", "hello", 5, true},
		{"超过最小长度", "hello", 3, true},
		{"不足最小长度", "hello", 6, false},
		{"中文字符", "你好世界", 4, true},
		{"中文字符不足", "你好", 3, false},
		{"空字符串最小长度为零", "", 0, true},
		{"空字符串最小长度大于零", "", 1, false},
		{"负数长度", "hello", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.MinLength(tt.value, tt.min), tt.wantValid)
		})
	}
}

func TestMaxLength(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		max       int
		wantValid bool
	}{
		{"达到最大长度", "hello", 5, true},
		{"小于最大长度", "hello", 6, true},
		{"超过最大长度", "hello", 4, false},
		{"中文字符", "你好世界", 4, true},
		{"中文字符超长", "你好世界", 3, false},
		{"空字符串", "", 0, true},
		{"负数长度", "hello", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.MaxLength(tt.value, tt.max), tt.wantValid)
		})
	}
}

func TestLength(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		length    int
		wantValid bool
	}{
		{"长度相等", "hello", 5, true},
		{"长度不足", "hello", 6, false},
		{"长度超出", "hello", 4, false},
		{"中文字符", "你好世界", 4, true},
		{"空字符串", "", 0, true},
		{"负数长度", "hello", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Length(tt.value, tt.length), tt.wantValid)
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		substr    string
		wantValid bool
	}{
		{"包含子串", "hello world", "world", true},
		{"包含开头", "hello world", "hello", true},
		{"包含中间", "hello world", "lo wo", true},
		{"不包含子串", "hello world", "golang", false},
		{"空子串", "hello", "", true},
		{"空字符串", "", "hello", false},
		{"空字符串包含空子串", "", "", true},
		{"中文子串", "你好世界", "好世", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.Contains(tt.value, tt.substr), tt.wantValid)
		})
	}
}

func TestHasPrefix(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		prefix    string
		wantValid bool
	}{
		{"具有前缀", "hello world", "hello", true},
		{"不具有前缀", "hello world", "world", false},
		{"空前缀", "hello", "", true},
		{"空字符串", "", "hello", false},
		{"空字符串和空前缀", "", "", true},
		{"中文前缀", "你好世界", "你好", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.HasPrefix(tt.value, tt.prefix), tt.wantValid)
		})
	}
}

func TestHasSuffix(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		suffix    string
		wantValid bool
	}{
		{"具有后缀", "hello world", "world", true},
		{"不具有后缀", "hello world", "hello", false},
		{"空后缀", "hello", "", true},
		{"空字符串", "", "hello", false},
		{"空字符串和空后缀", "", "", true},
		{"中文后缀", "你好世界", "世界", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkRule(t, vk.HasSuffix(tt.value, tt.suffix), tt.wantValid)
		})
	}
}
