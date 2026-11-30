fix(environments): claim a work item before serving it and do not stop items whose lease was lost

- The poller's `AutoStop` now sends a force stop.
- `HandleItem` logs a failure instead of returning it if the lease was lost.
- Memory files are also uploaded when the session goes idle, and the skills of subagents are downloaded too. Of two skills with one name, the first is kept (was the last).
