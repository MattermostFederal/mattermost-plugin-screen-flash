package main

import (
	"encoding/json"
	"sync"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// Plugin implements the Mattermost plugin interface.
type Plugin struct {
	plugin.MattermostPlugin

	configurationLock sync.RWMutex
	configuration     *configuration
}

// OnActivate is called when the plugin is first loaded.
func (p *Plugin) OnActivate() error {
	return p.API.RegisterCommand(getCommand())
}

// OnConfigurationChange is called by Mattermost whenever plugin settings
// are saved in System Console. We reload the config and immediately push
// it to all connected clients via WebSocket so changes take effect
// without anyone needing to refresh their browser.
func (p *Plugin) OnConfigurationChange() error {
	cfg := new(configuration)

	if err := p.API.LoadPluginConfiguration(cfg); err != nil {
		p.API.LogError("Failed to load plugin configuration", "error", err.Error())
		return err
	}

	// Apply safe defaults for zero values (can happen on first install).
	if cfg.FlashColor == "" {
		cfg.FlashColor = "#ffffff"
	}
	if cfg.FlashCount == 0 {
		cfg.FlashCount = 3
	}
	if cfg.FlashDuration == 0 {
		cfg.FlashDuration = 150
	}

	p.setConfiguration(cfg)

	// Push the config to all connected browser clients immediately.
	// This is the reliable approach for Cloud where clients cannot
	// read plugin config from the REST API directly.
	p.pushConfigToClients(cfg)

	return nil
}

// pushConfigToClients broadcasts the current plugin configuration to all
// connected clients via a WebSocket event. The webapp listens for this
// event and updates its local config immediately on receipt.
func (p *Plugin) pushConfigToClients(cfg *configuration) {
	payload, err := json.Marshal(map[string]any{
		"FlashColor":            cfg.FlashColor,
		"FlashCount":            cfg.FlashCount,
		"FlashDuration":         cfg.FlashDuration,
		"FlashOnDirectMessages": cfg.FlashOnDirectMessages,
		"FlashOnMentions":       cfg.FlashOnMentions,
		"FlashWhenFocused":      cfg.FlashWhenFocused,
	})
	if err != nil {
		p.API.LogError("Failed to marshal config for WebSocket push", "error", err.Error())
		return
	}

	p.API.PublishWebSocketEvent(
		"config_update",
		map[string]any{
			"config": string(payload),
		},
		// Broadcast to ALL connected users — every browser session gets
		// the updated config immediately when an admin saves settings.
		&model.WebsocketBroadcast{},
	)

	p.API.LogInfo("Config pushed to all clients via WebSocket")
}

// UserHasLoggedIn is called when a user logs in or connects a new session.
// We push the config to their session so they get the right settings
// immediately without waiting for a config_update event.
func (p *Plugin) UserHasLoggedIn(c *plugin.Context, user *model.User) {
	cfg := p.getConfiguration()

	payload, err := json.Marshal(map[string]any{
		"FlashColor":            cfg.FlashColor,
		"FlashCount":            cfg.FlashCount,
		"FlashDuration":         cfg.FlashDuration,
		"FlashOnDirectMessages": cfg.FlashOnDirectMessages,
		"FlashOnMentions":       cfg.FlashOnMentions,
		"FlashWhenFocused":      cfg.FlashWhenFocused,
	})
	if err != nil {
		return
	}

	p.API.PublishWebSocketEvent(
		"config_update",
		map[string]any{
			"config": string(payload),
		},
		&model.WebsocketBroadcast{
			UserId: user.Id,
		},
	)
}
