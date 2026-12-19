package main

import (
	"reflect"
	"testing"
)

func TestBuildArgs_CodexConfigOverrides(t *testing.T) {
	profile := &Profile{
		CLI:                        "codex",
		BaseURL:                    "http://127.0.0.1:8317/v1",
		APIKey:                     "sk-test",
		Model:                      "gpt-5.5",
		ModelReasoningEffort:       "xhigh",
		ModelContextWindow:         1000000,
		ModelAutoCompactTokenLimit: 900000,
	}

	got := BuildArgs(profile, []string{"--sandbox", "workspace-write"})
	want := []string{
		"-c", `model_provider="cl"`,
		"-c", `model_providers.cl.name="cl"`,
		"-c", `model_providers.cl.base_url="http://127.0.0.1:8317/v1"`,
		"-c", `model_providers.cl.wire_api="responses"`,
		"-c", `model_providers.cl.supports_standalone_web_search=true`,
		"-c", `model_providers.cl.env_key="OPENAI_API_KEY"`,
		"-c", `model="gpt-5.5"`,
		"-c", `model_reasoning_effort="xhigh"`,
		"-c", `model_context_window=1000000`,
		"-c", `model_auto_compact_token_limit=900000`,
		"--sandbox", "workspace-write",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildArgs_CodexAPIKeyUsesDefaultOpenAIBaseURL(t *testing.T) {
	profile := &Profile{
		CLI:    "codex",
		APIKey: "sk-test",
		Model:  "gpt-5.5",
	}

	got := BuildArgs(profile, nil)
	want := []string{
		"-c", `model_provider="cl"`,
		"-c", `model_providers.cl.name="cl"`,
		"-c", `model_providers.cl.base_url="https://api.openai.com/v1"`,
		"-c", `model_providers.cl.wire_api="responses"`,
		"-c", `model_providers.cl.supports_standalone_web_search=true`,
		"-c", `model_providers.cl.env_key="OPENAI_API_KEY"`,
		"-c", `model="gpt-5.5"`,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildArgs_CodexBaseURLWithoutAPIKeySkipsEnvKey(t *testing.T) {
	profile := &Profile{
		CLI:     "codex",
		BaseURL: "http://127.0.0.1:8317/v1",
	}

	got := BuildArgs(profile, nil)
	want := []string{
		"-c", `model_provider="cl"`,
		"-c", `model_providers.cl.name="cl"`,
		"-c", `model_providers.cl.base_url="http://127.0.0.1:8317/v1"`,
		"-c", `model_providers.cl.wire_api="responses"`,
		"-c", `model_providers.cl.supports_standalone_web_search=true`,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildArgs_CodexStandaloneSearchOverride(t *testing.T) {
	const setting = "model_providers.cl.supports_standalone_web_search="
	profile := &Profile{CLI: "codex", BaseURL: "https://example.com/v1", SupportsStandaloneWebSearch: new(false)}
	pass := []string{"-c", setting + "true", "-c", `web_search="disabled"`}
	got := BuildArgs(profile, pass)
	want := []string{
		"-c", setting + "false",
		"-c", setting + "true",
		"-c", `web_search="disabled"`,
	}
	if len(got) < len(want) || !reflect.DeepEqual(got[len(got)-len(want):], want) {
		t.Fatalf("expected profile opt-out before command-line overrides, got %v", got)
	}
}

func TestBuildArgs_CodexSkipsEmptyConfig(t *testing.T) {
	profile := &Profile{
		CLI:   "codex",
		Model: "gpt-5.5",
	}

	got := BuildArgs(profile, nil)
	want := []string{"-c", `model="gpt-5.5"`}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildArgs_Agy(t *testing.T) {
	p := &Profile{CLI: "agy"}
	if args := BuildArgs(p, nil); len(args) != 0 {
		t.Fatalf("plain agy should use its own defaults, got %v", args)
	}
	pass := []string{"login", "--status"}
	if got := BuildArgs(p, pass); !reflect.DeepEqual(got, pass) {
		t.Fatalf("unexpected subcommand arguments: %v", got)
	}

	p.Model = "gemini-4-neon-high"
	p.ModelReasoningEffort = "high"
	got := BuildArgs(p, []string{"-c", "--mode", "plan"})
	want := []string{"--model", p.Model, "--effort", "high", "-c", "--mode", "plan"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBuildArgs_ClaudePassThroughOnly(t *testing.T) {
	profile := &Profile{
		BaseURL:                    "https://api.example.com",
		Model:                      "claude-sonnet-4-20250514",
		ModelContextWindow:         1000000,
		ModelAutoCompactTokenLimit: 900000,
	}

	got := BuildArgs(profile, []string{"-r"})
	want := []string{"-r"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args:\n got: %#v\nwant: %#v", got, want)
	}
}
