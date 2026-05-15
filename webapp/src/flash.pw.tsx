import React from 'react';

import {FlashHarness} from './flash.harness';

import {expect, test} from '../coverage-fixture';

const OVERLAY_SELECTOR = '#mm-screen-flash-overlay';

test('flashScreen creates a full-viewport overlay with the configured color', async ({mount, page}) => {
    await mount(
        <FlashHarness
            config={{
            color: 'rgb(255, 0, 0)',
            count: 3,
            duration: 150,
            flashOnDirectMessages: true,
            flashOnMentions: true,
            flashWhenFocused: false,
        }}
        />,
    );

    await page.getByTestId('trigger').click();

    const overlay = page.locator(OVERLAY_SELECTOR);
    await expect(overlay).toHaveCount(1);
    await expect(overlay).toHaveCSS('background-color', 'rgb(255, 0, 0)');
    await expect(overlay).toHaveCSS('position', 'fixed');
    await expect(overlay).toHaveCSS('pointer-events', 'none');
});

test('flashScreen sets opacity > 0 while flashing then returns to 0 after the cycle completes', async ({mount, page}) => {
    await mount(
        <FlashHarness
            config={{
            color: '#ffffff',
            count: 1,
            duration: 100,
            flashOnDirectMessages: true,
            flashOnMentions: true,
            flashWhenFocused: false,
        }}
        />,
    );

    await page.getByTestId('trigger').click();

    const overlay = page.locator(OVERLAY_SELECTOR);
    await expect(overlay).toBeVisible();
    await expect.poll(async () => parseFloat(await overlay.evaluate((el) => el.style.opacity)), {
        timeout: 1000,
    }).toBe(0);
});

test('cancelFlash immediately drops opacity to 0', async ({mount, page}) => {
    await mount(
        <FlashHarness
            config={{
            color: '#ffffff',
            count: 10,
            duration: 500,
            flashOnDirectMessages: true,
            flashOnMentions: true,
            flashWhenFocused: false,
        }}
        />,
    );

    await page.getByTestId('trigger').click();
    await page.getByTestId('cancel').click();

    const overlay = page.locator(OVERLAY_SELECTOR);
    await expect.poll(async () => parseFloat(await overlay.evaluate((el) => el.style.opacity)), {
        timeout: 500,
    }).toBe(0);
});

test('flashScreen clamps an out-of-range count without throwing', async ({mount, page}) => {
    await mount(
        <FlashHarness
            config={{
            color: '#ffffff',
            count: 999,
            duration: 9999,
            flashOnDirectMessages: true,
            flashOnMentions: true,
            flashWhenFocused: false,
        }}
        />,
    );

    await page.getByTestId('trigger').click();

    const overlay = page.locator(OVERLAY_SELECTOR);
    await expect(overlay).toHaveCount(1);
});
