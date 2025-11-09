package main

import (
	"fmt"
	"time"
)

func task1(ch chan<- int) {
	for i := 0; i < 10; i++ {
		fmt.Println("task1 send: ", i)
		ch <- i
	}
}

func task2(ch <-chan int) {
	for val := range ch {
		fmt.Println("task2 get: ", val)
	}
}

func main() {
	ch := make(chan int, 10)
	go task1(ch)
	go task2(ch)
	time.Sleep(500 * time.Millisecond)
	close(ch)
}
