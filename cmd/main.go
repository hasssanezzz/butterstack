package main

import (
	"fmt"
	"os"
	"time"

	"dhassan.me/butterstack/butter"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	p, err := butter.CompileSExpression(string(data))
	if err != nil {
		panic(err)
	}

	start := time.Now()
	if err := butter.NewVM(p).Run(); err != nil {
		panic(err)
	}
	fmt.Printf("took %dms\n", time.Since(start).Milliseconds())
}
