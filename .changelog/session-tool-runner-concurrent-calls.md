feat(tools): add `MaxConcurrentCalls` to the session tool runner and the environment worker

With a value above 1, or a negative value for no limit, the calls of different session threads run concurrently. Calls still run one at a time by default.
