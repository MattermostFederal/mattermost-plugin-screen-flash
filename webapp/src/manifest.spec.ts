import {expect, test} from '@playwright/test';
import manifest from 'manifest';

test('manifest exposes the screen-flash plugin id', () => {
    expect(manifest.id).toBe('com.mattermost.screen-flash-alert');
});

test('manifest declares server executables for all supported platforms', () => {
    const executables = manifest.server.executables;
    expect(executables['linux-amd64']).toBeTruthy();
    expect(executables['linux-arm64']).toBeTruthy();
    expect(executables['darwin-amd64']).toBeTruthy();
    expect(executables['darwin-arm64']).toBeTruthy();
});

test('manifest webapp bundle points to dist/main.js', () => {
    expect(manifest.webapp.bundle_path).toBe('webapp/dist/main.js');
});

test('settings_schema includes all six flash settings', () => {
    const keys = manifest.settings_schema.settings.map((s: {key: string}) => s.key);
    expect(keys).toEqual([
        'FlashColor',
        'FlashCount',
        'FlashDuration',
        'FlashOnDirectMessages',
        'FlashOnMentions',
        'FlashWhenFocused',
    ]);
});
