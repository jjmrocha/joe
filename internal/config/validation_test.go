package config

import (
	"testing"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestProviders(t *testing.T) {
	t.Run("holds every provider joe accepts", func(t *testing.T) {
		// given
		expected := []llm.Provider{llm.ProviderAnthropic, llm.ProviderLlamaCpp, llm.ProviderOllama, llm.ProviderOpenRouter}
		// when
		result := Providers()
		// then
		assert.Equal(t, expected, result)
	})

	t.Run("hands out a copy the caller may change", func(t *testing.T) {
		// given
		providers := Providers()
		providers[0] = "bogus"
		expected := []llm.Provider{llm.ProviderAnthropic, llm.ProviderLlamaCpp, llm.ProviderOllama, llm.ProviderOpenRouter}
		// when
		result := Providers()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestClassifierProviders(t *testing.T) {
	t.Run("holds every classifier provider joe accepts", func(t *testing.T) {
		// given
		expected := []decision.Provider{decision.ProviderLlamaCpp, decision.ProviderOllama, decision.ProviderOpenRouter}
		// when
		result := ClassifierProviders()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestRequiresAPIKey(t *testing.T) {
	testCases := []struct {
		provider llm.Provider
		expected bool
	}{
		{provider: llm.ProviderOpenRouter, expected: true},
		{provider: llm.ProviderAnthropic, expected: true},
		{provider: llm.ProviderOllama, expected: false},
		{provider: llm.ProviderLlamaCpp, expected: false},
	}

	for _, testCase := range testCases {
		t.Run("chat provider "+string(testCase.provider), func(t *testing.T) {
			// when
			result := RequiresAPIKey(testCase.provider)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}

	classifierCases := []struct {
		provider decision.Provider
		expected bool
	}{
		{provider: decision.ProviderOpenRouter, expected: true},
		{provider: decision.ProviderOllama, expected: false},
		{provider: decision.ProviderLlamaCpp, expected: false},
	}

	for _, testCase := range classifierCases {
		t.Run("classifier provider "+string(testCase.provider), func(t *testing.T) {
			// when
			result := RequiresAPIKey(testCase.provider)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
