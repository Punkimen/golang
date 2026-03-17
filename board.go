package main

import (
	"fmt"
	"strings"
)

func main() {
	x := [][]string{
		[]string{"-","-","-"},
		[]string{"-","-","-"},
		[]string{"-","-","-"},
	}

	x[0][0] = "X"
	x[1][1] = "0"
	x[2][0] = "X"

	for i := 0; i < len(x);i++ {
		fmt.Printf("%s\n", strings.Join(x[i], "|"))
	}
}