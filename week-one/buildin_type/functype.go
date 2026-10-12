// Author: Lutong.li
package main

import (
	"errors"
	"fmt"
)

func FuncType() {

}

func Func1()                      {}
func Func2(a, b int, nums ...int) {}

func Func3() error {
	return nil
}
func Func4() (string, error) {
	return "", errors.New("err")
}

func Func5(a, b int, nums ...int) (num int) {
	return num
}

func Func6(a, b int, nums ...int) (num int) {
	//返回时修改值
	return num + 34
}

func Func777() {
	f4 := Func4
	f4()
}

func Func8() {
	fff := func() string {
		return "fff"
	}
	fff()
}

// 方法作为返回值
type ReturnFunc func() string

func func9() ReturnFunc {
	return func() string {
		return "func9"
	}
}

// 匿名方法
func func10() {
	func(i int) {
		fmt.Println(i)
	}(5)
	defer func() {
		fmt.Println("over func10")
	}()
}

// 下面函数就是闭包的逻辑，也叫上下文绑定
func func11(name string) func() string {
	return func() string {
		return "hello" + name
	}
}

func func12(num int) func() int {
	sum := 1
	fmt.Printf("sum: %p\n", &sum)
	return func() int {
		sum *= num
		fmt.Printf("sum: %p\n", &sum)
		return sum
	}
}

func Func13() (a int) {
	//return 先执行，defer 后执行
	a = 0
	defer func() {
		a = 1
	}()
	return a
}

func Func14() int {
	//return 先执行，defer 后执行
	a := 0
	defer func() {
		a = 1
	}()
	return a
}

func Func15() *string {
	//return 先执行，defer 后执行
	var a *struct {
		name string
	} = &struct{ name string }{name: "lilutong"}
	defer func() {
		a.name = "lutongasdfad"
	}()
	return &a.name
}
