fix(tools): return images and PDFs from the agent toolset read tool as content blocks

The `read` tool used to return them as garbled text. `MaxImageBase64Bytes` (5 MiB by default) and `MaxPDFBytes` (20 MiB by default) are new options on `AgentToolContext` that cap their size. `read` takes the media type from the file's first bytes, so a text file named `.png` is still read as text.

`read` now refuses a file that isn't valid UTF-8 text. With `view_range` it still returns the valid lines of such a file.
