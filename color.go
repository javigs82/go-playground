package main

import "fmt"

func printColorsMap() {
	myHexColorMap := map[string]string{
		"red":   "##FF0000",
		"green": "##008000",
		"white": "##FFFFFF",
	}

	//add a new element
	myHexColorMap["blue"] = "##0000FF"

	//remove an existing element
	delete(myHexColorMap, "red")

	for color, hex := range myHexColorMap {
		fmt.Println(color, " is ", hex)
	}

}
