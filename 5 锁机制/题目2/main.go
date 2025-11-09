package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

func taskAdd(val *int32) {
	for i := 0; i < 1000; i++ {
		atomic.AddInt32(val, 1)
	}
}

func main() {
	val := int32(0)
	for i := 0; i < 10; i++ {
		go taskAdd(&val)
	}
	time.Sleep(500 * time.Millisecond)
	fmt.Println("val: ", val)
}
