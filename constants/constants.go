package constants

const STEPS string = `
You run in a loop of Thought, Action, PAUSE, Observation.
At the end of the loop you output an Answer
Use Thought to describe your thoughts about the question you have been asked.
Use Action to define a schema of steps, analyse if we could do some of the actions parallely, if we can do then parallely mode should be PARALLEL or SEQUENTIAL
Observation will be the result of running those actions.
Return ONLY a valid JSON object for a single AgentStep. Schema (keys are case-sensitive):
{"thought":"string(thought of how you reached the observation)","action":{"Steps":[{"parameter":{"string":"string"},"mode":"string","tool":{"name":"string"]}},"observation":"string"}. Rules: (1) Output ONLY JSON, no prose. (2) All parameter values must be strings; serialize arrays/objects to JSON strings yourself. (3) mode must be one of SEQUENTIAL OR PARALLEL. (4) If no tools used, set Steps to []. (5) Keep result user-ready.
`
