package program

import (
	"fmt"

	"goblin.org/main/frontend/lexer"
	"goblin.org/main/frontend/parser"
	runtime "goblin.org/main/runtime"
)

// Where the source goes to be lexed, parsed, interpreted, and returned.
func Run(input string, env runtime.Environment) (runtime.RuntimeValue, error) {

	// Stage 1. Lex the input.
	tokens, _, err := lexer.Lex(input)
	if err != nil {
		return nil, err
	}

	fmt.Printf("%v\n", tokens)

	// Stage 2. Produce the Abstract Syntax Tree.
	program, err := parser.ParseTokens(tokens)
	if err != nil {
		return nil, fmt.Errorf("parse error: %v", err.Error())
	}

	fmt.Printf("%v", program)
	/*
		// Stage 3. Reduce to GoblinIR (reducer, validator, optimiser [tbc]).
		goblinIR, err := middleware.OrchestrateIRLayer(program)
		if err != nil {
			return nil, fmt.Errorf("ir error: %v\n", err.Error())
		}

		// Stage 4. Pass thorugh GoblinIR execution Engine.
		result, err := backend.Execution(goblinIR)
		if err != nil {
			return nil, fmt.Errorf("execution error: %v\n", err.Error())
		}

		fmt.Printf("%v\n", result.Value)
	*/

	/*
		// Stage 3. Interprete the AST.
		evaluation, err := runtime.Evaluate(program, env)
		if err != nil {
			return nil, fmt.Errorf("interpreter error: %v", err.Error())
		}

		// fmt.Printf("Eval: %v\n\n", evaluation)

		if f, isNum := evaluation.(runtime.NativeFunction); isNum {

			r := fmt.Sprintf("%v\n", f.Call)
			utils.Stdout(r, env.Stdout)
			return nil, nil
		}

	*/
	return nil, nil
}
