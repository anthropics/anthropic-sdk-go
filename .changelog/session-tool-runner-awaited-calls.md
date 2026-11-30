fix(tools): run only the session tool calls that the session is waiting on

- The context of a running tool is cancelled when the session no longer accepts its result or the runner stops. The default `ToolTimeout` is 325 seconds (was 120).
- `bash` keeps one shell for each session thread.
- A permanent API error from reading the session, such as the 404 for a deleted session, is returned from `Err`.
