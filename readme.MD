# ollama-go-agents

A tiny, hackable Go library for building **tool-using LLM agents** on top of **Ollama**. It includes:

* A minimal **Tool** interface (function-calling)
* A lightweight **execution engine** that can run tools in **parallel or sequentially**
* A simple **Agent** wrapper that plugs tools into an LLM
* An **Ollama client** for chat + streaming

> Repo: `github.com/Anwesh43/ollama-go-agents`. Folders include `agents/`, `clients/`, `engine/`, and `tools/`. ([GitHub][1])

---

## ✨ Features

* **Tool interface** with strongly-typed parameter map and `ToolResult`
* **Parallel** & **sequential** tool execution via an execution schema
* **Agent** that chooses/executes tools and synthesizes answers
* **Ollama** chat & streaming helpers (works with local models like `llama3.2`) ([GitHub][2])

---

## 🔧 Prerequisites

1. **Go 1.22+**
2. **Ollama** installed and a model pulled (e.g., `llama3.2`):

```bash
# Install Ollama (see official repo)
# Pull a model to run locally
ollama pull llama3.2
```

You can list/show models with `ollama list` / `ollama show`. ([GitHub][2])

---

## 🚀 Getting Started

```bash
git clone https://github.com/Anwesh43/ollama-go-agents.git
cd ollama-go-agents
go mod tidy
go run .
```

> Make sure the Ollama daemon is running (usually starts automatically). Then `go run .` will execute the sample in `main.go`. ([GitHub][3])

---

## 🧠 Core Concepts

### Tool

Implement a tool by satisfying the `Execute(parameter map[string]string) tools.ToolResult` method.

Example tools in this repo:

```go
type AddToolExn struct{}
func (ate *AddToolExn) Execute(parameter map[string]string) tools.ToolResult {
    // read a,b → return a+b
}
```

> Similar `SubToolExn` and `MulToolExn` are provided in `main.go` as examples.

### Execution Engine

Orchestrates tools using a **schema** of `ToolExecutionStep`s. You can run:

* **Parallel mode**: fire multiple tools at once
* **Sequential mode**: call `Execute` multiple times with single-step schemas in order

```go
addParStep := engine.NewToolExecutionStep(
  map[string]string{"a":"10","b":"20"},
  engine.PARALLEL_MODE,
  addTool,
)

schema := engine.ToolExecutionSchema{Steps: []engine.ToolExecutionStep{
  addParStep, subParStep, mulParStep,
}}

executionEngine := engine.NewToolExecutionEngine()
executionEngine.Execute(schema, map[string]tools.Tool{})
for _, res := range executionEngine.GetResults() {
  fmt.Println(res.Response) // 30, 10, 200
}
```

### Agent

Wraps an LLM with tools and a system prompt:

```go
tools := []tools.Tool{addTool, subTool, mulTool}
agent := agents.NewAgent("You are a helpful mathematics assistant", tools)
agent.Invoke("Add 20 and 30. Subtract 50 from 20. Multiply their result")
```

### Ollama Client

Utilities for chat & streaming with a local model (e.g., `llama3.2`). The repo includes commented examples for:

* `Generate` / `GenerateStream`
* `ChatStream` with a simple REPL (`ScanInput`)
  See the code comments in `main.go` for usage. ([GitHub][3])

---

## 📂 Project Structure

```
.
├─ agents/      # Agent wrapper (prompting + tool wiring)
├─ clients/     # Ollama client (chat, streaming, history)
├─ engine/      # Tool execution engine (parallel & sequential)
├─ tools/       # Tool types and ToolResult
├─ main.go      # End-to-end demo (math tools + agent)
└─ go.mod
```

> Top-level folders as shown on the repo page. ([GitHub][1])

---

## 🧩 Example: Math Tools (from `main.go`)

* Defines `add_numbers`, `sub_numbers`, `mul_numbers`
* Runs **parallel** execution for three tools
* Runs **sequential** execution in three steps
* Creates an **Agent** with the tools and invokes it on a multi-step math prompt

You can adapt the pattern to any external function: REST calls, DB queries, filesystem ops, etc.

---

## 🛠️ Create Your Own Tool

1. Implement `Execute(parameter map[string]string) tools.ToolResult`
2. Describe your tool:

```go
myTool := tools.Tool{
  Name:        "lookup_weather",
  Description: "Get today's weather for a given city: { city: string }",
  Execution:   &MyWeatherTool{},
}
```

3. Add it to an agent or to an execution schema.

---

## 🧪 Running the Demo

```bash
# With an Ollama model available (e.g., llama3.2):
go run .
```

Expected console output (abridged):

```
RESPONSE FOR PARALLEL TOOLS
30
10
200
Result1 30
Result2 10
Result3 200
```

Then the agent call will run your math instruction with tool usage.

---

## 🤝 Contributing

PRs and issues welcome! (Add tests, improve docs, or contribute more tool examples—web, DB, filesystem, etc.)

---

## 📜 License

If you add a license file, mention it here (e.g., MIT). Currently unspecified.

---

## 📎 References

* **Repo landing page / file layout** — confirms folders and entrypoint (`main.go`). ([GitHub][1])
* **Ollama CLI** — install & model commands (`pull`, `list`, `show`). ([GitHub][2])

---

### Roadmap (nice-to-have)

* Built-in JSON schema for tool parameters
* Tracing & timing for steps
* Streaming agent replies with tool interleaving
* Model-agnostic client interface (OpenAI/Claude/Groq) behind a single adapter

---

If you want, I can also add a minimal `examples/` folder and split the demo into `examples/math/`.

[1]: https://github.com/Anwesh43/ollama-go-agents "GitHub - Anwesh43/ollama-go-agents: Go agent library with ollama models"
[2]: https://github.com/ollama?utm_source=chatgpt.com "Ollama"
[3]: https://github.com/Anwesh43/ollama-go-agents/blob/master/main.go "ollama-go-agents/main.go at master · Anwesh43/ollama-go-agents · GitHub"
