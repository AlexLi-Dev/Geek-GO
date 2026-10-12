// Author: Lutong.li
package main

func Recursive(n int) int {
	if n == 0 {
		return 0
	}
	return n + Recursive(n-1)
}

//func Recursive1() {
//	Recursive1()
//}

//func A() {
//	B1()
//}
//
//func B1() {
//	C()
//}
//
//func C() {
//	A()
//}
