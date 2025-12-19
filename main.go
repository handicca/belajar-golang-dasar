package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")

	// Tipe data Number
	fmt.Println("\nTipe data Number:")
	fmt.Println("int =>", 10)
	fmt.Println("float =>", 3.14)

	// Tipe data Boolean
	fmt.Println("\nTipe data Boolean:")
	fmt.Println("true =>", true)
	fmt.Println("false =>", false)

	// Tipe data String
	fmt.Println("\nTipe data string:")
	fmt.Println("Go is the best")
	fmt.Println(len("go"))
	fmt.Println("Handicca"[1])

	// Variabel
	fmt.Println("\nVariable:")
	var name string
	name = "Handicca"
	fmt.Println(name)
	name = "Handika"
	fmt.Println(name)

	var age = 20
	fmt.Println("age:", age)

	studies := "Computer Science"
	fmt.Println("studies:", studies)

	var (
		firstName = "Handika"
		lastName  = "Syam"
	)
	fmt.Println("Full Name:", firstName, lastName)

	// Konstanta
	fmt.Println("\nConstant:")
	const birthYear = 2004
	fmt.Println("Birth Year:", birthYear)
}
