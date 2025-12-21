package main

import "fmt"

func main() {

	square := square{
		sizeLength: 0.278,
	}

	triangle := triangle{
		base:   0.7845,
		height: 1.8765,
	}

	fmt.Println("Area of a triangle is")
	printArea(triangle)

	fmt.Println("Area of a square is")
	printArea(square)

}
