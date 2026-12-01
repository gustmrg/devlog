package cmd

import "testing"

func TestCanonicalConfigKeyIsCaseInsensitive(t *testing.T) {
	got, err := canonicalConfigKey("github.tokenEnvVar")
	if err != nil {
		t.Fatal(err)
	}
	if got != "github.tokenenvvar" {
		t.Fatalf("key = %q, want github.tokenenvvar", got)
	}
}

func TestCanonicalConfigKeyRejectsUnknownKey(t *testing.T) {
	if _, err := canonicalConfigKey("github.token"); err == nil {
		t.Fatal("unknown key was accepted")
	}
}
