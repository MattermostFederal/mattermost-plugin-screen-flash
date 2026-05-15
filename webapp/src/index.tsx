// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import manifest from 'manifest';
import type {Store, Action} from 'redux';

import type {Channel} from '@mattermost/types/channels';
import type {Post} from '@mattermost/types/posts';
import type {GlobalState} from '@mattermost/types/store';

import type {
    PluginRegistry,
    NewPostMessageProps,
    DesktopNotificationArgs,
} from 'types/mattermost-webapp';

import {flashScreen, cancelFlash} from './flash';
import type {FlashConfig} from './flash';

// Default config — used until the server pushes the real values.
const DEFAULT_CONFIG: FlashConfig = {
    color: '#ffffff',
    count: 3,
    duration: 150,
    flashOnDirectMessages: true,
    flashOnMentions: true,
    flashWhenFocused: false,
};

// ConfigPayload matches what the server sends in the config_update WebSocket event.
interface ConfigPayload {
    FlashColor?: string;
    FlashCount?: number;
    FlashDuration?: number;
    FlashOnDirectMessages?: boolean;
    FlashOnMentions?: boolean;
    FlashWhenFocused?: boolean;
}

export default class Plugin {
    private store!: Store<GlobalState, Action>;
    private config: FlashConfig = {...DEFAULT_CONFIG};

    public async initialize(registry: PluginRegistry, store: Store<GlobalState, Action>) {
        this.store = store;

        // ── Receive config pushed from the server ────────────────────────────
        // The server pushes a "config_update" WebSocket event:
        //   1. Whenever an admin saves settings in System Console.
        //   2. When a user logs in (so every session gets fresh config).
        // This is the reliable approach for Mattermost Cloud where the
        // plugin config REST API is not accessible to clients.
        registry.registerWebSocketEventHandler(
            `custom_${manifest.id}_config_update`,
            (msg) => {
                try {
                    const raw = msg?.data?.config;
                    if (!raw) {
                        return;
                    }
                    const payload: ConfigPayload = typeof raw === 'string' ? JSON.parse(raw) : raw;
                    this.config = this.parseConfig(payload);

                    // eslint-disable-next-line no-console -- operator-facing diagnostic in browser devtools
                    console.log('[ScreenFlash] Config received from server:', this.config);
                } catch (err) {
                    // eslint-disable-next-line no-console -- operator-facing diagnostic in browser devtools
                    console.warn('[ScreenFlash] Failed to parse config from server:', err);
                }
            },
        );

        // ── Desktop notification hook ────────────────────────────────────────
        registry.registerDesktopNotificationHook(
            async (
                post: Post,
                msgProps: NewPostMessageProps,
                channel: Channel,
                _teamId: string,
                args: DesktopNotificationArgs,
            ) => {
                if (!args.notify) {
                    return {args};
                }

                const currentUserId = this.store.getState().entities?.users?.currentUserId;

                if (post.user_id === currentUserId) {
                    return {args};
                }

                if (document.hasFocus() && !this.config.flashWhenFocused) {
                    return {args};
                }

                const isDirect = channel.type === 'D' || channel.type === 'G';
                const mentionList: string[] = msgProps.mentions ? JSON.parse(msgProps.mentions) : [];
                const isMention = currentUserId ? mentionList.includes(currentUserId) : false;

                const shouldFlash =
                    (isDirect && this.config.flashOnDirectMessages) ||
                    (isMention && this.config.flashOnMentions);

                if (shouldFlash) {
                    flashScreen(this.config);
                }

                return {args};
            },
        );

        // ── Test flash via /screenflash test ────────────────────────────────
        registry.registerWebSocketEventHandler(
            `custom_${manifest.id}_test_flash`,
            () => {
                flashScreen(this.config);
            },
        );
    }

    // parseConfig converts the server payload into a typed FlashConfig.
    private parseConfig(raw: ConfigPayload): FlashConfig {
        return {
            color: raw.FlashColor || DEFAULT_CONFIG.color,
            count: Math.min(10, Math.max(1, raw.FlashCount || DEFAULT_CONFIG.count)),
            duration: Math.min(500, Math.max(50, raw.FlashDuration || DEFAULT_CONFIG.duration)),
            flashOnDirectMessages: raw.FlashOnDirectMessages ?? DEFAULT_CONFIG.flashOnDirectMessages,
            flashOnMentions: raw.FlashOnMentions ?? DEFAULT_CONFIG.flashOnMentions,
            flashWhenFocused: raw.FlashWhenFocused ?? DEFAULT_CONFIG.flashWhenFocused,
        };
    }

    public uninitialize() {
        cancelFlash();
    }
}

declare global {
    interface Window {
        registerPlugin(pluginId: string, plugin: Plugin): void;
    }
}

window.registerPlugin(manifest.id, new Plugin());
