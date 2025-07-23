package main

func main() {
	vm := NewVM([]Instruction{
		Instruction{OP_PUSH, Object{TYPE_INT32, intToBytes(10)}},
		Instruction{OP_PUSH, Object{TYPE_INT32, intToBytes(5)}},
		Instruction{OP_ADD, Object{}},
		Instruction{OP_PRINT, Object{}},

		Instruction{OP_PUSH, Object{TYPE_STRING, []byte("Hello")}},
		Instruction{OP_PUSH, Object{TYPE_STRING, []byte("World")}},
		Instruction{OP_PUSH, Object{TYPE_STRING, []byte(" ")}},

		Instruction{OP_ROT, Object{}},
		Instruction{OP_ADD, Object{}},
		Instruction{OP_ADD, Object{}},
		Instruction{OP_PRINT, Object{}},

		Instruction{OP_HALT, Object{}},
	})

	err := vm.Run()
	if err != nil {
		panic(err)
	}

	// fmt.Println(vm.stack[:10])
	// vm.debugPrint()
}
