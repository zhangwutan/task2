package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Permeter() float64
}

type Rectangle struct {
	weight int
	height int
}

func (v Rectangle) Area() float64 {
	return float64(v.weight * v.height)
}

func (v Rectangle) Permeter() float64 {
	return float64(2 * (v.weight + v.height))
}

type Circle struct {
	r int
}

func (v Circle) Area() float64 {
	return math.Pi * math.Pow(float64(v.r), 2)
}

func (v Circle) Permeter() float64 {
	return 2.0 * math.Pi * float64(v.r)
}

func main() {
	shape1 := Rectangle{weight: 1, height: 2}
	shape2 := Circle{r: 3}

	fmt.Println(shape1.Area())
	fmt.Println(shape1.Permeter())
	fmt.Println(shape2.Area())
	fmt.Println(shape2.Permeter())
}
