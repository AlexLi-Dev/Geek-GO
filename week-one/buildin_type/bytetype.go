// Author: Lutong.li
package main

import "fmt"

func ByteType() {
	var b1 byte
	b1 = 'a'
	fmt.Println(b1)
	println(b1)
	fmt.Printf("%c\n", b1)
	//%b	base 2
	//%c	the character represented by the corresponding Unicode code point
	//%d	base 10
	//%o	base 8
	//%O	base 8 with 0o prefix
	//%q	a single-quoted character literal safely escaped with Go syntax.
	//%x	base 16, with lower-case letters for a-f
	//%X	base 16, with upper-case letters for A-F
	//%U	Unicode format: U+1234; same as "U+%04X"
	var b2 []byte = []byte("asdfasdf") //[8/8]0x100737bdf 这是一种切片的表达
	println(len(b2), b2)
}
