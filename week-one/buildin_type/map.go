// Author: Lutong.li
package main

import "fmt"

func Map() {
	fmt.Println("map")

	var m1 map[int]int = map[int]int{
		1: 1,
		2: 2,
		3: 3,
	}
	m1[1] = 1
	m1[2] = 2
	m1[3] = 3
	fmt.Println(m1)
	for k, v := range m1 {
		fmt.Println(k, v)
	}

	var m2 = make(map[int]int)
	m2[1] = 1
	m2[2] = 2
	fmt.Println(m2)
	delete(m2, 1)
	fmt.Println(m2)
}

func Autoincreaset() {
	m := make(map[string]int, 5)

	// 放入 6 个，完全没问题
	m["a"] = 1
	m["b"] = 2
	m["c"] = 3
	m["d"] = 4
	m["e"] = 5
	m["f"] = 6 // ✅ 超过 5 也没关系，map 自动扩容

	fmt.Println(len(m)) // 6
}

func Userkeys() {
	m := map[string]int{
		"a": 1,
	}
	keys := keys(m)
	fmt.Println(keys)
}

func keys(m map[string]int) []string {
	return []string{"hello"}
}
