package main

import (
	"errors"
	"fmt"
)

type gasEngine struct {
	mpg       uint8
	gallons   uint8
	ownerInfo owner
}

type electricEngine struct {
	mpkwh uint8
	kwh   uint8
}

type owner struct {
	name string
}

type engine interface {
	mileLeft() uint8 // Method signature
}

func main() {
	var intNum int
	fmt.Println(intNum)

	// float64 and float32
	var floatNum float64 = 12345678.9
	fmt.Println(floatNum)

	var floatNum32 float32 = 10.1
	var intNum32 int32 = 2
	// NOT ALLOWED: var result float32 = floatNum32 + intNum32

	var result = floatNum32 + float32(intNum32)
	fmt.Println(result)

	var intNum1 int = 3
	var intNum2 int = 2
	fmt.Println(intNum1 / intNum2)
	fmt.Println(intNum1 % intNum2)

	var myString string = "Hello World"
	fmt.Println(myString)

	var myString2 string = "Hello" + "    " + "World"
	fmt.Println(myString2)

	// rune

	var myBool bool = true
	fmt.Println(myBool)

	var1, var2 := 1, 2
	fmt.Println(var1 + var2)

	const myString4 string = "Hello World"
	fmt.Println(myString4)

	printMe("Hello")
	fmt.Println(intDivision(6, 3))
	var result2, remainder, err = intDivisionAndRemainder(1, 1)

	if err != nil {
		fmt.Printf(err.Error())
	} else if remainder == 0 {
		fmt.Printf("The result of the integer division is %v\n", remainder)
	} else {
		fmt.Printf("The result of the integer division is %v with remainder %v\n", result, remainder)
	}

	var result3, remainder2, err2 = intDivisionAndRemainder(2, 1)
	switch {
	case err2 != nil:
		fmt.Printf(err.Error())
	case remainder2 == 0:
		fmt.Printf("The result of the integer division is %v\n", remainder2)
	default:
		fmt.Printf("The result of the integer division is %v with remainder %v\n", result3, remainder2)
	}

	switch remainder {
	case 0:
		fmt.Printf("The division was exact")
	case 1, 2:
		fmt.Printf("The division was close")
	}

	fmt.Printf("The result of the integer division is %v with remainder %v\n", result2, remainder)

	var intArr [3]int32
	fmt.Println(intArr)
	fmt.Println(&intArr[0]) // Prints out memory location for element.
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])

	intArr2 := [3]int32{1, 2, 3}
	fmt.Println(intArr2)

	var intSlice []int32 = []int32{4, 5, 6}
	fmt.Println(intSlice)
	intSlice = append(intSlice, 7)
	fmt.Println(intSlice)

	var intSlice2 []int32 = []int32{8, 9}
	intSlice = append(intSlice, intSlice2...)
	fmt.Println(intSlice)

	var intSlice3 []int32 = make([]int32, 3, 8)
	fmt.Println(intSlice3)

	nameToAgeMap := map[string]uint8{"Alex": 32, "Sam": 54}

	age, ok := nameToAgeMap["Leon"]

	if ok {
		fmt.Printf("The age is %v", age)
	} else {
		fmt.Println("Invalid name")
	}

	for name, age := range nameToAgeMap {
		fmt.Printf("Name: %v and age: %v\n", name, age)
	}

	for i, v := range intArr {
		fmt.Printf("Index: %v, Value: %v\n", i, v)
	}

	var i int = 0

	for i < 10 {
		if i >= 10 {
			break
		}
		fmt.Println(i)
		i = i + 1
	}

	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	var myEngine gasEngine = gasEngine{8, 15, owner{"Alex"}}
	fmt.Println(myEngine.mpg, myEngine.gallons, myEngine.ownerInfo.name)
	fmt.Printf("Total miles left in tank: %v", myEngine.mileLeft())

	var p *int32 = new(int32)
	fmt.Printf("The value p points to is: %v\n", *p)
	*p = 10
	fmt.Printf("The value p points to is: %v\n", *p)
}

func (e gasEngine) mileLeft() uint8 {
	return e.gallons * e.mpg
}

func (e electricEngine) mileLeft() uint8 {
	return e.kwh * e.mpkwh
}

func canMakeIt(e gasEngine, miles uint8) {
	if miles <= e.mileLeft() {
		fmt.Println("You can make it there!")
	} else {
		fmt.Println("Need to fuel up first!")
	}
}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) int {
	var result int = numerator / denominator
	return result
}

func intDivisionAndRemainder(numerator int, denominator int) (int, int, error) {
	var err error

	if denominator == 0 {
		err = errors.New("Cannot Divide by Zero")
		return 0, 0, err
	}
	var result = numerator / denominator
	var remainder = numerator % denominator
	return result, remainder, err
}
