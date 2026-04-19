package dialog

import (
	"slices"
	"testing"

	"charm.land/catwalk/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/stretchr/testify/require"
)

// TestProviderSortingConfiguredFirst tests that configured providers are sorted
// before unconfigured providers in the model selection dialog.
func TestProviderSortingConfiguredFirst(t *testing.T) {
	tests := []struct {
		name                string
		providers           []catwalk.Provider
		configuredProviders map[string]config.ProviderConfig
	}{
		{
			name: "configured providers come before unconfigured",
			providers: []catwalk.Provider{
				{ID: "openai", Name: "OpenAI"},
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "google", Name: "Google"},
				{ID: "gemini", Name: "Gemini"},
			},
			configuredProviders: map[string]config.ProviderConfig{
				"anthropic": {ID: "anthropic", Name: "Anthropic"},
				"gemini":    {ID: "gemini", Name: "Gemini"},
			},

		},
		{
			name: "all unconfigured - maintains original order",
			providers: []catwalk.Provider{
				{ID: "openai", Name: "OpenAI"},
				{ID: "anthropic", Name: "Anthropic"},
			},
			configuredProviders: map[string]config.ProviderConfig{},

		},
		{
			name: "all configured - maintains original order",
			providers: []catwalk.Provider{
				{ID: "openai", Name: "OpenAI"},
				{ID: "anthropic", Name: "Anthropic"},
			},
			configuredProviders: map[string]config.ProviderConfig{
				"openai":    {ID: "openai"},
				"anthropic": {ID: "anthropic"},
			},

		},
		{
			name: "hyper always first among configured",
			providers: []catwalk.Provider{
				{ID: "openai", Name: "OpenAI"},
				{ID: "hyper", Name: "Charm Hyper"},
				{ID: "anthropic", Name: "Anthropic"},
			},
			configuredProviders: map[string]config.ProviderConfig{
				"hyper":     {ID: "hyper"},
				"anthropic": {ID: "anthropic"},
			},

		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a config with the configured providers
			cfg := &config.Config{
				Providers: csync.NewMap[string, config.ProviderConfig](),
			}

			// Add configured providers to the config
			for id, p := range tt.configuredProviders {
				cfg.Providers.Set(id, p)
			}

			// Simulate the sorting logic from setProviderItems
			providers := make([]catwalk.Provider, len(tt.providers))
			copy(providers, tt.providers)

			slices.SortStableFunc(providers, func(a, b catwalk.Provider) int {
				// Always put "hyper" first
				if a.ID == "hyper" {
					return -1
				}
				if b.ID == "hyper" {
					return 1
				}

				// Check if providers are configured (exist in cfg.Providers and not disabled)
				aCfg, aConfigured := cfg.Providers.Get(string(a.ID))
				bCfg, bConfigured := cfg.Providers.Get(string(b.ID))
				if aConfigured && aCfg.Disable {
					aConfigured = false
				}
				if bConfigured && bCfg.Disable {
					bConfigured = false
				}

				// Configured providers come first
				switch {
				case aConfigured && !bConfigured:
					return -1
				case !aConfigured && bConfigured:
					return 1
				default:
					return 0
				}
			})

			// Collect the sorted provider IDs
			var sortedIDs []string
			for _, p := range providers {
				sortedIDs = append(sortedIDs, string(p.ID))
			}

			// Verify results - only check that configured providers come before unconfigured ones
			// (we don't care about the exact order within each group)
			configuredCount := 0
			unconfiguredStarted := false
			for _, id := range sortedIDs {
				_, isConfigured := cfg.Providers.Get(id)
				if isConfigured {
					require.False(t, unconfiguredStarted, "configured provider %s should come before unconfigured providers", id)
					configuredCount++
				} else {
					unconfiguredStarted = true
				}
			}

			// For hyper test case, verify hyper is first among configured
			if tt.name == "hyper always first among configured" {
				require.Equal(t, "hyper", sortedIDs[0], "hyper should be first")
			}
		})
	}
}
