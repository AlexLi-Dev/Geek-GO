// Author: Lutong.li
package main

import "fmt"

func Switch() {
	var a = 1
	switch a {
	case 1:
		fmt.Println("1")

	case 2:
		fmt.Println("2")
		fallthrough

	default:
		fmt.Println("3")
	}

	var inter any
	switch inter.(type) {
	case int:
		fmt.Println("int")
	case string:
		fmt.Println("string")
	default:
		fmt.Println("unknown")
	}

}

func Switch2(age [3]int) {
	switch age {
	case [3]int{1, 2, 3}:
		fmt.Println("1,2,3")
	}
}
