fix(tools): keep the agent toolset's file tools in their directories while symlinks change

`read`, `write`, `edit`, `glob` and `grep` now refuse a path through an absolute symlink. Relative symlinks that stay inside `Workdir`, or inside one of `AllowedRoots`, still work. Names with control or text-direction characters or invalid UTF-8 are refused, and `glob` and the built-in `grep` leave them out.
