package main

import "fmt"

func add(a, b int) int {
	return a + b
}
func main() {
	data := add(10, 20)
	fmt.Println("thjis is the start")
	// multiple defer result in what? they result in lifo stack commands so accordingly they are executed just before the main func
	defer fmt.Println("this is the data:", data)
	defer fmt.Println("this is the middle")
	fmt.Println("this is the end")
}
