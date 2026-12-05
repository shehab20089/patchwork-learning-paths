// Package coachtest helps tests that run the real Claude client.
package coachtest

import (
	"os"
	"testing"
)

// credentialSettings are the environment variables in which the Claude SDK
// looks for credentials.
var credentialSettings = []string{
	"ANTHROPIC_API_KEY",
	"ANTHROPIC_AUTH_TOKEN",
	"ANTHROPIC_PROFILE",
	"ANTHROPIC_FEDERATION_RULE_ID",
	"ANTHROPIC_ORGANIZATION_ID",
	"ANTHROPIC_IDENTITY_TOKEN_FILE",
	"ANTHROPIC_IDENTITY_TOKEN",
	"ANTHROPIC_CUSTOM_HEADERS", // can carry an Authorization header
}

// NoCredentials hides, until the test ends, every place where the Claude SDK
// looks for credentials: the environment variables, and the sign-in made
// with "ant auth login". A test then runs the same way on a machine that is
// signed in as on one that is not.
func NoCredentials(t testing.TB) {
	t.Helper()
	for _, name := range credentialSettings {
		t.Setenv(name, "") // puts the old value back when the test ends
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}
	}
	// The sign-in is a file in the settings folder of the SDK. A new, empty
	// folder holds none.
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
}
