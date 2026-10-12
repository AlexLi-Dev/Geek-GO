// Author: Lutong.li
package main

import "fmt"

func For1() {
	for i := 0; i < 10; i++ {
		println(i)
	}
	var i int = 0
	for {
		if i > 10 {
			break
		}
		println(i)
		i++
	}

	for i < 10 {
		i++
		println(i)
	}

	for ; i < 10; i++ {
		println(i)
	}

	for i, v := range []int{1, 2, 3} {
		fmt.Println(i, v)
	}

	// 遍历 map
	for k, v := range map[string]int{"a": 1} {
		fmt.Println(k, v)
	}

	// 遍历字符串（按 rune）
	for i, r := range "你好" {
		fmt.Println(i, r)
		fmt.Printf("%v,%c\n", i, r) // 输出的码点，需要成%c转换为文字
	}
	ch := make(chan int)

	go func() {
		for v := range ch {
			fmt.Println(v)
		}
	}()
	// 遍历 channel
	ch <- 1

	for true {
		i++
		if i > 10 {
			break
		}
		if i%2 == 0 {
			continue
		}
		println(i)
	}
}

type user struct {
	name string
}

func ForBug() {
	users := []user{
		{name: "lilutong"},
		{name: "lilutong123"},
	}
	m := make(map[string]*user, 2)
	for _, u := range users {
		m[u.name] = &u
	}
	for key, value := range m {
		fmt.Println(key, value)
	}
}
