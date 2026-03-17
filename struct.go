package main

import . "fmt"

type Coord struct {
	X, Y int
}

func main() {
	i:= 42

	p := &i         // point to i
	Println(p)

	coord_1 := Coord{1, 2}
	coord_2 := Coord{2, 3}
	Println("12", coord_1, coord_2);
	p_1 := &coord_1
	p_2 := &coord_2
	Println(p_1, p_2)
	p_1.X = 4
	p_2.Y = 7
	Println(*p_1, *p_2, p_1.X, p_2.Y, coord_1.X, coord_2.Y)
}