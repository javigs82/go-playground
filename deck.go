package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"
)

// create a new type deck
// which is a slice of strings
type deck []string

// does not define a receiver
func newDeck() deck {

	cards := deck{}

	cardsSuites := []string{"Spades", "Diamons", "Hearts", "Clubs"}
	cardsValues := []string{"Ace", "Two", "Three", "Four"}

	for _, suite := range cardsSuites {
		for _, value := range cardsValues {
			cards = append(cards, value+" of "+suite)
		}
	}

	return cards
}

func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}

// returning multiples values
func deal(d deck, handSize int) (deck, deck) {

	return d[:handSize], d[handSize:]
}

func (d deck) shuffle() {

	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)

	for i := range d {
		newPosition := r.Intn(len(d) - 1)

		d[i], d[newPosition] = d[newPosition], d[i]
	}

}

func (d deck) saveToFile(filename string) {
	os.WriteFile(filename, []byte(d.toString()), 0666)

}

func newDeckFromFile(filename string) deck {

	contentBytes, error := os.ReadFile(filename)

	if error != nil {
		//Option 1: log the error and return newDeck
		//Option 2: log the error and entirely exit the program
		log.Fatal("Cannot read filename: "+filename, error)
		os.Exit(1)
	}

	return deck(strings.Split(string(contentBytes), ","))

}

func (d deck) toString() string {
	return strings.Join(d, ",")

}
