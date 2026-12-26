package main

import (
	"fmt"
	"time"
)

func main() {

	currentTime := time.Now()
	formatted := currentTime.Format("01/2006/02 Monday")
	fmt.Println(formatted)
}
