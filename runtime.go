package main

import (
	"fmt"
	"runtime"
)

func customRuntime (){
	os := runtime.GOOS
	switch os {
	case "linux":
		fmt.Println("is`s my favorite OS")
	case "darwin":
		fmt.Println("It`s norm")
	case "windows": 
	fmt.Println("My old OS")
	default: 
		fmt.Println("%/s \n", os)
	}
}