fix(tools): give the model the API error's own message when a tool result is refused

When the API refuses a tool's result with a 400 or a 413, the session tool runner's error result is now `The API refused the result of tool '<name>': ` followed by the error's `Error()` text. It was the status and `error.message`, or the status's standard text.
