// Author: Lutong.li
package main

func Defer1() {
	for i := 0; i < 10; i++ {
		defer func() {
			println(i)
		}()
	}
}

func Defer2() {
	for i := 0; i < 10; i++ {
		defer func(val int) {
			println(val)
		}(i)
	}
}

func Defer3() {
	for i := 0; i < 10; i++ {
		j := i
		defer func() {
			println(j)
		}()
	}
}
