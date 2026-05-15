package main

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOnActivateRegistersCommand(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)

	api.On("RegisterCommand", mock.MatchedBy(func(cmd *model.Command) bool {
		return cmd != nil && cmd.Trigger == "screenflash"
	})).Return(nil)

	p := &Plugin{}
	p.SetAPI(api)

	require.NoError(t, p.OnActivate())
}

func TestOnConfigurationChangeAppliesDefaultsAndBroadcasts(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)

	api.On("LoadPluginConfiguration", mock.AnythingOfType("*main.configuration")).Run(func(args mock.Arguments) {
		cfg := args.Get(0).(*configuration)
		// Simulate first install: zero values for numeric/empty fields.
		cfg.FlashColor = ""
		cfg.FlashCount = 0
		cfg.FlashDuration = 0
		cfg.FlashOnDirectMessages = true
		cfg.FlashOnMentions = true
		cfg.FlashWhenFocused = false
	}).Return(nil)

	var capturedPayload map[string]any
	api.On("PublishWebSocketEvent",
		"config_update",
		mock.AnythingOfType("map[string]interface {}"),
		mock.MatchedBy(func(b *model.WebsocketBroadcast) bool {
			return b != nil
		}),
	).Run(func(args mock.Arguments) {
		capturedPayload = args.Get(1).(map[string]any)
	}).Return()

	api.On("LogInfo", mock.Anything).Return()

	p := &Plugin{}
	p.SetAPI(api)

	require.NoError(t, p.OnConfigurationChange())

	cfg := p.getConfiguration()
	assert.Equal(t, "#ffffff", cfg.FlashColor, "FlashColor should default to white")
	assert.Equal(t, 3, cfg.FlashCount, "FlashCount should default to 3")
	assert.Equal(t, 150, cfg.FlashDuration, "FlashDuration should default to 150")

	require.NotNil(t, capturedPayload)
	configJSON, ok := capturedPayload["config"].(string)
	require.True(t, ok, "broadcast payload must contain config string")

	var broadcast map[string]any
	require.NoError(t, json.Unmarshal([]byte(configJSON), &broadcast))
	assert.Equal(t, "#ffffff", broadcast["FlashColor"])
	assert.Equal(t, float64(3), broadcast["FlashCount"])
	assert.Equal(t, float64(150), broadcast["FlashDuration"])
}

func TestOnConfigurationChangePropagatesLoadError(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)

	loadErr := errors.New("load failed")
	api.On("LoadPluginConfiguration", mock.Anything).Return(loadErr)
	api.On("LogError", mock.Anything, mock.Anything, mock.Anything).Return()

	p := &Plugin{}
	p.SetAPI(api)

	err := p.OnConfigurationChange()
	require.Error(t, err)
	assert.Same(t, loadErr, err)
}

func TestUserHasLoggedInBroadcastsConfigToUser(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)

	userID := model.NewId()

	var capturedBroadcast *model.WebsocketBroadcast
	var capturedPayload map[string]any
	api.On("PublishWebSocketEvent",
		"config_update",
		mock.AnythingOfType("map[string]interface {}"),
		mock.AnythingOfType("*model.WebsocketBroadcast"),
	).Run(func(args mock.Arguments) {
		capturedPayload = args.Get(1).(map[string]any)
		capturedBroadcast = args.Get(2).(*model.WebsocketBroadcast)
	}).Return()

	p := &Plugin{configuration: validConfig()}
	p.SetAPI(api)

	p.UserHasLoggedIn(&plugin.Context{}, &model.User{Id: userID})

	require.NotNil(t, capturedBroadcast)
	assert.Equal(t, userID, capturedBroadcast.UserId, "broadcast should target the logged-in user only")

	configJSON, ok := capturedPayload["config"].(string)
	require.True(t, ok)
	var broadcast map[string]any
	require.NoError(t, json.Unmarshal([]byte(configJSON), &broadcast))
	assert.Equal(t, "#ff0000", broadcast["FlashColor"])
}
