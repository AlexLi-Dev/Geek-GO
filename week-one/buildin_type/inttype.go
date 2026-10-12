// Author: Lutong.li
package main

import "fmt"

func INTtype() {
	var int1 int = 1
	var int2 int8 = 2
	var int3 int16 = 3
	var int4 int32 = 4
	var int5 int64 = 5
	fmt.Println(int8(int1) + int2) // 不是同类型的，需要显现转换，go不会隐形转换

	fmt.Println(int1)
	fmt.Println(int2)
	fmt.Println(int3)
	fmt.Println(int4)
	fmt.Println(int5)

	var uint1 uint = 1
	var uint2 uint16 = 2
	var uint3 uint32 = 3
	fmt.Println(uint1, uint2, uint3)
}
