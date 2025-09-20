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
	Parameter map[string]string
	Mode      Mode
	Tool      tools.Tool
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
			result := step.Tool.Execution.Execute(step.Parameter)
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
		Parameter: parameter,
		Mode:      mode,
		Tool:      tool,
	}
}
