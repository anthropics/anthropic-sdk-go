fix(auth): send workload identity token requests through the HTTP client passed to `option.WithHTTPClient`

A proxy or a test double set with `option.WithHTTPClient` now sees `POST /v1/oauth/token` requests too.
