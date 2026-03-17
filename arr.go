package main

import . "fmt"

func main() {
	var a [2]string = [2]string{"123", "124"}
	ar := [3]int{}
	Println(a, ar)
	ar[0] = 1
	ar[1] = 2
	ar[2] = 3
	Println(ar)
	primes := [6]int{2, 3, 5, 13}
	Println(primes)
	s := []int{1,2,3,4}
	s = s[2:]
	Println(cap(s), len(s));
	s = s[0:2]
	if(s == nil) {
		Println("error")
	}

	m := make([]int, 5, 12)
	m = append(m , 1)
	printSlice("makeSlicer", m)

	for i,v := range ar {
		Printf("ind=%d val=%v\n",i, v)
	}
}

func printSlice(s string,x[]int) {
	Printf("%s, cap=%d, len=%d, %v\n", s, cap(x), len(x), x );
}
