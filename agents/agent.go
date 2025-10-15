package agents

import (
	"encoding/json"
	"fmt"
	"strings"

	clients "com.gollm.ollamaagents/clients"
	"com.gollm.ollamaagents/constants"
	engine "com.gollm.ollamaagents/engine"
	tools "com.gollm.ollamaagents/tools"
)

var SYSTEM_PROMPT string = fmt.Sprintf("${JOB_DESCRIPTION}. Available Tools: ${TOOLS}.%s", constants.STEPS)

type AgentStep struct {
	Thought     string                     `json:"thought"`
	Action      engine.ToolExecutionSchema `json:"action"`
	Observation string                     `json:"observation"`
	IsFinished  bool                       `json:"isFinished"`
}

type Agent struct {
	systemInstruction   string
	llmClient           clients.OllamaClient
	toolExecutionEngine engine.ToolExecutionEngine
	tools               map[string]tools.Tool
}

func NewAgent(systemInstruction string, toolArr []tools.Tool) *Agent {
	si := fmt.Sprintf("%s\n", strings.Replace(SYSTEM_PROMPT, "${JOB_DESCRIPTION}", systemInstruction, 1))

	descriptionStr := ""
	for _, tool := range toolArr {
		descriptionStr = fmt.Sprintf("%s%s\n", descriptionStr, tool.Description)
	}
	si = strings.Replace(si, "${TOOLS}", descriptionStr, 1)
	toolMap := make(map[string]tools.Tool)
	for _, tool := range toolArr {
		toolMap[tool.Name] = tool
	}
	return &Agent{
		systemInstruction:   si,
		llmClient:           clients.NewOllamaClientHistory("qwen3:8b", si),
		toolExecutionEngine: engine.NewToolExecutionEngine(),
		tools:               toolMap,
	}
}

func (a *Agent) Invoke(prompt string) {
	// a.llmClient.ChatStream(prompt, func(message string) {
	// 	//fmt.Println(message)
	// }, func(message string) {
	// 	fmt.Println("Final Message", message)
	// })
	isFinished := false
	for !isFinished {
		err, resp := a.llmClient.Chat(prompt, "json")
		if err != nil {
			print(err)
		}
		fmt.Println(resp)
		var agentStep AgentStep
		json.Unmarshal([]byte(resp), &agentStep)
		fmt.Println("AGENT_STEP", agentStep)
		a.toolExecutionEngine.Execute(agentStep.Action, a.tools)
		isFinished = agentStep.IsFinished
	}
}
