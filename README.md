# Golang Playground

This repository aims to be a playground project to practice the `Go: Complete Developer Guide` Udemy Course.

## Deeper Into Go

In this section, the fundamentals of Go language are going tpo be implemented based on a cards game. The main topics here are:
- Variables Declaration & Assignment
- Custom Types
- Functions, Receivers & Multiple Return Types
- Slices
- File IO 
- Error Handling
- Testing


### Cards Requirements

Deck is a set of cards that should provide at least the following functionality:
- Create a new Deck: Create a set of cards with 4 suites (Spades, Clubs, Diamonds and Hearts) and 4 values (one, two, three, four)
- Print a deck
- Crete a deal from a deck
- Shuffle a deck
- Safe a deck to a file
- Load a deck from a file

### Testing Deck

> go test `TestNewDeck`

3 little things to take into account when a `newDeck` is tested:

1. Number of cards in a deck
2. First card is 
3. Last Card is

## Structs

A struct is a `data structure` providing a collection of properties that are related each other. The main topics here are:
- Defining & Declaring Structs
- Updating Struct values
- Pass by Value or by Reference
- Pointers: Definition, Operations & Shortcuts
- Gotchas with pointers: Reference vs Value types

### Requirements

In order to understand how `struct` works, the `person.go` is implemented as following:

```go

type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contactInfo
}

```

## Go Pointers: Reference VS Value

In Go, due how slices and other data structures are implemented based on pointers, there is an important thing to take into account when working with primitive types:

- **Value Types** (use pointers to change things inside a function): int, float , string, bool and structs
- **Reference Types** (Don't worry about pointers): slices, maps, channels, pointers, functions

## Maps

In this section, a set of relation attributes called `map` is created to print key & values. In go a map is similar than a Python `dict`. The main topics here are:

- Declaring Maps 
- Manipulating maps
- Iterate over maps
- differences Between Maps & Structs

## Interfaces

Interfaces is a contract to help organizing code while implementing common software development patters like Factory, Builder, or Facade. In this section, the main topics are:
 - Problem without Interfaces
 - Rules of Interfaces
 - Core Interfaces: Writer vs Reader --> How to read the standard documentation
 - assignment Interfaces
 - Hard Mode interfaces

**Note**: Interfaces are implicit so meaning `englishBot implements bot` can't happen anyhow

### Requirements

1. Bots: Two different bots are expected, the spanish and the english one. Both of them must print greetings in each their language
2. HTTP: Here, the `io.Writer` interface must be custom implemented writing in the standard output the value return by a url given by param
3. Shapes: Two different shapes are implemented: triangle and square. Shape interface defines a printArea function that calculates the area of the different interface implementations.

## Author

* javigs82 [github](https://github.com/javigs82/)

## License

This project is licensed under the MIT License - see the [LICENSE](./LICENSE) file for details