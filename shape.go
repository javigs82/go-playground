package main

import "fmt"

type shape interface {
	getArea() float64
}

type square struct {
	sizeLength float64
}

type triangle struct {
	base   float64
	height float64
}

func (t triangle) getArea() float64 {
	return (0.5 * t.base * t.height)
}

func (s square) getArea() float64 {
	return (s.sizeLength * s.sizeLength)
}

func printArea(s shape) {
	fmt.Println(s.getArea())
}
