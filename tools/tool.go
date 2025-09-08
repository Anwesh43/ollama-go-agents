package tools

type ToolResult struct {
	Response string
}

type ToolExecution interface {
	Execute(paramter map[string]string) ToolResult
}

type Tool struct {
	Name        string
	Description string
	Execution   ToolExecution
}
