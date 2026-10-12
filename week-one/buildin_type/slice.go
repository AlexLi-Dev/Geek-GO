// Author: Lutong.li
package main

import "fmt"

func Slice() {
	fmt.Println("Slice")

	var slice1 []int
	slice1 = []int{1, 2, 3}

	slice2 := []int{1, 2, 3, 4}

	slice2 = append(slice2, 4)

	slice3 := make([]int, 5)
	slice3 = append(slice3, 4)
	fmt.Println(slice1, slice2, slice3)

	fmt.Println(slice1[2], slice2[2], slice3[1])

	fmt.Println("\n", "subslice", "\n")

	sub1slice := slice1[2:3]
	fmt.Println(sub1slice)

	fmt.Println("\n", "shardslice", "\n")
	shard1 := []int{1, 2, 3}
	shard2 := shard1[2:]
	fmt.Println(shard1, shard2)
	shard2[0] = 11
	fmt.Println(shard1, shard2)
}
