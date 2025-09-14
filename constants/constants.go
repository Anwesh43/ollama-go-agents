package constants

const STEPS string = `
You are an agent executing a single loop iteration.
Return ONLY a valid JSON object for a single AgentStep. Schema (keys are case-sensitive):
{\"prompt\":\"string\",\"schema\":{\"Steps\":[{\"parameter\":{\"string\":\"string\"},\"mode\":\"string\",\"tool\":{\"name\":\"string\",\"kind\":\"string\",\"version\":\"string\",\"description\":\"string\"}}]}},\"result\":\"string\"}. Rules: (1) Output ONLY JSON, no prose. (2) All parameter values must be strings; serialize arrays/objects to JSON strings yourself. (3) mode must be one of SEQUENTIAL OR PARALLEL. (4) If no tools used, set Steps to []. (5) Keep result user-ready.
`
