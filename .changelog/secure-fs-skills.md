fix(tools): refuse a skill archive with an unsafe path

An archive with `..`, a control or text-direction character or invalid UTF-8 in a path, or with the same path twice, is no longer installed at all, and only zip archives are. A `skills` directory that is an absolute symlink, or one that leads out of `Workdir`, is refused. A skill's files are now owner-only.
