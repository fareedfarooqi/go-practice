package main

import (
	"fmt"
	"time"
	"sync"
	"math/rand"
)

var dbData = [5]string{"id1", "id2", "id3", "id4", "id5"}

var MAX_CHICKEN_PRICE float32 = 5
var MAX_TOFU_PRICE float32 = 3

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

func process(c chan int) {
	defer close(c)

	for i := 0; i < 5; i++ {
		c <- i
	}
}

func dbCall(i int, results *[]string, waitGroup *sync.WaitGroup, mutex *sync.Mutex) {
	defer waitGroup.Done()
	var delayInSeconds int = 2
	time.Sleep(time.Duration(delayInSeconds) * time.Second)
	
	mutex.Lock()
	*results = append(*results, dbData[i])
	mutex.Unlock()

	fmt.Println("Sleep over...")
}