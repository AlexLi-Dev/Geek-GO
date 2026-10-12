package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"reflect"
)

func main() {
	//设置标识符
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetPrefix("陆通go:>>>")
	file1, _ := os.OpenFile("/Users/mac/Desktop/own/go—learn/GEEK-GO/week-one/buildin_type/array/1.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	//if err != nil {
	//	log.Fatal("无法打开日志文件:", err)
	//}
	defer file1.Close() // 确保文件关闭

	// 设置日志输出
	// 创建多路写入器（同时写入文件和标准输出）
	multiWriter := io.MultiWriter(file1, os.Stdout)
	//log.SetOutput(file1, os.Stdout)
	log.SetOutput(multiWriter)
	defer file1.Close()
	a1 := []int{9, 8, 7}
	fmt.Printf("a1:%#v\tlen=%d\tcap=%d\n", a1, len(a1), cap(a1))
	fmt.Println(reflect.TypeOf(a1).Kind())
	log.Printf("a1:%#v\tlen=%d\tcap=%d\n", a1, len(a1), cap(a1))

	a2 := [3]int{9, 8}
	fmt.Printf("a1:%#v\tlen=%d\tcap=%d\n", a2, len(a2), cap(a2))
	fmt.Println(reflect.TypeOf(a2).Kind())
	log.Printf("a1:%#v\tlen=%d\tcap=%d\n", a2, len(a2), cap(a2))

	//    // 创建不同的 logger
	//    fileLogger := log.New(file1, "[FILE] ", log.Ldate|log.Ltime)
	//    consoleLogger := log.New(os.Stdout, "[CONSOLE] ", log.Ldate|log.Ltime)
	//
	//    // 分别使用
	//    fileLogger.Println("写入文件")
	//    consoleLogger.Println("输出到控制台")
	//
	//    // 或者使用默认 logger
	//    log.SetOutput(io.MultiWriter(file1, os.Stdout))

	v1 := []int{1, 2, 3, 4}
	v2 := make([]int, len(v1))
	n := copy(v2, v1)
	fmt.Println("n为:", n)
	fmt.Println(v2)
	v2 = append(v2, v1...)
	fmt.Println(v2)
	fmt.Println(v1)

	//slice[low:high:max]
	// low: 起始索引
	// high: 结束索引（不包含）
	// max: 容量上限
	// 1. low <= high <= max <= cap(原切片)
	// 2. high - low 是新切片的长度
	// 3. max - low 是新切片的容量
	//
	/*
		核心规则：
		low ≤ high ≤ max ≤ cap(原切片)
		完整切片表达式主要用于限制容量，防止意外修改原切片
		最常见的用法是 slice[0:n:n] 创建一个独立的切片副本
	*/

	v2_sub1 := v2[0:4:5]
	fmt.Println(cap(v2_sub1))

	v3 := []int{1, 2, 3, 4}
	v4 := v3[0:2]
	fmt.Println(v3)
	fmt.Println(v4, cap(v4))
	v4 = append(v4, 100)
	fmt.Println(v3)
	fmt.Println(v4)

	original := []int{1, 2, 3, 4, 5}

	// 允许追加影响原切片
	sub1 := original[0:3]              // cap=5
	sub1 = append(sub1, 100)           // 会修改 original[3]
	fmt.Println("original:", original) // [1, 2, 3, 100, 5]
	fmt.Println("sub1:", sub1)         // [1, 2, 3, 100]

	//map
	map2 := make(map[string]int, 12)
	map2["a"] = 1
	delete(map2, "a")
	map2["b"] = 2

	if v, ok := map2["a"]; ok {
		fmt.Println(v)
	}
	fmt.Println(len(map2))
	s := "a"
	defer func(s string) {
		fmt.Println(map2[s])
	}(s)

}
