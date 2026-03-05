package main

import (
	"fmt"
)

type Car struct {
	chassisNumber 	string
	OilType 		string
	nseats 			uint8
	OwnerID			string
}

func main() {
	car1 := Car{chassisNumber : "=asdsadsa"}

	fmt.Printf("chassisNumber: %s", car1.chassisNumber)
}
