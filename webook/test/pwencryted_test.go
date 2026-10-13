// Author: Lutong.li
package test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestPasswordEncrypt(t *testing.T) {
	pwd := []byte("123456")

	// 加密
	encrypted, err := bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)
	fmt.Println(string(encrypted))
	require.NoError(t, err) // ✅ 检查加密错误

	// 正确密码校验通过
	err = bcrypt.CompareHashAndPassword(encrypted, pwd)
	require.NoError(t, err)

	// 错误密码校验失败
	err = bcrypt.CompareHashAndPassword(encrypted, []byte("wrong_password"))
	require.Error(t, err)

	// 两次加密同一密码，结果不同（盐随机）
	encrypted2, err := bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)
	fmt.Println(string(encrypted2))
	require.NoError(t, err)
	require.NotEqual(t, encrypted, encrypted2)

	// 但都能校验通过
	require.NoError(t, bcrypt.CompareHashAndPassword(encrypted2, pwd))
}
