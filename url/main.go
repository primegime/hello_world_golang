package main

import (
	"fmt"
	"net/url"
)

func main() {

	fmt.Println("Learning Url")
	myurl := "https://jsonplaceholder.typicode.com/posts/1"
	fmt.Printf("type of url : %T\n", myurl)

	parsedURL, err := url.Parse(myurl)
	if err != nil {
		fmt.Println("error parsing url", err)
		return
	}
	// if once parsed as url, then differnet parts and components of url can be accessed and broken apart and analyzed
	fmt.Printf("type of url : %T\n", parsedURL)
	fmt.Println("Parsed URL:", parsedURL)
	fmt.Println("Scheme", parsedURL.Scheme)
	fmt.Println("Host: ", parsedURL.Host)
	fmt.Println("Path: ", parsedURL.Path)
}
