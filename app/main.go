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
	//fmt.Println(exec.LookPath("cat"))

	for {
		var output *os.File = os.Stdout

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

		i := 0

		var cleanArgs []string

		for i < len(args) {
			if args[i] == ">" || args[i] == "1>" {
				if i+1 >= len(args) {
					fmt.Println("missing file specification after redirection operator")
					return
				}
				file, err := os.Create(args[i+1])

				if err != nil {
					os.Stderr.WriteString(err.Error() + "\n")
					continue
				} else {
					defer file.Close()
				}

				output = file
				i++
			} else {
				cleanArgs = append(cleanArgs, args[i])
			}
			i++
		}
		args = cleanArgs

		if strings.HasPrefix(command, "exit") {
			os.Exit(0)
		} else if strings.HasPrefix(command, "echo") {
			fmt.Fprintln(output, strings.Join(cleanArgs, " "))
		} else if strings.HasPrefix(command, "type") {
			handleType(output, args, builtins)
		} else if strings.HasPrefix(command, "pwd") {
			path, err := os.Getwd()
			if err != nil {
				os.Stderr.WriteString(err.Error() + "\n")
			} else {
				fmt.Fprintf(output, "%s\n", path)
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
			cmd.Stdout = output
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}

func handleType(output *os.File, args []string, builtins []string) {
	if slices.Contains(builtins, args[0]) {
		fmt.Fprintf(output, "%s is a shell builtin\n", args[0])
	} else if path, _ := exec.LookPath(strings.TrimSpace(args[0])); path != "" {
		fmt.Fprintf(output, "%s is %s\n", args[0], path)
	} else {
		fmt.Fprintf(output, "%s: not found\n", args[0])
	}
}
