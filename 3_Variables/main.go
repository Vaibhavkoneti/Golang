package main

import "fmt"

func main() {

	// declare variable without initialization
	var a int
	a = 10
	fmt.Println(a)
	var b string
	b = "Hello, Go!"
	fmt.Println(b)

	// declare and initialize variable
	var c float64 = 3.14
	fmt.Println(c)
	var d bool = true
	fmt.Println(d)

	// shorthand declaration and initialization

	e := 42
	fmt.Println(e)
	f := "Shorthand declaration"
	fmt.Println(f)

	// multiple variable declaration
	var g, h int = 5, 15
	fmt.Println(g, h)

	i, j := "Go", "Lang"
	fmt.Println(i, j)

	// newline

	var windows, linux, macOS string = "Windows OS\n", "Linux OS\n", "macOS\n"

	fmt.Print(windows, linux, macOS)

	//static typing
	var k int = 100
	fmt.Println(k)
	var l string = "Static Typing in Go"
	fmt.Println(l)

	fmt.Printf("Type of k: %T, Type of l: %T\n", k, l)

	// declarative type

	m := 3.14159
	fmt.Printf("Value: %v, Type: %T\n", m, m)

	// mixed type declaration
	var n, o, p = 10, "GoLang", 2.718
	fmt.Printf("n: %v (Type: %T), o: %v (Type: %T), p: %v (Type: %T)\n", n, n, o, o, p, p)
}
