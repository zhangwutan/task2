package main

import (
	"fmt"
	"sync"
	"time"
)

func taskAdd(val *int, mutex *sync.Mutex) {
	for i := 0; i < 1000; i++ {
		mutex.Lock()
		*val++
		mutex.Unlock()
	}
}

func main() {
	mutex := sync.Mutex{}
	val := 0
	for i := 0; i < 10; i++ {
		go taskAdd(&val, &mutex)
	}
	time.Sleep(500 * time.Millisecond)
	fmt.Println("val: ", val)
}
