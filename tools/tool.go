package tools

type ToolResult struct {
	Response string
}

type ToolParameter struct {
	Name string
	Type string
}

type ToolExecution interface {
	Execute(paramter map[string]string) ToolResult
}

type Tool struct {
	Name        string
	Description string
	Execution   ToolExecution
	Parameters  map[string]string
}
