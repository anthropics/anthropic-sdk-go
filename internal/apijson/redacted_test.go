package apijson

import (
	"fmt"
	"testing"
)

func TestRedacted(t *testing.T) {
	type redacted = Redacted
	value := struct {
		Value string
		redacted
	}{Value: "FAKE_not_a_secret"}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x"} {
		if printed := fmt.Sprintf(verb, value); printed != "REDACTED" {
			t.Errorf("%s printed %s", verb, printed)
		}
	}
}
