# Learning GO

## 1. Statically Typed Language

- GO is a statically typed language --> so we explicitly declare variable types or they must be inferred.
- These types **cannot** change afterwards (at least without type conversions), i.e., `n = 1` or `n = "one"`.

## 2. Strongly Typed Language

- For example, in **GO**, we cannot add a _string_ and an \*integer together, i.e., this is **not** possible.

```go
a = 1
b = "two"
c = a + b
```

GO being a statically and strongly typed language means that it has certain advantages such as
the compiler being able to do more thorough checking of our code for errors and forces us to fix
bugs before we can even execute oour program. We also get better code completion and hinting when
developing as it is more clear in **GO** what each variable is.

## 3. GO is Compiled

Our code is compiled into machine-code, which produces a binary file which can be ran as a standalone
program. This is different to languages like **Python** which use an interpreter. These translate the
code line by line as the code is running which does introduce some overhead which can make the execution
much slower as compared to computing a pre-compiled binary file like with **GO**.

## 4. Fast Compile Time

The compilation time itself is very fast.

## 5. Built In Concurrency

No special packages or work arounds to get parallelism working in GO as this is built in to the
language which is done through **Goroutines**.

## 6. Simplicity

This is the design philosophy of **GO** where you can do a lot of things writing less lines of code.
It also has garbage collection which automatically frees up unused memory so we don't manage it ourself.

---

## Packages and Modules

A package is just a folder that contains a collection of **GO** files, then a collection of these
packages is known as a module. When we initialise a project, we are really initialising a new module.

**In GO, each folder is usually one package.** For example:

```bash
cmd/tutorial/1
    main.go
```

Inside the `main.go` it says `package main` and this jsut means the folder `cmd/tutorial_1` contains a package called `main`. A package is basically a group of `.go` files in the same folder that compile together.

`go mod init {name_of_module}`

Usually the `name_of_module` is named to be it's location in the github repository.

The `go.mod` file contains the name of our module as well has the **GO** version we are using. If we start installing external modules in our project that other people have created, it will have those present in this file as well it's version.

Every **GO** file is part of a package, and we identify the package that it belongs to at the top of the file by typing `package {name_of_package}`. This name must be same for all files in this folder.

But, `package main`, here `main` is a special package name that tells the compiler to look for the entry point function here, i.e., creating an executable the compiler needs to know where the program should start from and it will look for a function named `main` in this package which serves as the first thing that gets executed in our program.

---

## Compile Command

`go build cmd/tutorial_1/main.go`

## Run Command

This runs the program from root directory as the command from above gives the compiler the `main.go` file from that folder and then compiles it and places the executable in the root folder where `go.mod` is present.

`./main`

The command below **compiles** the code and also **runs** it all ine one command unlike above where we compiled then ran.

`go run cmd/tutorial_1/main.go`

---

## Basic Data Types in GO

To declare a variable we use the `var` keyword, the name of it, then the type, i.e.,

```go
var intNum int
```

GO does set default values for our variables wwhere the default value depends on it's type. For an `int` the default value is `0`.
So default value for all `int`, and `float` (different sizes too), and `rune` is `0`. For `string` the default value is `''`. For `bool` the default value is `false`.

We can omit the type when declaring our variable as long as we write the value right away. This allows the type to be inferred.

```go
var myVar = "hi
```

We could go a step further and write

```go
myVar := "hi"
```

We can also initialise multiple variables at once.

```go
var var1, var2 int = 1, 2
var var1, var2 = 1, 2
var1, var2 := 1, 2
```

Adding the type is good practice when it is not obvious.

### 1. Int and Float

So `int` is a basic built-in type in GO signifying that the `intNum` stores an integer. In GO, we must use every variable we declare --> part of GO's simplicity and design philosophy. There is also:

- `int8`
- `int16`
- `int32`
- `int64`

These are used to specify how many bits or how much memory we want to use to store our number. An `int` will default to 32 or 64 bits depending on our system architecture. There are also unsigned bits with same sizes `uint64` etc, but they only store positive integers.

There are also `float32` OR `float64` data types too. Most floating-point decimal numbers won't be stored precisely on our computers. For example `float32 = 12345678.9` is stored as `123456789.0000000`. This is machine dependent though.

It is best to the appropriate int/float size type for example for storing the red in RGB, it is best to use `int8`.

For arithmetic operations, we cannot perform operations on mixed types like adding an int to a float. To add different types we must explicitly cast one to the other type.

Integer division results in an integer, and the result is **rounded down**. So `3 / 2 = 1`. To get the remainder we use `%`.

## 2. String

We can use double quotes or back quotes to represent the string.

```go
var myString1 string = "Hello World"
var myString2 string = `Hello World`
```

With back quotes we can format the string however we want it.

```go
var myString3 string = `Hello
World`
```

We can also concatenate them using `+`. Go uses UTF-8 encoding.

Strings are UTF-8 encoded. So in résumé, the two 'é' are actually two bytes long and the other characters are one byte. Range in a for loop actually correctly decodes and gives us 233 for é but an indexation would only give the byte it represents.

A takeaway from this is that when you are dealing with strings in GO, we are dealing with a value whose underlying representation is an array of bytes. So that's why taking the length of a string is it's length in the number of bytes i.e., for `résumé` length is 8 not 6 because the length is an 8 byte array.

Strings are immutable and cannot be modified once created.

## 3. Rune

Rune's are another data type in GO and represent characters. So if we use a single quote we have a rune

```go
var myRune rune = 'a'
```

Technically a rune is an alias for `int32`

Runes are just unicode point numbers which represent the character. So:

```go
var myString = []rune("résumé") // [114, 233, 115, 117, 109, 233]
```

## 4. Boolean

These can be either `true` or `false`

```go
var myTrueBoolean bool = true
var myFalseBoolean bool = false
```

## Const

Constants are an alternative to variables. Everything said above about `var` apply to `const`, except that we can NOT change their value once it is created.

```go
const constOne string = "Hello World
```

We cannot just declare a random `const` without a value. It must explicitly be given a value.

---

## 1. Functions

Functions can return no value, one value or multiple values:

```go

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) int {
	var result int = numerator / denominator
	return result
}

func intDivisionAndRemainder(numerator int, denominator int) (int, int) {
    var result = numerator / denominator
    var remainder = numerator % denominator
    return result, remainder
}
```

But if we divide by zero, the compiler throws a runtime integer divide by zero
error. A design pattern in GO is that if your function can encounter errors to
have a return type of `error` along with the values you are returning.

The default value of `error` is `nil`.

```go
var err error
```

## 2. Equality -- AND -- OR

TO check for equality:

- `==`
- `!=`

For AND and OR:

- `&&`
- `||`

GO will only execute the checks it needs to and ignore the rest like with `if 1 == 1 || 2 == 2`.

---

## []Arrays

An array is a fixed length collection of data all of which are the same type which is indexable and stored in contiguous memory locations. Length of the array cannot be changed after it is initialised.

So below `intArr` stores three elements of type `int32`. So default values here are `0`. Since an `int32` is 4 bytes of memory (1 byte = 8 bits), then the `intArr` below stores 3 elements so GO allocates 12 bytes of contiguous memory.

```go
var intArr [3]int32 // [0, 0, 0]
fmt.Println(intArr[0]) // Accesses first element
fmt.Println(intArr[1:3]) // This is a slice and accesses second and third elements.

intArr[1] = 123 // [0, 123, 0]
```

Or we could immediately initialise the array.

```go
var intArr [3]int32 = [3]int32{1, 2, 3}

intArr := [3]int32{1, 2, 3}

intArr := [...]int32{1, 2, 3} // Makes compiler infer the size.
```

## Slices

Slices wrap arrays to give more general, powerful, and convenient interface to sequences of data. So under the hood slices are just arrays with some additional functionality. By omitting the length value we have a slice.

```go
var intSlice []int32 = []int32{4 ,5, 6}

intSlice = append(intSlice, 7) // Returns a new slice with the element appended.
```

Unlike arrays we can add values to the slice using the `append` function.

We can also append multiple values using a spread operator `...`.

```go
var intSlice2 []int32 = []int32{8, 9}
intSlice = append(intSlice, intSlice2...) // [4, 5, 6, 7, 8, 9]
```

Another way to make a splice is using the `make` function. It takes in the type, the length and capacity for slice.

```go
var intSlice3 []int32 = make([]int32, 3, 8)
```

## Maps

A map is a set of key value pairs where you can look up a value by it's key. Below `key` is of type string and value is of type `uint8`.

```go
var myMap map[string]uint8 = make(map[string]uint8)

// Or declare it as
myMap := make(map[string]uint8)

// OR
myMap := map[string]uint8{}

// Or initialise map with values
var myMap2 = map[string]uint8{"Alex": 23, "Sarah": 45}
fmt.Println(myMap["Alex"])
```

Maps always return some kind of value such as for above map if we put in key "Jake" then it outputs default value of `0`.

Maps do return an optional second value which is a `bool`. This is returned as `true` if it is in the map, otherwise if it is not in the map `false` is returned.

```go
nameToAgeMap := map[string]uint8{"Alex": 32, "Sam": 54}

var age, ok = nameToAgeMap["Leon"]

if ok {
    fmt.Println("The age is %v", age)
} else {
    fmt.Println("Invalid name")
}
```

To delete a value from a map we do what is shown below. It deletes by reference so no value is given.

```go
delete(myMap2, "Alex")
```

No order is preserved when looping over a map. To loop over a map:

```go
for name, age := range myMap2 {
	fmt.Printf("Name: %v and age: %v\n", name, age)
}
```

## Loops

We can loop over arrays and slices as follows below where `i` is the index and `v` is the value.

```go
for i, v := range intArr {
    fmt.Printf("Index: %v, Value: %v\n", i, v)
}
```

There are no while loops in GO, but we can achieve a similar functionality.

```go
var i int = 0

for i < 10 {
    fmt.Println(i)
    i = i + 1
}
```

---

## Structs

To create a struct we use the `type` keyword, followed by it's name and then `struct`. Structs can hold a mixed-type in the form of fields which we can define by name. The default values are set based on types inside struct.

```go
type gasEngine struct {
    mpg uint8
    gallons uint8
}

var myEngine gasEngine = gasEngine{mpg: 25, gallons: 15}

// OR we can write
var myEngine2 gasEngine = gasEngine{25, 15}

// We can set values as
myEngine2.gallons = 20

func (e gasEngine) mileLeft() uint8 {
	return e.gallons * e.mpg
}
```

We can also declare anonymous structs where we are not defining a named type like we did above. With an anonymous struct we have to define it and initialise it in the same location. This is not reusable.

```go
var myEngine gasEngine = struct {
    mpg uint8
    gallons uint8
}
```

Structs also have the concept of methods. These are functions which are directly tied to the struct and have access to the struct instance itself.

## Interfaces

Before we had:

```go
type gasEngine struct {
	mpg       uint8
	gallons   uint8
	ownerInfo owner
}

type electricEngine struct {
	mpkwh uint8
	kwh   uint8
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
```

Problem is `canMakeIt` is too restricted to just `gasEngine` type. To make it flexible to allow it to take instances of `electricEngine` type we can leverage an interface as follows.

```go
type engine interface {
    mileLeft() uint8
}

func canMakeIt(engine gasEngine, miles uint8) {
	if miles <= e.mileLeft() {
		fmt.Println("You can make it there!")
	} else {
		fmt.Println("Need to fuel up first!")
	}
}
```

---

## Pointers

Pointers are a special type which store memory location rather than values like integers or floats.

```go
// Variable 'p' will hold the memory address of an `int32' value.
var p *int32 // Initially 'nil' as it points to nothing. So it has no address assigned to it in which to store an 'int32' value.

var i int32

var p2 *int32 = new(int32) // Gives back a free memory location which is 32 bits wide.
```

Pointers still share a lot in common with regular variables. They still have a memory address themself and they store a value at that address.

```go
var  p* int32 = new(int32)
fmt.Printf("The value p points to is: %v", *p) // *p derefernces it and gets a value.

*p = 10 // Changes value from 0 to 10
```

Make sure pointer is NOT `nil` and is assigned an address before trying to give it a value.

We can also create a pointer from the address of another variable using `&` symbol.

```go
var p *int32 = new(int32)
var i int32

p = &i // Stores memory address location of the 'i' variable now.

var k int32 = 2
i = k // '2' is copied from 'k' into 'i'. So two separate copies.
```

So the `&` here means we want the memory address of the variable **NOT** it's value. So above `p` and `i` reference the same `int32` value in memory.

Under the hood slices contain a pointer to an underlying array. With slices we are copying pointers when we do below. So both variables refer to the data.

```go
var slice = []int32{1, 2, 3}
var sliceCopy = slice
sliceCopy[2] = 4

fmt.Println(slice) // Output: [1, 2, 4]
fmt.Println(sliceCopy) // Output: [1, 2, 4]
```

Pointers are really useful when passing in large parameters, so that we don't create copies of data everytime we call a function wasting time and memory. Instead, we can just pass a pointer to the data. So when using a pointer such as below values change in original array too as the pointer points to the original memory location of where values are stored.

```go
// BAD -- Two Copies of Data
// Both result and thing1 are pointing to the DIFFERENT arrays.

var thing1 = [5]float64{1, 2, 3, 4, 5}
var result [5]float64 = square(thing1)

func square(thing2 [5]float64) [5]float64 {
    fmt.Printf("The memory location of the thing2 array is %p\n", &thing2)

    for i := range thing2 {
        thing2[i] = thing2[i] * thing2[i]
    }

    return thing2
}
```

```go
// GOOD -- both point to the SAME array
// Both result and thing1 are pointing to the same array.

var thing1 = [5]float64{1, 2, 3, 4, 5}
var result [5]float64 = square(&thing1)

func square(thing2 *[5]float64) [5]float64 {
    fmt.Printf("The memory location of the thing2 array is %p\n", thing2)

    for i := range thing2 {
        thing2[i] = thing2[i] * thing2[i]
    }

    return *thing2
}
```

---

## Goroutines

Goroutines are a way to launch multiple functions and have them execute concurrently. Concurrency != parallel execution.

**Concurrency:** Concurrency means that we have **multiple** tasks in progress at the same time.

One way to achieve this is to jump back and forth between working on one task to another.

Let's say task1 involves a `dbCall` which takes 3 seconds to return data. In concurrent programming, while we wait for the database to respond, the CPU can move on to working on task2 in the meantime. Then when we get a response maybe we move back to finish task1, then maybe we move back again to finish task2.

Another way to view concurrency is through parallel execution. Instead of having one CPU core working on these two tasks, we can have two CPU cores work on these tasks. Then there execution can happen simultaneously. So the execution is still concurrent because we still have multiple tasks in progress at the same time, but also these tasks are running in parallel.

So as we see from two examples above, our program may be running concurrently, it may not be executing tasks in parallel. In practice in GO, we do achieve some level of parallel execution using Goroutines as long as we have a multi-core CPU.

We add `go` keyword in front of the function we want to run concurrently. So below it is `dbCall(i)`. So now our program will NOT wait for this function to complete, rather it will keep moving on to the next step in the loop. We need a wait group so that the function doesn't just immediately exit after spawning the tasks in background. We need it to wait for them to finish. So we can use wait groups. Wait groups are simply counters. Whenever we spawn a goroutine we make sure to add it to the counter like `wg.Add(1)`. Inside the function we call the `wg.Done()` method, and this decrements the counter. Finally at the end we call the `wg.Wait()` method which waits for the counter to go back down to 0, meaning all tasks have completed and rest of the code will execute.

```go
import (
    "fmt"
    "math/rand"
    "time"
    "sync" // For wait groups
)

var wg = sync.WaitGroup{}
var dbData = []string{"id1", "id2", "id3", "id4", "id5"}

func main() {
    t0 := time.Now()

    for i := 0; i < len(dbData); i++ {
        wg.Add(1)
        go dbCall(i)
    }

    wg.Wait()

    fmt.Printf("\nTotal execution time: %v\n", time.Since(t0))
}

func dbCall(i int) {
    var delay float32 = rand.Float32() * 2000 // Adds 2 second delay
    time.Sleep(time.Duration(delay) * time.Millisecond)
    fmt.Println("The result from the database is: ", dbData[i])
    wg.Done()
}
```

BUT, when you have multiple threads modifying the same memory location (like writing to an array) at the same time we can get some unexpected results like missing data. Instead we can use a `mutex` to control the writing to our shared resource (like a slice) in a way that makes it safe in a concurrent program like ours. The two main methods are `m.Lock()` and `m.Unlock()` and we place them around our code that access the same resource (such as a slice). What happens here is that when a goroutine reaches this lock method a check is performed to see if a lock is already been set by another goroutine. If it has, it will wait here until the lock is released and then set the lock itself. Once it is done tinkering with our results slice, the lock is released again with the `m.Unlock()` method and the other goroutines can obtain the lock as needed.

```go
import (
    "fmt"
    "math/rand"
    "time"
    "sync" // For wait groups
)

var m = sync.Mutex{}
var wg = sync.WaitGroup{}
var dbData = []string{"id1", "id2", "id3", "id4", "id5"}
var results = []string{}

func main() {
    t0 := time.Now()

    for i := 0; i < len(dbData); i++ {
        wg.Add(1)
        go dbCall(i)
    }

    wg.Wait()

    fmt.Printf("\nTotal execution time: %v\n", time.Since(t0))
    fmt.Printf("\nThe results are %v\n", results)
}

func dbCall(i int) {
    var delay float32 = 2000 // Adds 2 second delay
    time.Sleep(time.Duration(delay) * time.Millisecond)
    fmt.Println("The result from the database is: ", dbData[i])

    m.Lock()
    results = append(results, dbData[i])
    m.Unlock()
    wg.Done()
}
```

A downside of a mutex is that it completely locks out other goroutines to accessing our results slice. GO also provides a read/write mutex `sync.RWMutex{}`. It provides the saame functionality as earlier with same methods, but now we also have a `mRLock()` and `m.RUnlock()` (read lock and read unlock) methods.

## Channels

At a high level, we can think of channels as a way to enable goroutines to pass around information. Features of channels include:

- They hold data, for example, an `int` or `slice`, or anything else.
- They are thread safe, i.e., we avoid data races when reading and writing from memory.
- We can listen when data is added or removed from a channel and we can block code execution until one of these events happens.

To initialise:

```go
var c = make(chan int) // This channel holds only one single value.
c <- 1 // Special syntax to add 1 to this channel
var i = <- c // Retrieve value from channel --> 1 gets popped out of channel and put into a local variable i. Note that the channel is now empty.
```

We can think of a channel as containing an underlying array i.e.,

```json
c : [1]
```

In the case above, we have what is called as an unbuffered channel which only has enough room for one value. For the code below

```go
var c = make(chan int)
c <- 1
var i = <- c
fmt.Println(i)
```

We get an error:

```bash
fatal error: all goroutines are asleep - deadlock!
```

So for the error above we must understand that when we write to an ubuffered channel via `c <- 1`, the code will block until something else reads from it, in effect we will be waiting forever unable to reach the line `var i = <- c` where we actually read from the channel. This is why we get that error.

Channels work nicely with goroutines. Note before exiting a process we can close the channel `close(c)`. This notifies any other process using this channel that we are done and our main function will break out of the loop and exit.

```go
func main() {
	var c = make(chan int)
	go process(c)

	for i := range c {
		fmt.Println(i)
	}
}

func process(c chan int) {
	defer close(c)

	for i := 0; i < 5; i++ {
		c <- i
	}
}
```

When we run the code with a regular channel note that the process function stays active until the main function is done with the channel. But there really is no need for the process function to hang around, it can finish it's work quickly and exit and let the main function do it's thing. By using a buffer of 5, the process() function can add upto 5 value in the channel without having to wait for the main() function to make room in the channel by popping out a value.

For **Buffer Channels**, these are similar to unbuffered channels, however, we can store multiple values in the channel at the same time like `c : [1, 2, 3]`.

```go
var c = make(chan int, 5) // Make buffered channel with 5 spaces.
```

```go
func main() {
	var c = make(chan int, 5)
	go process(c)

	for i := range c {
		fmt.Println(i)
	}
}

func process(c chan int) {
	defer close(c)

	for i := 0; i < 5; i++ {
		c <- i
	}
}
```

More realistic program below. Program below that mocks checking for sales on chicken fingers at Walmart, Costco and Wholefoods. If it finds a sale it will send us a text message, which notifies us of the sale. There are 3 goroutines running at the same time checking these 3 websites.

```go

var MAX_CHICKEN_PRICE float32 = 5

func main() {
    var chickenChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "wholefoods.com"}

	for i := range websites {
		go checkChickenPrices(websites[i], chickenChannel)
	}

	sendMessage(chickenChannel)
}

func checkChickenPrices(website string, chickenChannel chan string) {
	// For loop which every second checks website for price of chicken and if it is
	// below our threshold it will set our value of the channel to the website.

	for {
		time.Sleep(1 * time.Second)
		var chickenPrice = rand.Float32() * 20

		if chickenPrice <= MAX_CHICKEN_PRICE {
			chickenChannel <- website
			break
		}
	}
}

func sendMessage(chickenChannel chan string) {
	fmt.Printf("\nFound a deal on chicken at %s", <- chickenChannel)
}
```

Select statements are like if statements but for channels. What happens is that if we receive a message from the chicken channel we set the variable website to the value in the channel (the channel then empties out). Otherwise we execute the second statement.

```go
var MAX_CHICKEN_PRICE float32 = 5
var MAX_TOFU_PRICE float32 = 3

func main() {
	var chickenChannel = make(chan string)
	var tofuChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "wholefoods.com"}

	for i := range websites {
		go checkChickenPrices(websites[i], chickenChannel)
		go checkTofuPrices(websites[i], tofuChannel)
	}

	sendMessage(chickenChannel, tofuChannel)
}

func checkChickenPrices(website string, chickenChannel chan string) {
	// For loop which every second checks website for price of chicken and if it is
	// below our threshold it will set our value of the channel to the website.

	for {
		time.Sleep(1 * time.Second)
		var chickenPrice = rand.Float32() * 20

		if chickenPrice <= MAX_CHICKEN_PRICE {
			chickenChannel <- website
			break
		}
	}
}

func checkTofuPrices(website string, tofuChannel chan string) {
	for {
		time.Sleep(1 * time.Second)
		var tofuPrice = rand.Float32() * 20

		if tofuPrice <= MAX_TOFU_PRICE {
			tofuChannel <- website
		}
	}
}

func sendMessage(chickenChannel chan string, tofuChannel chan string) {
	select {
	case website := <- chickenChannel:
		fmt.Printf("\nFound a deal on chicken at %s", website)
	case website := <- tofuChannel:
		fmt.Printf("\nFound a deal on tofu at %v", website)
	}
}


```

---

## Generics

First observe the problem below. The functions generally have the same code. So it would be nice not to repeat this much code. This is where generics come in.

```go
func main() {
	/*var results []string
	var waitGroup sync.WaitGroup
	var mutex sync.Mutex

	for i := range dbData {
		waitGroup.Add(1)
		go dbCall(i, &results, &waitGroup, &mutex)
	}

	waitGroup.Wait()

	fmt.Printf("The results are: %v\n", results)*/

	/*var chickenChannel = make(chan string)
	var tofuChannel = make(chan string)
	var websites = []string{"walmart.com", "costco.com", "wholefoods.com"}

	for i := range websites {
		go checkChickenPrices(websites[i], chickenChannel)
		go checkTofuPrices(websites[i], tofuChannel)
	}

	sendMessage(chickenChannel, tofuChannel)*/

	var intSlice = []int{1, 2, 3}
	fmt.Println(sumIntSlice(intSlice))

	var float32Slice = []float32{1, 2, 3}
	fmt.Println(sumFloat32Slice(float32Slice))

	var float64Slice = []float64{1, 2, 3}
	fmt.Println(sumFloat64Slice(float64Slice))

}

func sumIntSlice(slice []int) int {
	var sum int
	for _, v := range slice {
		sum += v
	}
	return sum
}

func sumFloat32Slice(slice []float32) float32 {
	var sum float32
	for _, v := range slice {
		sum += v
	}
	return sum
}

func sumFloat64Slice(slice []float64) float64 {
	var sum float64
	for _, v := range slice {
		sum += v
	}
	return sum
}
```

So to fix the problem above, as said before by using generics. So we can think of generics here as a way of allowing a function to receive additional parameters within the square brackets, i.e., `[T int | float32 | float64 ]`, except instead of a value we are passing in a type. Everywhere where have the letter `T` we can replace it with whatever the caller passed, i.e., int.

```go
func main() {
	var intSlice = []int{1, 2, 3}
	fmt.Println(sumSlice[int](intSlice))

	var float32Slice = []float32{1, 2, 3}
	fmt.Println(sumSlice[float32](float32Slice))
}

func sumSlice[T int | float32 | float64](slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
}
```

There is also the `any` type which we can use in certain situations with generics as well. We can't use `any` for the `sumSlice()` function as some types like booleans cannot be added together. We can use it for example below:

```go
func isEmpty[T any](slice []T) bool {
    return len(slice) == 0
}
```

Generics can also be used with struct types.

```go
type car [T gasEngine | electricEngine] struct {
    carMake string
    carModel string
    engine T
}

var gasCar = car[gasEngine] {
    carMake: "Honda",
    carModel: "Civic",
    engine: gasEngine {
        gallons: 12.4,
        mpg: 40,
    },
}
```
