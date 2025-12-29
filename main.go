package main

import (
	"fmt"
	"os"
)

func createFile(name string) {
	//creating a file
	file, err := os.Create(name)
	if err != nil {
		fmt.Printf("Error Creating File: %v", err)
		return
	}

	defer file.Close()
	fmt.Printf("File Created Successfully")
}

func writeFile(name, text string) {
	//writing into a file
	file, err := os.Create(name)
	if err != nil {
		fmt.Printf("Error Creating File: %v", err)
		return
	}

	defer file.Close()

	_, err = file.WriteString(text)
	if err != nil {
		fmt.Printf("Error Writing File: %v", err)
		return
	}

	fmt.Println("File Written Successfully")
}

func appendFile(name, text string) {
	//writing into a file
	file, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error Appending File: %v", err)
		return
	}

	defer file.Close()

	_, err = file.WriteString(text)
	if err != nil {
		fmt.Printf("Error Appending File: %v", err)
		return
	}

	fmt.Println("File Appended Successfully")
}

func readFile(name string) {
	//reading from a file
	data, err := os.ReadFile(name)
	if err != nil {
		fmt.Printf("Error Writing File: %v", err)
		return
	}

	fmt.Println("File Contents:")
	fmt.Print(string(data))
}

func main() {

	//starting tool
	fmt.Println("File I/O Tool Starting...")

	if len(os.Args) < 3 {
		fmt.Println("Usage: read|write|append <file> [text]")
		return
	}

	cmd := os.Args[1]
	file := os.Args[2]

	switch cmd {
	case "touch":
		createFile(file)
	case "write":
		writeFile(file, os.Args[3])
	case "read":
		readFile(file)
	case "append":
		appendFile(file, os.Args[3])
	default:
		fmt.Println("Unknown Command")
	}

}
