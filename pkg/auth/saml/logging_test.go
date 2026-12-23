package saml

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestProvider_LogUserEmail(t *testing.T) {
	const email = "alice@example.com"

	for _, logUserEmail := range []bool{true, false} {
		p := &Provider{LogUserEmail: logUserEmail}

		var buf bytes.Buffer
		logger := zerolog.New(&buf)
		logger.Info().
			Func(p.logEmailFields(email, email)).
			Interface("saml_attributes", p.loggableAttributes(map[string][]string{"mail": {email}})).
			Send()

		if got := strings.Count(buf.String(), email); logUserEmail && got != 3 || !logUserEmail && got != 0 {
			t.Errorf("LogUserEmail is %v, got: %s", logUserEmail, buf.String())
		}
		if !strings.Contains(buf.String(), "mail") {
			t.Errorf("expected the attribute names to be logged, got: %s", buf.String())
		}
	}
}
