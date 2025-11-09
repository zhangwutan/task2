package main

import "fmt"

func Add10(val *int) {
	*val += 10
}
func main() {
	val := 1
	fmt.Println(val)
	Add10(&val)
	fmt.Println(val)
}
