package engine

import (
	"fmt"
	"sync"

	tools "com.gollm.ollamaagents/tools"
)

type Mode string

const (
	PARALLEL_MODE Mode = "PARALLEL"
	SEQUENCE_MODE Mode = "SEQUENCE"
)

type ToolExecutionStep struct {
	Mode Mode       `json:"mode"`
	Tool tools.Tool `json:"tool"`
}

type ToolExecutionSchema struct {
	Steps []ToolExecutionStep `json:"steps"`
}

type ToolExecutionEngine struct {
	wg      *sync.WaitGroup
	Results []tools.ToolResult
}

func NewToolExecutionEngine() ToolExecutionEngine {
	return ToolExecutionEngine{
		wg: &sync.WaitGroup{},
	}
}

func (engine *ToolExecutionEngine) Execute(tes ToolExecutionSchema, toolMap map[string]tools.Tool) {

	for _, step := range tes.Steps {
		engine.wg.Add(1)
		go func() {
			fmt.Println("PARAMS", step.Tool.Parameters)
			currTool, ok := toolMap[step.Tool.Name]
			if !ok {
				currTool = step.Tool
			}
			result := currTool.Execution.Execute(step.Tool.Parameters)
			fmt.Println("RESULT", result.Response)
			engine.Results = append(engine.Results, result)
			engine.wg.Done()
		}()
	}
	engine.wg.Wait()
	fmt.Println("Results", engine.Results)
}

func (engine *ToolExecutionEngine) GetResults() []tools.ToolResult {
	return engine.Results
}

func NewToolExecutionStep(parameters map[string]string, mode Mode, tool tools.Tool) ToolExecutionStep {
	return ToolExecutionStep{
		Mode: mode,
		Tool: tool,
	}
}
