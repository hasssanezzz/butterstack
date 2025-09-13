package main

import (
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		panic("please provide file path")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(data), "\n")

	program, err := parseProgram(lines)
	if err != nil {
		println("parsing error:")
		panic(err)
	}

	program.Display()
	println("========= Running the program ===========")
	vm := NewVM(program)
	if err := vm.Run(); err != nil {
		panic(err)
	}
}
