package main

import (
	"encoding/json"
	"fmt"
)

//light weihgt data interchange format over www
//basically javascript object notation

type Person struct {
	Name    string `json:"Name"`
	Age     int    `json:"Age"`
	IsAdult bool   `json:"IsAdult"`
}

func main() {

	fmt.Println("learning the json marshal unmarshal")

	person := Person{
		Name:    "John",
		Age:     30,
		IsAdult: true,
	}

	fmt.Println(person)
	//convert person into json basicaly. marshal encode karna
	jsonData, err := json.Marshal(person)
	if err != nil {
		fmt.Println("erro marshaling", err)
		return
	}
	fmt.Println("persondata is", string(jsonData))

	// now come s the part of decoding or unmarshalling
	// generally what happens is that we know before hand the structure of the data we are to receive
	//from the api request and then we need to unmarshal it, i.e. decode the same to read it from the body
	// of the response

	// we make a variable to hold the unmarshaled data
	var personData Person
	err = json.Unmarshal(jsonData, &personData)
	if err != nil {
		fmt.Println("error unmarshaling", err)
		return
	}
	fmt.Println("unmarshaled person data is", personData)

}
