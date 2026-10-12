// Author: Lutong.li
package main

import "fmt"

func FloatType() {
	var f1 float32 = 12.2
	var f2 float64 = 10000000.0
	fmt.Println(f1, f2)
	fmt.Println(float64(f1) + f2)
	fmt.Println(f1 + float32(f2))
}
