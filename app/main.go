package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/google/shlex"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	builtins := []string{"echo", "exit", "type", "pwd", "cd"}
	fmt.Println(exec.LookPath("cat"))

	for {
		fmt.Print("$ ")

		input, err := reader.ReadString('\n')

		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			return
		}

		if len(input) < 1 {
			return
		}

		/* Should use shlex instead of strings.Split or strings.Fields because we need to preserve Quoting.
		There should be shell lexical analysis used and that is provided by the shlex Go library
		vars := strings.Split(strings.TrimSpace(input), " ")
		*/

		vars, err := shlex.Split(input)

		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			continue
		}

		command := vars[0]
		args := vars[1:]

		if strings.HasPrefix(command, "exit") {
			os.Exit(0)
		} else if strings.HasPrefix(command, "echo") {
			l := len(args)
			if args[l-2] == ">" || args[l-2] == "1>" {
				file, err := os.Create(args[l-1])
				if err != nil {
					os.Stderr.WriteString(err.Error() + "\n")
				} else {
					defer file.Close()
				}
				writer := bufio.NewWriter(file)
				defer writer.Flush()

				writer.WriteString(strings.Join(args[:l-2], " "))
			}
		} else if strings.HasPrefix(command, "type") {
			handleType(args, builtins)
		} else if strings.HasPrefix(command, "pwd") {
			path, err := os.Getwd()
			if err != nil {
				os.Stderr.WriteString(err.Error() + "\n")
			} else {
				fmt.Println(path)
			}
		} else if strings.HasPrefix(command, "cd") {
			if len(args) < 1 {
				os.Stderr.WriteString("No path provided with cd command.\n")
				continue
			}
			/* path, err := exec.LookPath(args[0])
			if path != "" {
				os.Chdir(path)
			} else if err != nil {
				fmt.Printf("%s: %s: No such file or directory\n", command, args[0])
			}
			*/
			var err error
			home, e := os.UserHomeDir()

			if e != nil {
				os.Stderr.WriteString(e.Error() + "\n")
				continue
			}

			if args[0] == "~" {
				err = os.Chdir(home)
			} else {
				err = os.Chdir(args[0])
			}

			if err != nil {
				fmt.Printf("%s: %s: No such file or directory\n", command, args[0])
			}
		} else if _, err := exec.LookPath(strings.TrimSpace(command)); err == nil {
			cmd := exec.Command(command, args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}

func handleType(args []string, builtins []string) {
	if slices.Contains(builtins, args[0]) {
		fmt.Printf("%s is a shell builtin\n", args[0])
	} else if path, _ := exec.LookPath(strings.TrimSpace(args[0])); path != "" {
		fmt.Printf("%s is %s\n", args[0], path)
	} else {
		fmt.Printf("%s: not found\n", args[0])
	}
}
