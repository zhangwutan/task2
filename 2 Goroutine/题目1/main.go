package main

import (
	"fmt"
	"sync"
)

var wg sync.WaitGroup

func printOddNum(max int) {
	for i := 1; i < max; i += 2 {
		fmt.Println("oddNum: ", i)
	}
	wg.Done()
}

func printEvenNum(max int) {
	for i := 0; i < max; i += 2 {
		fmt.Println("evenNum: ", i)
	}
	wg.Done()
}

func main() {
	wg.Add(2)
	go printOddNum(10)
	go printEvenNum(10)
	wg.Wait()
}
