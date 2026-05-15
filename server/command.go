package main

import (
	"fmt"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

const commandTrigger = "screenflash"

// getCommand returns the slash command definition registered on plugin activation.
func getCommand() *model.Command {
	return &model.Command{
		Trigger:          commandTrigger,
		AutoComplete:     true,
		AutoCompleteDesc: "Screen Flash Alert commands",
		AutoCompleteHint: "[test|status]",
		DisplayName:      "Screen Flash Alert",
	}
}

// ExecuteCommand handles /screenflash subcommands.
func (p *Plugin) ExecuteCommand(_ *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	fields := strings.Fields(args.Command)

	subcommand := ""
	if len(fields) >= 2 {
		subcommand = fields[1]
	}

	switch subcommand {
	case "test":
		// Broadcast a plugin WebSocket event to the requesting user's session(s).
		// The webapp listener will trigger a flash on receipt.
		p.API.PublishWebSocketEvent(
			"test_flash",
			map[string]any{
				"user_id": args.UserId,
			},
			&model.WebsocketBroadcast{
				UserId: args.UserId,
			},
		)

		return ephemeralResponse("🔆 Test flash triggered! You should see your screen flash momentarily."), nil

	case "status":
		cfg := p.getConfiguration()
		return ephemeralResponse(fmt.Sprintf(
			"**Screen Flash Alert — current settings**\n"+
				"• Flash color: `%s`\n"+
				"• Flash count: %d\n"+
				"• Flash duration: %dms\n"+
				"• Flash on DMs: %s\n"+
				"• Flash on mentions: %s\n"+
				"• Flash when focused: %s",
			cfg.FlashColor,
			cfg.FlashCount,
			cfg.FlashDuration,
			boolStr(cfg.FlashOnDirectMessages),
			boolStr(cfg.FlashOnMentions),
			boolStr(cfg.FlashWhenFocused),
		)), nil

	default:
		return ephemeralResponse(
			"**Screen Flash Alert** — available commands:\n" +
				"• `/screenflash test` — trigger a test flash on your screen\n" +
				"• `/screenflash status` — show current flash settings\n\n" +
				"Configure flash settings in **System Console → Plugins → Screen Flash Alert**.",
		), nil
	}
}

func ephemeralResponse(text string) *model.CommandResponse {
	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         text,
	}
}

func boolStr(b bool) string {
	if b {
		return "enabled ✅"
	}
	return "disabled ❌"
}
