fix(client): keep header params out of other calls that reuse options

When calls shared an options slice with spare capacity, a header param of one call, such as `UserProfileID`, could be sent with another.
