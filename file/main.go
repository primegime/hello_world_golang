package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// fmt.Println("Hello, World!")
	// // This is a comment
	// file, err := os.Create("example.txt")
	// if err != nil {
	// 	fmt.Println("error creating the file")
	// }
	// fmt.Println("File created successfully")
	// defer file.Close()

	// content := "This is an example text file.\n"

	// bytes, errors := io.WriteString(file, content)
	// if errors != nil {
	// 	fmt.Println("error writing to the file")
	// 	return
	// }
	// fmt.Println("Bytes written:", bytes)

	file, err := os.Open("example.txt")

	if err != nil {
		fmt.Println("error opening the file")
		return
	}
	defer file.Close()

	//Read the content in the file
	//how do we do that?

	// MEHTOD 1
	// buffer := make([]byte, 1024)
	// for {
	// 	n, err := file.Read(buffer)
	// 	if err == io.EOF {
	// 		break
	// 	}
	// 	if err != nil {
	// 		fmt.Println("error reading the file")
	// 	}
	// 	fmt.Print("file content : ", string(buffer[:n]))
	// }

	//METHOD 2 FOR THE SAME
	content, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("error reading the file")
		return
	}
	fmt.Print("file content : ", string(content))
}
