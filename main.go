package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	clients "com.gollm.ollamaagents/clients"
	tools "com.gollm.ollamaagents/tools"
)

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
	addTool := 
}
