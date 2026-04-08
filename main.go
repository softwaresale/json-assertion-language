package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/softwaresale/json-assertion-language/internal/elemtree"
	"github.com/softwaresale/json-assertion-language/internal/vm"
	"github.com/softwaresale/json-assertion-language/pkg/bytecode"
)

func main() {
	path := os.Args[1]
	file, err := os.Open(path)
	if err != nil {
		log.Fatalln(err)
	}

	tree, err := elemtree.Build(file)
	if err != nil {
		log.Fatalln(err)
	}

	tree.Render(os.Stdout)

	virtualMachine := vm.New(tree)

	prog := bytecode.Program{
		Insts: []bytecode.Instruction{
			{
				Op:      bytecode.OpCodeHalt,
				Operand: false,
			},
		},
	}

	res, _ := virtualMachine.Execute(context.TODO(), prog)

	fmt.Println(res.Okay)
}
