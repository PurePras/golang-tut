package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode int
}
type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

func main() {
	// prashant := person{lastName: "Prashant", firstName: "Manhar"}
	// fmt.Println(prashant)

	// var alex person
	// alex.firstName = "PM"
	// fmt.Println(alex)
	// fmt.Printf("%+v", alex)
	jim := person{
		firstName: "jim",
		lastName:  "partt",
		contact:   contactInfo{email: "jim@gmail", zipCode: 12345},
	}
	// jimPointer := &jim
	// jimPointer.updateName("jimmy")
	// or
	jim.updateName("jimmy1")
	jim.print()
}
func (pointerToPerson *person) updateName(newFirstName string) {
	(*pointerToPerson).firstName = newFirstName
}
func (p person) print() {
	fmt.Printf("%+v", p)
}
