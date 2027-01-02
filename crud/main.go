package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Posts struct {
	UserId int    `json:"userId"`
	Id     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func performGetRequest() {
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

func performPostRequest() {
	post := Posts{
		UserId: 234,
		Title:  "foo",
		Body:   "bar",
	}
	// this is the data that we want to post
	//now the data can only be posted in the json format
	//so we need to encode here that is use the marshal command
	jsonData, err := json.Marshal(post)
	if err != nil {
		fmt.Println("unable to marshal the data error ", err)
		return
	}
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)

	resp, err := http.Post("https://jsonplaceholder.typicode.com/posts", "application/json", jsonReader)
	if err != nil {
		fmt.Println("error making the post request", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		fmt.Println("error making the post request", resp.StatusCode)
		return
	} else {
		fmt.Println("post request successful with status code", resp.StatusCode)
	}

	// err = json.NewDecoder(resp.Body).Decode(&resData)
	// if err != nil {
	// 	fmt.Println("error decoding json", err)
	// 	return
	// }
	// fmt.Println("response data is", resData)

	data, _ := io.ReadAll(resp.Body)
	fmt.Println("response body is", string(data))

}

func performPutRequest() {
	post := Posts{
		UserId: 2379482,
		Title:  "foo_bar",
		Body:   "bar",
	}

	jsonData, err := json.Marshal(post)
	if err != nil {
		fmt.Println("unable to marshal the data error ", err)
		return
	}
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)

	const myurl = "https://jsonplaceholder.typicode.com/posts/1"

	// this is very stepful method
	// you need to create the put request separately
	// then create the client
	// then there is the thing that client will send your request
	// create the put request
	req, err := http.NewRequest(http.MethodPut, myurl, jsonReader)
	if err != nil {
		fmt.Println("error creating the request", err)
		return
	}
	req.Header.Set("Conten-type", "application/json")
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("error making the put request", err)
		return
	}
	fmt.Println(res.StatusCode)
	respBody, _ := io.ReadAll(res.Body)
	defer res.Body.Close()
	fmt.Println(string(respBody))
}

func performDeleteRequest() {
	deleteData := Posts{
		UserId: 1,
		Id:     1,
		Title:  "sunt aut facere repellat provident occaecati excepturi optio reprehenderit",
		Body:   "quia et suscipit\nsuscipit recusandae consequuntur expedita et cum\nreprehenderit molestiae ut ut quas totam\nnostrum rerum est autem sunt rem eveniet architecto",
	}

	jsonData, err := json.Marshal(deleteData)
	if err != nil {
		fmt.Println("unable to marshal the data error ", err)
		return
	}
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)

	myurl := "https://jsonplaceholder.typicode.com/posts/1"

	req, err := http.NewRequest(http.MethodDelete, myurl, jsonReader)
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("error making the delete request", err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNoContent {
		fmt.Println("error making the delete request", res.StatusCode)
		return
	}
	fmt.Println("delete request successful with status code", res.StatusCode)
}

var resData Posts

func main() {
	fmt.Println("Learning CRUD operations in Go")
	// performGetRequest()
	// performPostRequest()
	// performPutRequest()
	performDeleteRequest()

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
