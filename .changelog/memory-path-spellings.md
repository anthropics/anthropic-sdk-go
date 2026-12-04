fix(environments): check memory files whose path is spelled another way

Some disks find a file under several spellings of its name. The macOS default ignores letter case, for example. In the environment worker, a `write` to `NOTE.md` on such a disk now updates the memory `note.md`, and a `write` or `edit` that spells the path of a memory folder in another way fails. On any disk, a `write` or `edit` outside the memory folders fails while one of these folders cannot be looked up.
