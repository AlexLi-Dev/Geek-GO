// Author: Lutong.li
package main

import "fmt"

type manyList[T any] interface {
	Add(idx int, t T)
	Append(t T)
}

type iint int

func (i iint) Add(idx int, t int) {
	//TODO implement me
	fmt.Println(idx, t)
}

func (i iint) Append(t int) {
	//TODO implement me
	fmt.Println(i)
}

func UsemanyList() {
	var l manyList[int] = iint(1)
	l.Append(1)
}

type mystruct[T any] struct {
	name T
}

func (m mystruct[T]) Add(idx int, t T) {
	//TODO implement me
	fmt.Println(m.name, idx, t)
}

func (m mystruct[T]) Append(t T) {
	//TODO implement me
	fmt.Println(m.name, t)
}

func Testmystruct() {
	var m manyList[string] = mystruct[string]{
		"hello",
	}
	m.Add(1, "asdfasdf")
	m.Append("asdfasdf")

}

func Sum[T int | int64 | float64](vals ...T) {
	var sum T = T(0)
	for _, val := range vals {
		sum += val
	}
	fmt.Println(sum)
}

func SSum() {
	Sum[int]([]int{1, 2, 3}...)
	Sum[int64]([]int64{1, 2, 3}...)
	Sum[float64]([]float64{1.1, 2.3}...)
}
