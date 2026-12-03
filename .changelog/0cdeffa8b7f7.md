fix(client): name the host, not the URL, when a connection fails

The returned error now wraps the `*url.Error`, so the type assertion `err.(*url.Error)` no longer matches. `errors.As`, `errors.Is` and `err.(net.Error)` work as before.
