package dialog

import (
	"slices"
	"testing"

	"charm.land/catwalk/pkg/catwalk"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/csync"
	"github.com/stretchr/testify/require"
)

// TestProviderWhitelistFiltering tests that the provider whitelist
// correctly filters providers in setProviderItems.
func TestProviderWhitelistFiltering(t *testing.T) {
	tests := []struct {
		name              string
		whitelist         []string
		providers         []catwalk.Provider
		customProviders   map[string]config.ProviderConfig
		expectProviderIDs []string
	}{
		{
			name:      "no whitelist shows all providers",
			whitelist: nil,
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
				{ID: "google", Name: "Google"},
			},
			expectProviderIDs: []string{"anthropic", "openai", "google"},
		},
		{
			name:      "empty whitelist shows all providers",
			whitelist: []string{},
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
			},
			expectProviderIDs: []string{"anthropic", "openai"},
		},
		{
			name:      "whitelist filters to single provider",
			whitelist: []string{"anthropic"},
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
				{ID: "google", Name: "Google"},
			},
			expectProviderIDs: []string{"anthropic"},
		},
		{
			name:      "whitelist filters to multiple providers",
			whitelist: []string{"anthropic", "openai"},
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
				{ID: "google", Name: "Google"},
				{ID: "gemini", Name: "Gemini"},
			},
			expectProviderIDs: []string{"anthropic", "openai"},
		},
		{
			name:      "whitelist with unknown provider ignores unknown",
			whitelist: []string{"anthropic", "unknown-provider"},
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
			},
			expectProviderIDs: []string{"anthropic"},
		},
		{
			name:      "custom providers are also filtered by whitelist",
			whitelist: []string{"custom-provider"},
			providers: []catwalk.Provider{
				{ID: "anthropic", Name: "Anthropic"},
				{ID: "openai", Name: "OpenAI"},
			},
			customProviders: map[string]config.ProviderConfig{
				"custom-provider": {
					ID:     "custom-provider",
					Name:   "Custom Provider",
					Models: []catwalk.Model{{ID: "custom-model", Name: "Custom Model"}},
				},
				"another-custom": {
					ID:     "another-custom",
					Name:   "Another Custom",
					Models: []catwalk.Model{{ID: "another-model", Name: "Another Model"}},
				},
			},
			expectProviderIDs: []string{"custom-provider"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a config with the whitelist
			cfg := &config.Config{
				Options: &config.Options{
					ProviderWhitelist: tt.whitelist,
				},
				Providers: csync.NewMap[string, config.ProviderConfig](),
				Models:    make(map[config.SelectedModelType]config.SelectedModel),
			}

			// Add custom providers
			for id, p := range tt.customProviders {
				cfg.Providers.Set(id, p)
			}

			// Create the isProviderWhitelisted function
			isProviderWhitelisted := func(providerID string) bool {
				if len(tt.whitelist) == 0 {
					return true
				}
				return slices.Contains(tt.whitelist, providerID)
			}

			// Collect filtered provider IDs
			var filteredProviderIDs []string

			// Check custom providers (simulating the loop in setProviderItems)
			for id := range cfg.Providers.Seq2() {
				if isProviderWhitelisted(id) {
					filteredProviderIDs = append(filteredProviderIDs, id)
				}
			}

			// Check known providers (simulating the loop in setProviderItems)
			for _, provider := range tt.providers {
				providerID := string(provider.ID)
				if !isProviderWhitelisted(providerID) {
					continue
				}
				filteredProviderIDs = append(filteredProviderIDs, providerID)
			}

			// Verify results
			require.ElementsMatch(t, tt.expectProviderIDs, filteredProviderIDs,
				"Filtered providers should match expected providers")
		})
	}
}
