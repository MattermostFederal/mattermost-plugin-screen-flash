# Mattermost Screen Flash Alert Plugin

> **Visual alert system for high-noise environments — SOC operations centers, trading floors, call centers, and anywhere audio notifications are missed.**

When a notification arrives, this plugin flashes a full-screen overlay in Mattermost — similar to the LED/screen flash accessibility feature on iOS — so operators never miss a critical message even when headsets are off, audio is low, or multiple monitors are in use.

---

## Features

- ⚡ **Full-screen flash** triggered by desktop notifications (DMs and/or @mentions)
- 🎨 **Configurable flash color** — white, red, yellow, or any CSS color
- 🔢 **Configurable flash count** — 1–10 flashes per notification
- ⏱️ **Configurable flash speed** — 50–500 ms per on/off cycle
- 🔕 **Focus-aware** — optionally suppress flash when Mattermost is the active window
- 🧪 **Built-in test command** — `/screenflash test` to verify it works
- 🪶 **Zero performance impact** — pure TypeScript overlay, no polling, no timers when idle

---

## Requirements

| Requirement         | Version  |
|---------------------|----------|
| Mattermost Server   | ≥ 11.3.0 |
| Go (to build)       | ≥ 1.26   |
| Node.js (to build)  | ≥ 20     |

---

## Installation

### Option A — Upload pre-built bundle (recommended)

1. Download the latest `.tar.gz` from the [Releases](../../releases) page.
2. In Mattermost: **System Console → Plugin Management → Upload Plugin**.
3. Upload the `.tar.gz` and click **Enable**.
4. Configure settings under **System Console → Plugins → Screen Flash Alert**.

### Option B — Build from source

```bash
# Prerequisites: Go ≥ 1.26, Node.js ≥ 20, make

git clone https://github.com/MattermostFederal/mattermost-plugin-screen-flash.git
cd mattermost-plugin-screen-flash

# Start a local Mattermost server via Docker (first-time setup)
make docker-setup

# Build and deploy
make deploy
```

The `make deploy` target uses `mmctl --local` to upload and enable the plugin automatically via the Docker environment.

---

## Configuration

All settings live in **System Console → Plugins → Screen Flash Alert**.

| Setting | Default | Description |
|---|---|---|
| **Flash Color** | `#ffffff` | CSS color of the overlay. Try `#ff4444` (red) for urgent SOC alerts. |
| **Number of Flashes** | `3` | How many times the screen pulses per notification (1–10). |
| **Flash Duration (ms)** | `150` | Length of each on/off cycle in milliseconds (50–500). |
| **Flash on Direct Messages** | ✅ | Trigger on DMs and group messages. |
| **Flash on @Mentions** | ✅ | Trigger when @mentioned in any channel. |
| **Flash When Window is Active** | ❌ | When disabled (recommended), only flash if Mattermost is not the foreground window. Enable for multi-monitor SOC setups where the Mattermost window may be visible but not focused. |

### Recommended SOC / operations center settings

```
Flash Color:              #ff3333   (urgent red)
Number of Flashes:        5
Flash Duration (ms):      120
Flash on DMs:             true
Flash on Mentions:        true
Flash When Focused:       true      (always flash — operators may be on another monitor)
```

---

## Slash Commands

| Command | Description |
|---|---|
| `/screenflash test` | Trigger a test flash on your own screen immediately |
| `/screenflash status` | Show your current flash configuration |

---

## How It Works

The plugin registers a `registerDesktopNotificationHook` in the Mattermost webapp. This hook fires for every desktop notification before it is shown to the user. When a qualifying notification arrives (DM or @mention, based on settings), the hook:

1. Creates a zero-footprint `<div>` overlay (`pointer-events: none`, `z-index: 2147483647`) over the entire viewport.
2. Pulses the overlay's opacity N times using `setTimeout` for precise, non-blocking animation.
3. The overlay is fully transparent between flashes and never intercepts clicks or keyboard events.

The notification itself is always passed through unchanged — this plugin only adds the visual flash, it does not suppress or modify notifications.

---

## Development

```bash
# Start Mattermost in Docker
make docker-setup

# Build and deploy in one step
make deploy

# Watch for changes (webapp hot-reload)
cd webapp && npm run debug:watch

# Run linters
make check-style

# Run tests
make test

# Build distributable bundle
make dist
```


