package main

import "fmt"

func Sqrtfoo(x float64) float64 {
	z := float64(1)

	for i := 0; i < 10; i++ {
		z -= (z*z - x) / (2 * z)
		fmt.Println(z)
	}

	return z
}

func forloop() {
	var sum int
	for i := 0; i <= 10; i++ {
		sum += i
	}

	fmt.Println("sum %v", sum)

	for sum < 1000 {
		sum += sum
	}

	fmt.Println(Sqrtfoo(121))
}
