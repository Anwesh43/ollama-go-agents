package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"com.gollm.ollamaagents/agents"
	clients "com.gollm.ollamaagents/clients"
	engine "com.gollm.ollamaagents/engine"
	tools "com.gollm.ollamaagents/tools"
)

type AddToolExn struct {
}

type SubToolExn struct {
}

type MulToolExn struct {
}

func (ate *AddToolExn) Execute(parameter map[string]string) tools.ToolResult {
	ai := 0
	bi := 0
	var err error
	a, ok := parameter["a"]
	if ok {
		ai, err = strconv.Atoi(a)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	b, ok := parameter["b"]
	if ok {
		bi, err = strconv.Atoi(b)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	return tools.ToolResult{
		Response: fmt.Sprintf("%d", ai+bi),
	}
}

func (sbr *SubToolExn) Execute(parameter map[string]string) tools.ToolResult {
	ai := 0
	bi := 0
	var err error
	a, ok := parameter["a"]
	if ok {
		ai, err = strconv.Atoi(a)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	b, ok := parameter["b"]
	if ok {
		bi, err = strconv.Atoi(b)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	return tools.ToolResult{
		Response: fmt.Sprintf("%d", ai-bi),
	}
}

func (mte *MulToolExn) Execute(parameter map[string]string) tools.ToolResult {
	ai := 0
	bi := 0
	a, ok := parameter["a"]
	var err error
	if ok {
		ai, err = strconv.Atoi(a)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	b, ok := parameter["b"]
	if ok {
		bi, err = strconv.Atoi(b)
		if err != nil {
			return tools.ToolResult{
				Response: "",
			}
		}
	}
	return tools.ToolResult{
		Response: fmt.Sprintf("%d", ai*bi),
	}
}

func ScanInput(omc clients.OllamaClient) {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.ReplaceAll(input, "\n", "")
	fmt.Println("Your input", input)
	if input == "Quit" {
		return
	}
	omc.ChatStream(strings.TrimSpace(input), func(message string) {
		fmt.Print(message)
	}, func(message string) {
		ScanInput(omc)
	})
}

func main() {
	//omc := clients.NewOllamaClient("llama3.2")
	// err := omc.Generate("Tell me a story of a tree")
	// if err != nil {
	// 	fmt.Println("Error", err)
	// } else {
	// 	fmt.Println("RES", res)
	// }
	// ch1 := make(chan int)
	// go func() {
	// 	// omc.GenerateStream("Tell me a story of a tree", func(message string) {
	// 	// 	fmt.Print(message)
	// 	// }, func(message string) {
	// 	// 	fmt.Println()
	// 	// 	fmt.Println("Stopped")
	// 	// 	ch1 <- 1
	// 	// })
	// 	ch1 <- 1
	// }()
	// <-ch1
	// omc2 := clients.NewOllamaClientHistory("llama3.2", "User a helpful assistant, you will be storing user instruction and greeting. Once you get name, ask them about their age, then ask them about profession, ask them about their gender. Ask this step by step.")
	// ScanInput(omc2)

	addTool := tools.Tool{
		Name:        "add_numbers",
		Description: "add_numbers tool.Add two numbers. a of type int and b of type int",
		Execution:   &AddToolExn{},
	}
	subTool := tools.Tool{
		Name:        "sub_numbers",
		Description: "sub_numbers tool. Subtract two numbers. a of type int and b of type int",
		Execution:   &SubToolExn{},
	}

	mulTool := tools.Tool{
		Name:        "mul_numbers",
		Description: "mul_numbers tool. Multiplication of two numbers. a of type int and  of type int",
		Execution:   &MulToolExn{},
	}
	addParStep := engine.NewToolExecutionStep(map[string]string{
		"a": "10",
		"b": "20",
	}, engine.PARALLEL_MODE, addTool)
	subParStep := engine.NewToolExecutionStep(map[string]string{
		"a": "30",
		"b": "20",
	}, engine.PARALLEL_MODE, subTool)
	mulParStep := engine.NewToolExecutionStep(map[string]string{
		"a": "10",
		"b": "20",
	}, engine.PARALLEL_MODE, mulTool)
	parSteps := make([]engine.ToolExecutionStep, 0)
	parSteps = append(parSteps, addParStep)
	parSteps = append(parSteps, subParStep)
	parSteps = append(parSteps, mulParStep)
	schema := engine.ToolExecutionSchema{
		Steps: parSteps,
	}
	executionEngine := engine.NewToolExecutionEngine()
	toolMap := make(map[string]tools.Tool)
	executionEngine.Execute(schema, toolMap)
	fmt.Println("RESPONSE FOR PARALLEL TOOLS")
	for _, result := range executionEngine.GetResults() {
		fmt.Println(result.Response)
	}
	schema1 := engine.ToolExecutionSchema{
		Steps: []engine.ToolExecutionStep{addParStep},
	}
	schema2 := engine.ToolExecutionSchema{
		Steps: []engine.ToolExecutionStep{subParStep},
	}
	schema3 := engine.ToolExecutionSchema{
		Steps: []engine.ToolExecutionStep{mulParStep},
	}
	seqExecutionEngine := engine.NewToolExecutionEngine()
	seqExecutionEngine.Execute(schema1, toolMap)
	fmt.Println("Result1", seqExecutionEngine.Results[0])
	seqExecutionEngine.Execute(schema2, toolMap)
	fmt.Println("Result2", seqExecutionEngine.Results[1])
	seqExecutionEngine.Execute(schema3, toolMap)
	fmt.Println("Result3", seqExecutionEngine.Results[2])

	tools := []tools.Tool{addTool, subTool, mulTool}
	agent := agents.NewAgent("You are a helpful mathematics assistant", tools)
	agent.Invoke("Add 20 and 30. Subtract 50 from 20. Multiply their result")
}
