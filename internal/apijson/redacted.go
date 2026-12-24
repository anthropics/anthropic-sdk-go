package apijson

import (
	"fmt"
	"io"
)

// Redacted prints as REDACTED, and so does a struct that embeds it.
type Redacted struct{}

func (Redacted) Format(s fmt.State, _ rune) { io.WriteString(s, "REDACTED") }
