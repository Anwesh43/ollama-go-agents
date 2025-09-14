package agents

import (
	"fmt"
	"strings"

	clients "com.gollm.ollamaagents/clients"
	"com.gollm.ollamaagents/constants"
	engine "com.gollm.ollamaagents/engine"
	tools "com.gollm.ollamaagents/tools"
)

var SYSTEM_PROMPT string = fmt.Sprintf("${JOB_DESCRIPTION}. Available Tools: ${TOOLS}.%s", constants.STEPS)

type AgentStep struct {
	prompt string
	schema engine.ToolExecutionSchema
	result string
}

type Agent struct {
	systemInstruction   string
	llmClient           clients.OllamaClient
	toolExecutionEngine engine.ToolExecutionEngine
	tools               []tools.Tool
}

func NewAgent(systemInstruction string, tools []tools.Tool) *Agent {
	si := fmt.Sprintf("%s\n", strings.Replace(SYSTEM_PROMPT, "${JOB_DESCRIPTION}", systemInstruction, 1))

	descriptionStr := ""
	for _, tool := range tools {
		descriptionStr = fmt.Sprintf("%s%s\n", descriptionStr, tool.Description)
	}
	si = strings.Replace(si, "${TOOLS}", descriptionStr, 1)
	return &Agent{
		systemInstruction:   si,
		llmClient:           clients.NewOllamaClientHistory("llama3.1:8b", si),
		toolExecutionEngine: engine.NewToolExecutionEngine(),
		tools:               tools,
	}
}

func (a *Agent) Invoke(prompt string) {
	// a.llmClient.ChatStream(prompt, func(message string) {
	// 	fmt.Println(message)
	// }, func(message string) {
	// 	fmt.Println("Final Message", message)
	// })
	err, resp := a.llmClient.Chat(prompt, "json")
	if err != nil {
		print(err)
	}
	print(resp)
}
