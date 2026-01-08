package main

import "fmt"

func main() {
	// Signed integers
	a := int8(-128)
	b := int8(127)
	c := int16(32767)
	d := int32(2147483647)
	e := int64(9223372036854775807)

	// Unsigned integers
	var i uint = 100
	var j uint8 = 50
	var k uint16 = 2000
	var l uint32 = 30000
	var m uint64 = 4000000000

	// Print signed integers
	fmt.Printf("Signed Integers: %d %d %d %d %d\n", a, b, c, d, e)

	// Print unsigned integers
	fmt.Printf("Unsigned Integers: %d %d %d %d %d\n", i, j, k, l, m)

	// Floating-point numbers
	f1 := float32(3.14)
	f2 := float64(2.718281828459045)
	fmt.Printf("Floating-point Numbers: %f %f\n", f1, f2)

	// Boolean
	boolVar := true
	fmt.Printf("Boolean Value: %t\n", boolVar)

	// String
	str := "Hello, Go!"
	fmt.Printf("String Value: %s\n", str)

	// Complex numbers
	complexNum := complex(2, 3) // 2 + 3i
	fmt.Printf("Complex Number: %v\n", complexNum)

}
