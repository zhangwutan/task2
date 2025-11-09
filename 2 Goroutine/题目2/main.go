package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func taskDemo1() string {
	time.Sleep(1 * time.Second)
	return "taskDemo1"
}
func taskDemo2() string {
	time.Sleep(2 * time.Second)
	return "taskDemo2"
}
func taskDemo3() string {
	time.Sleep(3 * time.Second)
	return "taskDemo3"
}

type taskFunc func() string

func taskMng(taskList []taskFunc) {
	wg.Add(len(taskList))
	for _, oneFunc := range taskList {
		go func() {
			startTime := time.Now()
			ret := oneFunc()
			endTime := time.Now()
			fmt.Printf("task[%s], start at [%s], end at [%s], time spent [%d ms]\n",
				ret,
				startTime.Format("2006/01/02 15:04:05"),
				endTime.Format("2006/01/02 15:04:05"),
				endTime.Sub(startTime)/time.Millisecond)
			wg.Done()
		}()
	}
	wg.Wait()
}

func main() {
	taskMng([]taskFunc{taskDemo1, taskDemo2, taskDemo3})
}
