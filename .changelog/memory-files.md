fix(tools): keep the memory sync inside its folders

A symlink in the workdir can no longer lead the sync out of it. Memory files with a backslash in their name now sync, and ones with control or text-direction characters or invalid UTF-8 no longer do. A write to a memory file keeps its mode.
