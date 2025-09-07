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
	steps []ToolExecutionStep
}

type ToolExecutionEngine struct {
	Running bool
	wg      *sync.WaitGroup
}

func (engine *ToolExecutionEngine) Execute(tes ToolExecutionSchema) {
	for _, step := range tes.steps {
		engine.wg.Add(1)
		go func() {
			step.tool.Execution.Execute(step.parameter)
			engine.wg.Done()
		}()
	}
	engine.wg.Wait()
}
