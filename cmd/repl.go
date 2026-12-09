package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/jndaf31/term-in-algebra/internal/matrix"
	"github.com/jndaf31/term-in-algebra/internal/ops"
	"github.com/jndaf31/term-in-algebra/internal/parse"
)

type Inputs struct {
	MatrixInputs []matrix.Matrix
	ScalarInputs []ops.Scalar
	Operation    *ops.Operation
}

func StartRepl(in *Inputs) {
	fmt.Println("Welcome to term-in-algebra!")
	fmt.Println("----------------------------------------------------------")

	scanner := bufio.NewScanner(os.Stdin)

	// Collect Operation
	for in.Operation == nil {

		fmt.Print("Choose an operation ('help' for operations list): ")
		fmt.Print("> ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}

		input := strings.TrimSpace(strings.ToLower(scanner.Text()))

		if input == "help" {
			for _, op := range ops.OpList {
				fmt.Println("-----------------------------------------")
				fmt.Printf("%s: %s\nNotation: %s\n\n", op.Name, op.Definition, op.Notation)
			}
			continue
		}

		for _, op := range ops.OpList {
			if op.Name == input {
				in.Operation = op
				fmt.Printf(
					"Operation: %v\nNecessary Matrix inputs: %d\nNecessary Scalar inputs: %d\n\n", in.Operation.Name,
					in.Operation.NumMatrixInputs, in.Operation.NumScalarInputs,
				)
				break
			}
		}
		if in.Operation == nil {
			fmt.Println(fmt.Errorf("invalid operation name '%s'", input))
		}
	}

	var inputBuff []string
	idxM := 0

	if in.Operation.NumMatrixInputs > 0 {
		fmt.Println("----------------------------")
		fmt.Println("STEP 2.1: Insert Matrix Inputs")
		fmt.Println("----------------------------")
		fmt.Println("Accepts any whole, fractional or dot separated decimal as input.")
		fmt.Println("Row separator:                 |   Matrix END separator:   ///")
		fmt.Println("Print current input buffer:    ?    Clear input buffer:    ?clear")

	}
	for idxM < in.Operation.NumMatrixInputs {

		if len(inputBuff) == 0 {
			fmt.Printf("Please enter Matrix %c\n", 'A'+idxM)
		}
		fmt.Print("> ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}

		// Raw processing, for commands
		cmd := strings.TrimSpace(string(scanner.Bytes()))

		if cmd == "?" {
			fmt.Println("Matrix Inputs: ")
			for i, m := range in.MatrixInputs {
				fmt.Printf("Matrix %c:\n", 'A'+i)
				m.PrintMatrix()
				fmt.Println("")
			}
			fmt.Println("input buffer: ", inputBuff)
			continue
		} else if cmd == "?clear" {
			inputBuff = nil
			continue
		}

		// Text processing, for input
		cIn, err := parse.CleanInput(scanner.Text())
		if err != nil {
			fmt.Println(err)
			continue
		}
		if len(cIn) == 0 {
			continue
		}

		mat, err := parse.BuildMatrix(cIn, &inputBuff)
		if err != nil {
			fmt.Println(err)
			continue
		}

		if mat.Rows() == 0 {
			fmt.Print(inputBuff)
			continue
		}
		in.MatrixInputs = append(in.MatrixInputs, mat)

		fmt.Println("Current Matrix Inputs: ")
		fmt.Println("=======================")
		for i, m := range in.MatrixInputs {
			fmt.Printf("Matrix %c:\n", 'A'+i)
			m.PrintMatrix()
		}
		idxM++
		inputBuff = nil
	}

	if in.Operation.NumScalarInputs > 0 {
		fmt.Println("----------------------------")
		fmt.Println("STEP 2.2: Insert Scalar Inputs")
		fmt.Println("----------------------------")
		fmt.Println("Accepts any whole, fractional or dot separated decimal as input.")
	}

	idxS := 0
	for idxS < in.Operation.NumScalarInputs {
		fmt.Println("Please enter Scalar c")
		fmt.Print("> ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}

		ScInput := strings.TrimSpace(scanner.Text())

		sc, ok := new(big.Rat).SetString(ScInput)
		if !ok {
			fmt.Println(fmt.Errorf("non-numeric input"))
			continue
		}
		in.ScalarInputs = append(in.ScalarInputs, ops.Scalar{V: sc})
		idxS++
	}

	fmt.Println("\n===============================")
	fmt.Println("STEP 3: Result")
	fmt.Println("===============================")

	opResult, err := in.Operation.Run(in.MatrixInputs, in.ScalarInputs)

	if err != nil {
		fmt.Println(fmt.Errorf("%w", err))
		return
	}

	fmt.Println(in.Operation.DisplayFunc(in.MatrixInputs, in.ScalarInputs, opResult))
}
