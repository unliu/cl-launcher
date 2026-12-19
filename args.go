package main

import "strconv"

const codexProfileProvider = "cl"
const codexDefaultBaseURL = "https://api.openai.com/v1"

func BuildArgs(profile *Profile, passthrough []string) []string {
	args := []string{}
	switch profile.GetCLI() {
	case "codex":
		args = codexConfigArgs(profile)
	case "agy":
		if profile.Model != "" {
			args = append(args, "--model", profile.Model)
		}
		if profile.ModelReasoningEffort != "" {
			args = append(args, "--effort", profile.ModelReasoningEffort)
		}
	}
	return append(args, passthrough...)
}

func codexConfigArgs(profile *Profile) []string {
	var args []string
	addConfig := func(key, value string) {
		if value == "" {
			return
		}
		args = append(args, "-c", key+"="+strconv.Quote(value))
	}
	addIntConfig := func(key string, value int) {
		if value == 0 {
			return
		}
		args = append(args, "-c", key+"="+strconv.Itoa(value))
	}

	if profile.APIKey != "" || profile.BaseURL != "" {
		baseURL := profile.BaseURL
		if baseURL == "" {
			baseURL = codexDefaultBaseURL
		}
		addConfig("model_provider", codexProfileProvider)
		addConfig("model_providers."+codexProfileProvider+".name", codexProfileProvider)
		addConfig("model_providers."+codexProfileProvider+".base_url", baseURL)
		addConfig("model_providers."+codexProfileProvider+".wire_api", "responses")
		// Responses Lite needs the provider capability even when Codex search is enabled.
		search := profile.SupportsStandaloneWebSearch
		enabled := search == nil || *search
		args = append(args, "-c", "model_providers."+codexProfileProvider+".supports_standalone_web_search="+strconv.FormatBool(enabled))
		if profile.APIKey != "" {
			addConfig("model_providers."+codexProfileProvider+".env_key", "OPENAI_API_KEY")
		}
	}
	addConfig("model", profile.Model)
	addConfig("model_reasoning_effort", profile.ModelReasoningEffort)
	addIntConfig("model_context_window", profile.ModelContextWindow)
	addIntConfig("model_auto_compact_token_limit", profile.ModelAutoCompactTokenLimit)

	return args
}
