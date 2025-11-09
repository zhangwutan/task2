package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeId string
}

func (v Employee) PrintInfo() {
	fmt.Println("Name: ", v.Name)
	fmt.Println("Age: ", v.Age)
	fmt.Println("EmployeeId: ", v.EmployeeId)
}

func main() {
	tmp := Employee{}
	tmp.Name = "Tom"
	tmp.Age = 20
	tmp.EmployeeId = "1000"
	tmp.PrintInfo()
}
