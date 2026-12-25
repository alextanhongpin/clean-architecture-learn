package domain_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// holder is a struct that carries a Secret, as messages between features do.
type holder struct{ Value domain.Secret }

func TestSecretIsRedacted(t *testing.T) {
	// The raw value must not appear, nor its hex form from %x.
	leaks := func(s string) bool {
		return strings.Contains(s, "secret") || strings.Contains(strings.ToLower(s), "736563726574")
	}
	for _, value := range []any{domain.Secret("secret"), holder{"secret"}, &holder{"secret"}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x", "%X"} {
			if got := fmt.Sprintf(verb, value); leaks(got) {
				t.Errorf("%s of %T leaks the secret: %s", verb, value, got)
			}
		}

		var logs bytes.Buffer
		slog.New(slog.NewTextHandler(&logs, nil)).Info("text", "value", value)
		slog.New(slog.NewJSONHandler(&logs, nil)).Info("json", "value", value)
		if leaks(logs.String()) {
			t.Errorf("logging %T leaks the secret: %s", value, logs.String())
		}
	}
}

func TestSecretRefusesToMarshal(t *testing.T) {
	for _, value := range []any{domain.Secret("secret"), holder{"secret"}} {
		if got, err := json.Marshal(value); err == nil {
			t.Errorf("json.Marshal(%T) = %s, want an error", value, got)
		}
	}
}
