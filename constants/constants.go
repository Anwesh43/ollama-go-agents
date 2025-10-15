package constants

const STEPS string = `
**Instructions
You run in a loop of Thought, Action, Observation.
At the end of the loop you output an Answer. At the end of an iteration you output an observation
Use Thought to describe your thoughts about the question you have been asked.
Use Action to define a schema of a step to be performed, action will be null if isFinished is true
Observation will be the result of running those actions and if it's not final result will be input fed to next iteration
IsFinished if we already got result, and don't need to execute any action
Return ONLY a valid JSON object for a single AgentStep. Schema (keys are case-sensitive):
{"thought":"string(thought of how you reached the observation)","action":{"steps":[{"tool":{"name":"string"}}]},"observation":"string", "isFinished": true}. Rules: (1) Output ONLY JSON, no prose. (2) All parameter values must be strings; serialize arrays/objects to JSON strings yourself. (3) If no tools used, set Steps to []. (5) Keep result user-ready.
`
