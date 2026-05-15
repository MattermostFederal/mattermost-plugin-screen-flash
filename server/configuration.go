package main

import (
	"reflect"

	"github.com/pkg/errors"
)

// configuration holds the plugin settings loaded from plugin.json's settings_schema.
// Field names must exactly match the "key" values in plugin.json.
type configuration struct {
	// FlashColor is any valid CSS color value for the overlay (e.g. "#ffffff", "#ff0000").
	FlashColor string `json:"FlashColor"`

	// FlashCount is the number of flash cycles per notification (clamped 1–10).
	FlashCount int `json:"FlashCount"`

	// FlashDuration is the length of each flash on/off cycle in milliseconds (clamped 50–500).
	FlashDuration int `json:"FlashDuration"`

	// FlashOnDirectMessages enables flashing for DMs and group messages.
	FlashOnDirectMessages bool `json:"FlashOnDirectMessages"`

	// FlashOnMentions enables flashing when the user is @mentioned.
	FlashOnMentions bool `json:"FlashOnMentions"`

	// FlashWhenFocused enables flashing even when the Mattermost window is active.
	FlashWhenFocused bool `json:"FlashWhenFocused"`
}

// Clone returns a deep copy of the configuration.
func (c *configuration) Clone() *configuration {
	clone := *c
	return &clone
}

// IsValid performs basic sanity checks on configuration values.
func (c *configuration) IsValid() error {
	if c.FlashCount < 1 || c.FlashCount > 10 {
		return errors.Errorf("FlashCount must be between 1 and 10, got %d", c.FlashCount)
	}
	if c.FlashDuration < 50 || c.FlashDuration > 500 {
		return errors.Errorf("FlashDuration must be between 50 and 500ms, got %d", c.FlashDuration)
	}
	if c.FlashColor == "" {
		return errors.New("FlashColor must not be empty")
	}
	return nil
}

// getConfiguration returns the current plugin configuration under a read lock.
func (p *Plugin) getConfiguration() *configuration {
	p.configurationLock.RLock()
	defer p.configurationLock.RUnlock()

	if p.configuration == nil {
		return &configuration{
			FlashColor:            "#ffffff",
			FlashCount:            3,
			FlashDuration:         150,
			FlashOnDirectMessages: true,
			FlashOnMentions:       true,
			FlashWhenFocused:      false,
		}
	}

	return p.configuration
}

// setConfiguration replaces the current configuration under a write lock.
func (p *Plugin) setConfiguration(configuration *configuration) {
	p.configurationLock.Lock()
	defer p.configurationLock.Unlock()

	if configuration != nil && p.configuration == configuration {
		if reflect.ValueOf(*configuration).NumField() == 0 {
			return
		}
		panic("setConfiguration called with the existing configuration")
	}

	p.configuration = configuration
}
