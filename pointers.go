package main

import . "fmt"
func main() {
	var x int = 10;
	var p *int = &x;

	*p = 11

	Println(p);
	Println(*p);
}