package embeddings

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
	"time"
)

const testConfigYAML = `
providers:
  - name: openai
    type: openai_compatible
    base_url: https://api.openai.com/v1
    api_key_env_var: TEST_EMBEDDING_API_KEY
    timeout: 15s
models:
  - name: text-embedding-3-small
    provider: openai
    upstream_model: text-embedding-3-small
    dimensions: 1536
    max_input_tokens: 8191
    multilingual: true
    enabled: true
`

func TestLoadConfigFromEnvParsesYAML(t *testing.T) {
	t.Setenv(ConfigYAMLEnvName, "")
	t.Setenv(ConfigEnvName, base64.StdEncoding.EncodeToString([]byte(testConfigYAML)))
	t.Setenv("TEST_EMBEDDING_API_KEY", "secret")

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if got := cfg.Providers[0].Timeout; got != 15*time.Second {
		t.Fatalf("timeout = %s, want 15s", got)
	}
	if got := cfg.Models[0].Name; got != "text-embedding-3-small" {
		t.Fatalf("model name = %q, want text-embedding-3-small", got)
	}
	t.Setenv("TEST_EMBEDDING_API_KEY", "rotated")
	if cfg.Providers[0].APIKey != "secret" {
		t.Fatal("API key was not stored in the config at startup")
	}
}

func TestLoadConfigFromEnvRequiresAPIKey(t *testing.T) {
	t.Setenv(ConfigYAMLEnvName, testConfigYAML)
	t.Setenv(ConfigEnvName, "invalid base64")
	t.Setenv("TEST_EMBEDDING_API_KEY", "")
	if err := os.Unsetenv("TEST_EMBEDDING_API_KEY"); err != nil {
		t.Fatal(err)
	}
	_, err := LoadConfigFromEnv()
	if err == nil ||
		!strings.Contains(
			err.Error(),
			`provider "openai" API key environment variable "TEST_EMBEDDING_API_KEY" is not set`,
		) {
		t.Fatalf("expected missing API key error, got %v", err)
	}
	t.Setenv("TEST_EMBEDDING_API_KEY", " ")
	_, err = LoadConfigFromEnv()
	if err == nil ||
		!strings.Contains(
			err.Error(),
			`provider "openai" API key environment variable "TEST_EMBEDDING_API_KEY" is empty`,
		) {
		t.Fatalf("expected empty API key error, got %v", err)
	}
	t.Setenv("TEST_EMBEDDING_API_KEY", "secret")
	cfg, err := LoadConfigFromEnv()
	if err != nil {
		t.Fatalf("load raw YAML config: %v", err)
	}
	if cfg.Providers[0].APIKey != "secret" {
		t.Fatal("API key was not loaded from the environment")
	}
	t.Setenv(
		ConfigYAMLEnvName,
		strings.ReplaceAll(
			testConfigYAML,
			"api_key_env_var: TEST_EMBEDDING_API_KEY",
			"api_key: old-key",
		),
	)
	_, err = LoadConfigFromEnv()
	if err == nil || !strings.Contains(err.Error(), "api_key_env_var is required") {
		t.Fatalf("expected missing api_key_env_var error, got %v", err)
	}
}
