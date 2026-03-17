package main

import (
	. "fmt"
	"strings"
)

type Vertex struct {
	Lat, Long float64
}


var s map[string]string 
var i map[int]int 

var var1 map[string]Vertex 

var var2 = map[string]Vertex{
	"Bell Labs": Vertex{
		40.68433, -74.39967,
	},
	"Google": Vertex{
		37.42202, -122.08408,
	},
}

var var3 = map[string]Vertex{
	"Bell Labs": {40.68433, -74.39967},
	"Google":    {37.42202, -122.08408},
}


func WordCount(s string) map[string]int {
	strings := strings.Fields(s)
	result := make(map[string]int);
	
	for i := 0; i < len(strings); i++ {
		v, ok := result[strings[i]]
		if(ok) {
			result[strings[i]] = v + 1
		}else {
			result[strings[i]] = 1
		}
		
	}
	
	return result
}

func main() {
	var1 = make(map[string]Vertex)
	s = make(map[string]string)
	i = make(map[int]int)

	var1["Taco Bell"] = Vertex{
		123.02, 234.9,
	}

	s["taco bell"] = "normal"
	i[123] = 1234

	Println(var1)
	Println(s)
	Println(i)
	Println(var2)
	Println(var3)
}