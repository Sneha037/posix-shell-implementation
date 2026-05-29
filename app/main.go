package main

import (
	//"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/chzyer/readline"
	"github.com/google/shlex"
)

func main() {
	//reader := bufio.NewReader(os.Stdin)

	builtins := []string{"echo", "exit", "type", "pwd", "cd"}
	//fmt.Println(exec.LookPath("cat"))

	autoCompleter := readline.NewPrefixCompleter(
		readline.PcItem("echo"),
		readline.PcItem("exit"),
	)

	r1, er := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    autoCompleter,
		InterruptPrompt: "^C",
	})

	if er != nil {
		fmt.Fprintf(os.Stderr, "error initializing readline: %v\n", er)
		return
	}

	defer func() {
		if err := r1.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Error closing realine: %v\n", err)
		}
	}()

	for {
		var output *os.File = os.Stdout
		var errorOutput *os.File = os.Stderr

		//fmt.Print("$ ")

		input, err := r1.Readline()

		if err != nil {
			/*os.Stderr.WriteString(err.Error() + "\n")
			return
			*/
			if err == readline.ErrInterrupt {
				fmt.Println("Interrupted")
				continue
			}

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
			if args[i] == ">>" || args[i] == "1>>" {
				if i+1 >= len(args) {
					fmt.Println("missing file specification after redirection output")
					return
				}

				_, err := os.Stat(args[i+1])

				if err != nil {
					output, _ = os.Create(args[i+1])
				} else {
					file, e := os.OpenFile(args[i+1], os.O_WRONLY|os.O_APPEND, 0644)
					if e != nil {
						output, _ = os.Create(args[i+1])
					} else {
						defer file.Close()
						output = file
					}
				}
				i++
			} else if args[i] == ">" || args[i] == "1>" {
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
			} else if args[i] == "2>>" {
				if i+1 >= len(args) {
					fmt.Println("missing file specification after redirection operator")
					return
				}

				_, err := os.Stat(args[i+1])
				if err != nil {
					errorOutput, _ = os.Create(args[i+1])
				} else {
					file, e := os.OpenFile(args[i+1], os.O_WRONLY|os.O_APPEND, 0644)

					if e != nil {
						errorOutput, _ = os.Create(args[i+1])
					} else {
						defer file.Close()
						errorOutput = file
					}
				}
				i++
			} else if args[i] == "2>" {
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

				errorOutput = file
				i++
			} else {
				cleanArgs = append(cleanArgs, args[i])
			}
			i++
		}
		args = cleanArgs

		if command == "exit" {
			os.Exit(0)
		} else if command == "echo" {
			_, err := fmt.Fprintln(output, strings.Join(cleanArgs, " "))

			if err != nil {
				fmt.Fprintf(errorOutput, "%v\n", err)
			}
		} else if command == "type" {
			handleType(output, errorOutput, args, builtins)
		} else if command == "pwd" {
			path, err := os.Getwd()
			if err != nil {
				os.Stderr.WriteString(err.Error() + "\n")
			} else {
				_, e := fmt.Fprintf(output, "%s\n", path)

				if e != nil {
					fmt.Fprintf(errorOutput, "%v\n", e)
				}
			}
		} else if command == "cd" {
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
				fmt.Fprintf(errorOutput, "%s: %s: No such file or directory\n", command, args[0])
			}
		} else if _, err := exec.LookPath(strings.TrimSpace(command)); err == nil {
			cmd := exec.Command(command, args...)
			cmd.Stdout = output
			cmd.Stderr = errorOutput
			cmd.Stdin = os.Stdin
			cmd.Run()
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}

func handleType(output *os.File, errorOutput *os.File, args []string, builtins []string) {
	var err error
	if slices.Contains(builtins, args[0]) {
		_, err = fmt.Fprintf(output, "%s is a shell builtin\n", args[0])
	} else if path, _ := exec.LookPath(strings.TrimSpace(args[0])); path != "" {
		_, err = fmt.Fprintf(output, "%s is %s\n", args[0], path)
	} else {
		_, err = fmt.Fprintf(output, "%s: not found\n", args[0])
	}

	if err != nil {
		fmt.Fprintf(errorOutput, "%v\n", err)
	}
}
