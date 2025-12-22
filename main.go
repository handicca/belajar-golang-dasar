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

	// Konversi Tipe Data - Casting
	fmt.Println("\nType Casting:")
	var nilai32 int32 = 32768
	var nilai64 int64 = int64(nilai32)
	// var nilai16 int16 = int16(nilai32) // Akan error karena melebihi batas tipe data
	fmt.Println("nilai32:", nilai32)
	fmt.Println("nilai64:", nilai64)

	var fullName = "Handika Syam"
	var a = fullName[1]
	var aString = string(a)
	fmt.Println(aString)

	// Type Declaration
	fmt.Println("\nType Declaration:")
	type NoKTP string
	var KTPHandika NoKTP = "1123213211322"
	var contoh string = "23232323233"
	var KTPContoh NoKTP = NoKTP(contoh)
	fmt.Println("No KTP Handika:", KTPHandika)
	fmt.Println("No KTP Contoh:", KTPContoh)

	// Math Operations
	fmt.Println("\nMath Operations:")
	var a1 = 10
	var b1 = 3
	fmt.Println("a1 + b1 =", a1+b1)
	fmt.Println("a1 - b1 =", a1-b1)
	fmt.Println("a1 * b1 =", a1*b1)
	fmt.Println("a1 / b1 =", a1/b1)
	fmt.Println("a1 % b1 =", a1%b1)

	// Augmented Assignment
	fmt.Println("\nAugmented Assignment:")
	var a2 = 10
	a2 += 10
	fmt.Println("a2 after a2 += 10:", a2)
	a2 -= 5
	fmt.Println("a2 after a2 -= 5:", a2)
	a2 *= 2
	fmt.Println("a2 after a2 *= 2:", a2)
	a2 /= 3
	fmt.Println("a2 after a2 /= 3:", a2)
	a2 %= 4
	fmt.Println("a2 after a2 %= 4:", a2)

	// Unary Operator
	fmt.Println("\nUnary Operator:")
	var a3 = 10
	a3++
	fmt.Println("a3 after a3++:", a3)
	a3--
	fmt.Println("a3 after a3--:", a3)

	var negative = -100
	var positive = +100
	fmt.Println("negative:", negative)
	fmt.Println("positive:", positive)

	// Operator Perbandingan
	fmt.Println("\nComparison Operators:")
	var a4 = 10
	var b4 = 20
	fmt.Println("a4 == b4:", a4 == b4)
	fmt.Println("a4 != b4:", a4 != b4)
	fmt.Println("a4 < b4:", a4 < b4)
	fmt.Println("a4 > b4:", a4 > b4)
	fmt.Println("a4 <= b4:", a4 <= b4)
	fmt.Println("a4 >= b4:", a4 >= b4)

	// Operator Logika
	fmt.Println("\nLogical Operators")
	fmt.Println("true && false:", true && false)
	fmt.Println("true || false:", true || false)
	fmt.Println("!true:", !true)

	// Tipe Data Array
	fmt.Println("\nArray Type Data:")
	var names [3]string
	names[0] = "Eleanor"
	names[1] = "D"
	names[2] = "Edelweiss"
	fmt.Println("Names:", names)
	fmt.Println("First Name:", names[0])
	fmt.Println("Array Length:", len(names))

	// Membuat Array secara langsung
	var values = [3]int{10, 20, 30}
	fmt.Println("Values:", values)

	// Array tanpa deklarasi panjang (length)
	var fruits = [...]string{"Apple", "Banana", "Cherry"}
	fmt.Println("Fruits:", fruits)
}
