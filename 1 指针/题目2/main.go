package main

import "fmt"

func sliceOp(nums []int) {
	for index := range nums {
		nums[index] *= 2
	}
}
func main() {
	val := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(val)
	sliceOp(val)
	fmt.Println(val)
}
