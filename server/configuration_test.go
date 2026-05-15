package main

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validConfig() *configuration {
	return &configuration{
		FlashColor:            "#ff0000",
		FlashCount:            3,
		FlashDuration:         150,
		FlashOnDirectMessages: true,
		FlashOnMentions:       true,
		FlashWhenFocused:      false,
	}
}

func TestConfigurationClone(t *testing.T) {
	original := validConfig()
	clone := original.Clone()

	assert.Equal(t, original, clone)
	assert.NotSame(t, original, clone)

	clone.FlashColor = "#000000"
	assert.Equal(t, "#ff0000", original.FlashColor, "mutating clone must not affect original")
}

func TestConfigurationIsValid(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		require.NoError(t, validConfig().IsValid())
	})

	t.Run("FlashCount out of range", func(t *testing.T) {
		for _, count := range []int{0, -1, 11, 100} {
			cfg := validConfig()
			cfg.FlashCount = count
			err := cfg.IsValid()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "FlashCount")
		}
	})

	t.Run("FlashDuration out of range", func(t *testing.T) {
		for _, duration := range []int{0, 49, 501, 10000} {
			cfg := validConfig()
			cfg.FlashDuration = duration
			err := cfg.IsValid()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "FlashDuration")
		}
	})

	t.Run("FlashColor empty", func(t *testing.T) {
		cfg := validConfig()
		cfg.FlashColor = ""
		err := cfg.IsValid()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "FlashColor")
	})

	t.Run("FlashCount boundary values", func(t *testing.T) {
		for _, count := range []int{1, 10} {
			cfg := validConfig()
			cfg.FlashCount = count
			assert.NoError(t, cfg.IsValid())
		}
	})

	t.Run("FlashDuration boundary values", func(t *testing.T) {
		for _, duration := range []int{50, 500} {
			cfg := validConfig()
			cfg.FlashDuration = duration
			assert.NoError(t, cfg.IsValid())
		}
	})
}

func TestGetConfigurationReturnsDefaultsWhenUnset(t *testing.T) {
	p := &Plugin{}

	cfg := p.getConfiguration()

	require.NotNil(t, cfg)
	assert.Equal(t, "#ffffff", cfg.FlashColor)
	assert.Equal(t, 3, cfg.FlashCount)
	assert.Equal(t, 150, cfg.FlashDuration)
	assert.True(t, cfg.FlashOnDirectMessages)
	assert.True(t, cfg.FlashOnMentions)
	assert.False(t, cfg.FlashWhenFocused)
}

func TestGetConfigurationReturnsStoredConfig(t *testing.T) {
	p := &Plugin{configuration: validConfig()}

	cfg := p.getConfiguration()

	assert.Equal(t, "#ff0000", cfg.FlashColor)
}

func TestSetConfigurationStoresNewConfig(t *testing.T) {
	p := &Plugin{}
	cfg := validConfig()

	p.setConfiguration(cfg)

	assert.Same(t, cfg, p.configuration)
}

func TestSetConfigurationPanicsOnReuseOfSamePointer(t *testing.T) {
	p := &Plugin{configuration: validConfig()}

	assert.Panics(t, func() {
		p.setConfiguration(p.configuration)
	})
}

func TestSetConfigurationConcurrentSafe(t *testing.T) {
	p := &Plugin{}
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			p.setConfiguration(validConfig())
		}()
		go func() {
			defer wg.Done()
			_ = p.getConfiguration()
		}()
	}
	wg.Wait()
}
