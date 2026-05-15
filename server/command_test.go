package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetCommand(t *testing.T) {
	cmd := getCommand()

	require.NotNil(t, cmd)
	assert.Equal(t, "screenflash", cmd.Trigger)
	assert.True(t, cmd.AutoComplete)
	assert.Equal(t, "Screen Flash Alert", cmd.DisplayName)
	assert.NotEmpty(t, cmd.AutoCompleteDesc)
	assert.NotEmpty(t, cmd.AutoCompleteHint)
}

func TestBoolStr(t *testing.T) {
	assert.Contains(t, boolStr(true), "enabled")
	assert.Contains(t, boolStr(false), "disabled")
}

func TestEphemeralResponse(t *testing.T) {
	resp := ephemeralResponse("hello")
	require.NotNil(t, resp)
	assert.Equal(t, model.CommandResponseTypeEphemeral, resp.ResponseType)
	assert.Equal(t, "hello", resp.Text)
}

func TestExecuteCommandTestSubcommandPublishesEvent(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)

	userID := model.NewId()

	api.On("PublishWebSocketEvent",
		"test_flash",
		mock.MatchedBy(func(payload map[string]any) bool {
			return payload["user_id"] == userID
		}),
		mock.MatchedBy(func(b *model.WebsocketBroadcast) bool {
			return b != nil && b.UserId == userID
		}),
	).Return()

	p := &Plugin{}
	p.SetAPI(api)

	resp, appErr := p.ExecuteCommand(nil, &model.CommandArgs{
		Command: "/screenflash test",
		UserId:  userID,
	})

	assert.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Contains(t, resp.Text, "Test flash triggered")
}

func TestExecuteCommandStatusSubcommandReturnsConfig(t *testing.T) {
	p := &Plugin{configuration: &configuration{
		FlashColor:            "#ff0000",
		FlashCount:            5,
		FlashDuration:         200,
		FlashOnDirectMessages: true,
		FlashOnMentions:       false,
		FlashWhenFocused:      true,
	}}

	resp, appErr := p.ExecuteCommand(nil, &model.CommandArgs{
		Command: "/screenflash status",
		UserId:  model.NewId(),
	})

	assert.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Contains(t, resp.Text, "#ff0000")
	assert.Contains(t, resp.Text, "5")
	assert.Contains(t, resp.Text, "200ms")
	assert.Contains(t, resp.Text, "enabled")
	assert.Contains(t, resp.Text, "disabled")
}

func TestExecuteCommandDefaultSubcommandReturnsHelp(t *testing.T) {
	p := &Plugin{}

	for _, command := range []string{"/screenflash", "/screenflash help", "/screenflash bogus"} {
		t.Run(command, func(t *testing.T) {
			resp, appErr := p.ExecuteCommand(nil, &model.CommandArgs{
				Command: command,
				UserId:  model.NewId(),
			})

			assert.Nil(t, appErr)
			require.NotNil(t, resp)
			assert.Contains(t, resp.Text, "available commands")
			assert.Contains(t, resp.Text, "test")
			assert.Contains(t, resp.Text, "status")
		})
	}
}
