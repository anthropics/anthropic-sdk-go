fix(tools): protect read-only directories from paths with another spelling

On a disk that finds a file under several spellings of its name, as the macOS default does with letter case, `write` and `edit` could change a file in one of the `ReadOnlyRoots` through another spelling of its path. They now return an error. They also return an error when they cannot check whether a path is in one of these directories, for example because the directory cannot be looked up.
