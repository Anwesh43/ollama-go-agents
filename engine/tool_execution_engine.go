package engine

import (
	"sync"

	tools "com.gollm.ollamaagents/tools"
)

type Mode string

const (
	PARALLEL_MODE Mode = "PARALLEL"
	SEQUENCE_MODE Mode = "SEQUENCE"
)

type ToolExecutionStep struct {
	parameter map[string]string
	mode      Mode
	tool      tools.Tool
}

type ToolExecutionSchema struct {
	Steps []ToolExecutionStep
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

func (engine *ToolExecutionEngine) Execute(tes ToolExecutionSchema) {

	for _, step := range tes.Steps {
		engine.wg.Add(1)
		go func() {
			result := step.tool.Execution.Execute(step.parameter)
			engine.Results = append(engine.Results, result)
			engine.wg.Done()
		}()
	}
	engine.wg.Wait()
}

func (engine *ToolExecutionEngine) GetResults() []tools.ToolResult {
	return engine.Results
}

func NewToolExecutionStep(parameter map[string]string, mode Mode, tool tools.Tool) ToolExecutionStep {
	return ToolExecutionStep{
		parameter: parameter,
		mode:      mode,
		tool:      tool,
	}
}
