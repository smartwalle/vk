package main

import (
	"errors"
	"fmt"

	"github.com/smartwalle/vk"
)

type RegisterRequest struct {
	Username string
	Password string
	Age      int
	Roles    []string

	// 是否申请管理员身份
	Admin bool

	// 管理员申请码
	AdminCode string

	// 可选昵称
	Nickname string
}

func (r RegisterRequest) Validate() error {
	return vk.Run(
		// 用户名：长度为 3～32 个字符。
		vk.LengthRange(r.Username, 3, 32).Error(errors.New("用户名长度必须在 3～32 个字符之间")),

		// 密码：长度为 8～64 个字符。
		vk.LengthRange(r.Password, 8, 64).Error(errors.New("密码长度必须在 8～64 个字符之间")),

		// 年龄：必须在 18～120 岁之间。
		vk.Range(r.Age, 18, 120).Error(errors.New("年龄必须在 18～120 岁之间")),

		// 角色：至少包含一个角色，且不能重复。
		vk.NotEmpty(r.Roles).Error(errors.New("至少需要选择一个角色")),
		vk.Unique(r.Roles).Error(errors.New("角色不能重复")),

		// 每个角色必须是系统支持的角色。
		vk.Each(r.Roles, func(role string) vk.Validator {
			return vk.In(role, "user", "admin", "operator").Message("包含不支持的角色")
		}),

		// 只有申请管理员身份时，才要求填写申请码。
		vk.If(r.Admin,
			vk.Required(r.AdminCode).Message("管理员申请码不能为空"),
		),

		// 昵称是可选字段，填写后才验证长度。
		vk.If(r.Nickname != "",
			vk.LengthRange(r.Nickname, 2, 20).Error(errors.New("昵称长度必须在 2～20 个字符之间")),
		),
	)
}

func main() {
	req := RegisterRequest{
		Username:  "smartwalle",
		Password:  "password123",
		Age:       18,
		Roles:     []string{"user", "operator"},
		Admin:     false,
		Nickname:  "Smart",
		AdminCode: "sss",
	}

	fmt.Println(req.Validate())
}
