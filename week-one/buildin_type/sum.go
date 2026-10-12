// Author: Lutong.li
package main

import "fmt"

func Sum1() {
	var sum []int
	sum = []int{1, 2, 3, 4, 5, 5}
	var s = 0
	for v := range sum {
		s += v
	}
	fmt.Println(s)
}
