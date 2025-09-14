package main

import "fmt"

func main() {
	age := 27

	var agePointer *int

	agePointer = &age

	fmt.Println("Age:", *agePointer)

	getAdultYear(&age)

	fmt.Println("Adult Age:", age)
}

func getAdultYear(age *int) {
	// This is how you mutate teh value at the current pointer and update the new value.
	// return *age - 18
	*age = *age - 18
}
