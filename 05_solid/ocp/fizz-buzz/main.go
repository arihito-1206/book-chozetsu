package main

import "fmt"

func main() {
	converter := NumberConverter{
		Rules: []RepalcerRule{
			CyclicNumberRule{Base: 3, ReplaceMent: "Fizz"},
			CyclicNumberRule{Base: 5, ReplaceMent: "Buzz"},
			PassThroughRule{},
		},
	}

	for i := 1; i < 30; i++ {
		fmt.Println(converter.Convert(i))
	}
}
