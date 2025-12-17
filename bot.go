package main

import "fmt"

type bot interface {
	getGreetings() string
}

type englishBot struct{}

type spanishBot struct{}

func (eb englishBot) getGreetings() string {
	return "Hello World"
}

func (sb spanishBot) getGreetings() string {
	return "Hola Mundo"
}

func printGreetings(b bot) {
	fmt.Println(b.getGreetings())
}
