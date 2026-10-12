// Author: Lutong.li
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func StringType() {
	var s1 string = "asdfasdfasd\t\t\"\" asdfasdfasd"
	var s2 string = `asdfasdfasdfasd
	asdfasdfasdfasdf \t fasdfasdf`
	fmt.Println(s1, s2)
	// he said:"hello world"
	fmt.Println("he said:\"hello world\"")
	fmt.Println(s1 + s2)

	println(`
	asdfasdfasdf
a
sdfasdfasdf
a
sdfasdf
asd
fa
sdf
asdf
asdf
a
sdfa
sdf
a
sdf
asdf
as
\df 
`)
	println(len("你好"))
	println(utf8.RuneCountInString("你好"))

	sps := strings.Split("asdf,asdfasd,asdfasdf", ",")
	fmt.Println(sps, len(sps))
}
