package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Posts struct {
	UserId int    `json:"userId"`
	Id     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

var resData Posts

func main() {
	fmt.Println("Learning CRUD operations in Go")
	res, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("error making the get request", err)
		return
	}

	if res.StatusCode != http.StatusOK {
		fmt.Println("error making the get request", res.StatusCode)
		return
	}

	defer res.Body.Close()

	err = json.NewDecoder(res.Body).Decode(&resData)
	if err != nil {
		fmt.Println("error decoding json", err)
		return
	}
	fmt.Println("response data is", resData)

}

// data, err := io.ReadAll(res.Body)
// if err != nil {
// 	fmt.Println("error reading the response body", err)
// 	return
// }
// fmt.Println("response body is", string(data))
// err = json.Unmarshal(data, &resData)
// if err != nil {
// 	fmt.Println("error unmarshalling json", err)
// 	return
// }
// fmt.Println("response data is", resData)
