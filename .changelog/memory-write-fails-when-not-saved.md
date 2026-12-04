fix(environments): fail a `write` or `edit` that the memory store does not save

In the environment worker, a `write` or `edit` of a memory file now uploads the content first. If the store refuses it, another session changed the memory, or the store does not confirm the upload within 30 seconds, the call returns an error with the reason. The content is then not written to the file. After a conflict, the worker downloads the other session's version. If the store saved an upload that it did not confirm, the next sync downloads it.

The call also fails for the store's `.anthropic-memory-store` file, a path with a backslash, a folder that lost that file, and an `edit` of a file that is not valid UTF-8. A memory whose name is another spelling of `.anthropic-memory-store` no longer syncs.

After the first download, each try of a background sync request now times out after 30 seconds, whatever the client's request timeout is.
