package main

import (
	"fmt"
	"math"
)

// declare variable outside function
var j int
var i int = 12
var l = 05

// declare constant variable
const pi = math.Pi

func main() {
	// print function
	fmt.Println("blank")
	fmt.Println(2 + 2)

	// variable function declared n undeclared
	var x int = 5
	var y int = 10
	var z string = "this variable is declared"

	a := 20
	b := "this variable is undeclared"

	fmt.Println(x + y)
	fmt.Println(a)
	fmt.Println(z)
	fmt.Println(b)

	// variable declaration with no value
	var u string
	var v int

	fmt.Println(u)
	fmt.Println(v)

	// declare variable then insert value
	var student string
	student = "amba"

	fmt.Println(student)

	// insert value and print variable outside function
	j = 22
	fmt.Println(j)
	fmt.Println(i)
	fmt.Println(l)

	// declare multiple variable
	var q, w, e int = 1, 2, 3
	var r, s, t string = "a", "b", "c"

	fmt.Println(q, r, w, s, e, t)

	fmt.Println(pi)

	var _1output = a + x

	var ikan, ayam string = "enak", "sehat"

	fmt.Println(_1output)

	fmt.Println("hey makan ayam dan ikan itu", ikan, "&", ayam)

	fmt.Print(ikan, "\n", ayam, "\n")

}
