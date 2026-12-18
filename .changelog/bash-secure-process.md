refactor(tools): run the bash tool through the internal process module

When the shell is stopped, jobs in a process group or session of their own are stopped too. Control characters such as `\r` are removed from the output, and at most 8 MiB of each of stdout and stderr is kept. Empty and relative entries of `PATH` and of variables such as `LD_LIBRARY_PATH` are dropped.
