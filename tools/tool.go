package tools

type Tool struct {
	Name        string
	Description string
	Execution   ToolExecution
}
type ToolResult struct {
	Response string
}

type ToolExecution interface {
	Execute(paramter map[string]string) ToolResult
}
