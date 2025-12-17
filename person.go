package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contactInfo
}

func (p person) printContactInfo() {
	fmt.Println(p)
}

func (pointerPerson *person) updateName(newFirstName string) {
	pointerPerson.firstName = newFirstName
}
