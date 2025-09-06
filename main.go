package main

import (
	"fmt"

	clients "com.gollm.ollamaagents/clients"
)

func main() {
	omc := clients.NewOllamaClient("llama3.2")
	// err := omc.Generate("Tell me a story of a tree")
	// if err != nil {
	// 	fmt.Println("Error", err)
	// } else {
	// 	fmt.Println("RES", res)
	// }
	omc.GenerateStream("Tell me a story of a tree", func(message string) {
		fmt.Print(message)
	}, func(message string) {
		fmt.Println()
		fmt.Println("Stopped")
	})

}
