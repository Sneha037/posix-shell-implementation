package main

import (
	"fmt"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	//fmt.Print("$ ")
	// TODO: Uncomment the code below to pass the first stage
	// fmt.Print("$ ")
	for {
		fmt.Print("$ ")
		var name string
		fmt.Scanln(&name)
		if name == "exit" {
			return
		}
		fmt.Printf("%s: command not found\n", name)
	}
}
