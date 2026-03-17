package main

import (
	. "fmt"
)

func added() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

func fibonacci() func() int {
	arr := []int{0, 1}
	return func() int {
		res := 0
		slice := arr[len(arr)-2:]
		for i := 0; i < len(slice); i++ {
			res += slice[i]
		}
		Println(res)
		arr = append(arr, res)
		Println(arr)
		return res
	}
}

func main() {
	// c1, c2 := added(), added()

	f := fibonacci()

	for i := 0; i < 10; i++ {
		Println(f())
	}

	// for i := 0; i < 10; i++ {
	// 	Println(
	// 		c1(i),
	// 		c2(-1*i),
	// 	)
	// }
}
