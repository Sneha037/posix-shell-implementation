package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	reader := bufio.NewReader(os.Stdin)

	commands := []string{"echo", "exit", "type"}
	//fmt.Print("$ ")
	// TODO: Uncomment the code below to pass the first stage
	//fmt.Print("$ ")
	for {
		fmt.Print("$ ")
		var name string
		//fmt.Scanln(&name)
		name, _ = reader.ReadString('\n')
		//fmt.Println(name)
		name = strings.TrimSpace(name)

		if name == "exit" {
			return
		} else if strings.HasPrefix(name, "echo") {
			//strings.CutPrefix(name, "echo ")
			name = strings.TrimSpace(name[len("echo"):len(name)])
			fmt.Println(name)
		} else if strings.HasPrefix(name, "type") {
			name = strings.TrimSpace(name[len("type"):len(name)])
			if slices.Contains(commands, name) {
				fmt.Printf("%s is a shell builtin\n", name)
			} else {
				fmt.Printf("%s: not found\n", name)
			}
		} else {
			fmt.Printf("%s: command not found\n", name)
		}
	}
}
