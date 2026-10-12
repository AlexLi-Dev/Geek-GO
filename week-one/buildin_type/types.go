// Author: Lutong.li
package main

import "fmt"

type List interface {
	Add(int) int
	Sub(int) int
}

type ListAdd interface {
	Add(int) int
}
type ListSub interface {
	Sub(int) int
}

type ListTwo interface {
	ListAdd
	ListSub
}

type List2 int

func (l *List2) Add(i int) int {
	//TODO implement me
	panic("implement me")
}

func (l *List2) Sub(i int) int {
	//TODO implement me
	panic("implement me")
}

type List1 int

//func (l *List1) Add(num int) int {
//	return int(*l) + num
//}

func (l List1) Add(num int) int {
	return int(l) + num
}

func (l List1) Sub(num int) int {
	return int(l) - num
}

func UseList1() {
	var list1 List1 = 1
	//fmt.Println(list1.Add(1))
	//fmt.Println(list1.Sub(1))

	var list2 List
	list2 = list1
	fmt.Println(list2.Add(1))
	fmt.Println(list2.Sub(1))

	var list22 ListTwo = list1
	fmt.Println(list22.Sub(1))
	fmt.Println(list2.Add(1))
}
