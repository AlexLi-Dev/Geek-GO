// Author: Lutong.li
package main

import "fmt"

func Array() {
	fmt.Println("Array")
	arr1 := [3]int{1, 2, 3}
	fmt.Printf("arr1: %v\t len: %v\t cap:%v\t\n", arr1, len(arr1), cap(arr1))

	arr2 := [2]int{1, 2}
	fmt.Printf("arr2:%v\t len: %v\t cap:%b\t\n", arr2, len(arr2), cap(arr2))

	var arr3 [1]int
	arr3[0] = 1
	fmt.Printf("arr3:%v\t len:%v\t cap:%b\t\n", arr3, len(arr3), cap(arr3))

	fmt.Println(arr3)
}
