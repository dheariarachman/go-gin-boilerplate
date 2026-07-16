package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	os.Unsetenv("MISSING_KEY")
	if got := getEnv("MISSING_KEY", "fallback"); got != "fallback" {
		t.Errorf("getEnv(missing) = %q, want %q", got, "fallback")
	}

	os.Setenv("PRESENT_KEY", "value")
	defer os.Unsetenv("PRESENT_KEY")
	if got := getEnv("PRESENT_KEY", "fallback"); got != "value" {
		t.Errorf("getEnv(present) = %q, want %q", got, "value")
	}
}

func TestGetEnvAsBool(t *testing.T) {
	os.Setenv("BOOL_KEY", "true")
	defer os.Unsetenv("BOOL_KEY")
	if !getEnvAsBool("BOOL_KEY", false) {
		t.Error("getEnvAsBool(true) = false, want true")
	}
	if getEnvAsBool("MISSING_BOOL", false) {
		t.Error("getEnvAsBool(missing) = true, want false (default)")
	}
}

func TestDSN(t *testing.T) {
	c := DBConfig{Host: "h", Port: "5432", User: "u", Password: "p", Name: "n", SSLMode: "disable"}
	want := "host=h port=5432 user=u password=p dbname=n sslmode=disable"
	if got := c.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}
