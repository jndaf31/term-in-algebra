package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
	"github.com/jndaf31/term-in-algebra/internal/ops"
	"github.com/jndaf31/term-in-algebra/internal/parse"
)

type Inputs struct {
	MatrixInputs []matrix.Matrix
	Operation    ops.Operation
}

func StartRepl(in *Inputs) {
	var inputBuff []string
	idx := 0
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to term-in-algebra!")
	fmt.Println("Accepts any whole, fractional or dot separated decimal as input.")
	fmt.Println("Row separator:                 |   Matrix END separator:   ///")
	fmt.Println("Print current input buffer:    ?    Clear input buffer:    ?clear")
	fmt.Print("Choose an operation ('help' for operations list): ")
	fmt.Print("> ")
	for scanner.Scan() {
		// TODO Operation switch here
		if in.Operation.Name == "" {

		}

		// Collect Matrix inputs
		if idx < in.Operation.NumMatrixInputs {
			// Raw processing, for commands
			cmd := strings.TrimSpace(string(scanner.Bytes()))

			switch cmd {
			case "?":
				fmt.Println("input1: ")
				in.MatrixInputs[0].PrintMatrix()
				fmt.Println("input2: ")
				in.MatrixInputs[1].PrintMatrix()
				fmt.Println("input buffer: ", inputBuff)
				fmt.Print("> ")
				continue

			case "?clear":
				inputBuff = []string{}
				fmt.Print("> ")
				continue

			default:
			}

			// Text processing, for input
			cIn, err := parse.CleanInput(scanner.Text())
			if err != nil {
				fmt.Println(err)
				fmt.Print("> ")
				continue
			}
			if len(cIn) == 0 {
				fmt.Print("> ")
				continue
			}

			mat, err := parse.BuildMatrix(cIn, &inputBuff)
			if err != nil {
				fmt.Println(err)
				fmt.Print("> ")
				continue
			}

			if mat.Rows() == 0 {
				fmt.Print(inputBuff, "> ")
				continue
			}
			in.MatrixInputs[idx] = mat

			fmt.Println("Current input1: ")
			in.MatrixInputs[0].PrintMatrix()
			fmt.Println("Current input2: ")
			in.MatrixInputs[1].PrintMatrix()
			fmt.Print("> ")
			idx++
		}

	}
}
