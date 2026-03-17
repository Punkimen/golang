package main

import (
	"fmt"
	"time"
)
func f(today time.Weekday)time.Weekday {
fmt.Println("test")
return today + 2
}

func theDayToday() {
	fmt.Println("When's Saturday?")
	today := time.Now().Weekday()
	fmt.Printf("%T\n", today)
	fmt.Printf("%T\n", today+0)
	switch time.Wednesday {
	case today + 0:
		fmt.Println("Today.")
	case today + 1:
		fmt.Println("Tomorrow.")
	case today:
		fmt.Println("In two days.")
	default:
		fmt.Println("Too far away.")
	}
}