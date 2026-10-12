// Author: Lutong.li
package main

import "fmt"

var Goolasdf = "包变量" // 个人非常不喜欢包变量，除非没有办法的情况，例如配置文件config

var External = "包外"
var internal = "包内"

const (
	a  = 123
	vb = iota
	vc
	vd = iota
	vf
)
const (
	cd = iota // 0 ← 新块，重置了
	cf        // 1
)

// 进制
const (
	B = 1 << (10 * iota)
	kB
	MB

	/*
		const (
			B  = 1 << (10 * iota)  // iota = 0
			kB                     // iota = 1，继承 1 << (10 * iota)
			MB                     // iota = 2，继承 1 << (10 * iota)
		)
	*/
)

func VariableTest() {
	var a string = "asdf" //这是私有变量
	fmt.Println(a)
	fmt.Println(B, kB, MB)
}

func Yourname(name string, age int, hobbies ...string) {
	fmt.Println(name, age, hobbies)
}
