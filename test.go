package main

import (
	"fmt"
	"time"
)

// Person represents a person with a name and age
type Person struct {
	Name string
	Age  int
}

// SayHello is a method on Person that prints a  greeting
func (p Person) SayHello() {
	fmt.Printf("Hello! My name is %s and I am %d years old.\n", p.Name, p.Age)
}

func main() {
	// Print a welcome message
	fmt.Println("Welcome to Go Programming!")

	// Demonstrate variables and basic types
	name := "John"
	age := 25
	fmt.Printf("Name: %s, Age: %d\n", name, age)

	// Demonstrate slices (dynamic arrays)
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("Numbers:", numbers)

	// Demonstrate a simple loop
	fmt.Println("\nCounting from 1 to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// Demonstrate struct and method
	person := Person{
		Name: "Alice",
		Age:  30,
	}
	person.SayHello()

	// Demonstrate time package
	fmt.Println("\nCurrent time:", time.Now().Format(time.RFC3339))
}
