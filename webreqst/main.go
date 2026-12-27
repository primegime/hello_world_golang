package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	fmt.Println("learning web services")
	res, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("error making the request", err)
		return
	}
	//resource management is very important in go lang
	//reading the res body
	data, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if err != nil {
		fmt.Println("error reading the response body", err)
		return
	}
	//readll always returns the bytes (slice ) so you need to get the string(data) to get the actual data 
	//stored as string in here
	fmt.Println(string(data))

}
