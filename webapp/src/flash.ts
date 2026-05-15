// flash.ts
// Core screen-flash engine for the Mattermost Screen Flash Alert plugin.
//
// Creates a single full-viewport overlay element and animates its opacity
// using setTimeout. The overlay is pointer-events:none so it never blocks
// clicks, keyboard input, or any other user interaction.

export interface FlashConfig {

    /** CSS color string for the overlay (e.g. "#ffffff", "#ff0000"). */
    color: string;

    /** Number of flash cycles. Clamped to [1, 10]. */
    count: number;

    /** Duration of a single on+off cycle in milliseconds. Clamped to [50, 500]. */
    duration: number;

    /** Trigger on direct/group messages. */
    flashOnDirectMessages: boolean;

    /** Trigger on @mentions. */
    flashOnMentions: boolean;

    /** Trigger even when the window is focused. */
    flashWhenFocused: boolean;
}

const OVERLAY_ID = 'mm-screen-flash-overlay';

let overlay: HTMLDivElement | null = null;
let isFlashing = false;
let flashTimeouts: Array<ReturnType<typeof setTimeout>> = [];

/**
 * Returns (creating if necessary) the full-viewport overlay element.
 */
function getOverlay(): HTMLDivElement {
    // Reuse if already in DOM.
    if (overlay && document.body.contains(overlay)) {
        return overlay;
    }

    // Tear down any stale reference.
    overlay?.remove();

    const el = document.createElement('div');
    el.id = OVERLAY_ID;

    el.style.cssText = [
        'position:fixed',
        'top:0',
        'left:0',
        'width:100vw',
        'height:100vh',

        // Max z-index — sits above all Mattermost UI layers.
        'z-index:2147483647',

        // Never capture pointer events — operators must keep working.
        'pointer-events:none',
        'opacity:0',

        // Hardware-accelerated fade using CSS transition for the off-ramp.
        'transition:opacity 0.05s linear',

        // will-change hints the browser to composite this layer separately.
        'will-change:opacity',
    ].join(';');

    document.body.appendChild(el);
    overlay = el;
    return el;
}

/**
 * Cancel any in-progress flash and hide the overlay immediately.
 */
export function cancelFlash(): void {
    flashTimeouts.forEach(clearTimeout);
    flashTimeouts = [];
    isFlashing = false;
    if (overlay) {
        overlay.style.opacity = '0';
    }
}

/**
 * Flash the screen using the supplied configuration.
 *
 * Calls are debounced: if a flash is already running a new call is ignored
 * to prevent stacking. This is intentional — in a busy SOC channel a burst
 * of messages should not cause unbounded visual noise.
 */
export function flashScreen(config: FlashConfig): void {
    if (isFlashing) {
        return;
    }

    const safeCount = Math.min(10, Math.max(1, Math.round(config.count)));
    const safeDuration = Math.min(500, Math.max(50, Math.round(config.duration)));
    const halfCycle = Math.round(safeDuration / 2);

    isFlashing = true;
    const el = getOverlay();
    el.style.backgroundColor = config.color;

    let flashesRemaining = safeCount;

    function doFlash(): void {
        if (flashesRemaining <= 0) {
            el.style.opacity = '0';
            isFlashing = false;
            return;
        }

        flashesRemaining--;

        // ON
        el.style.opacity = '0.88';

        const offTimer = setTimeout(() => {
            // OFF
            el.style.opacity = '0';

            const nextTimer = setTimeout(doFlash, halfCycle);
            flashTimeouts.push(nextTimer);
        }, halfCycle);

        flashTimeouts.push(offTimer);
    }

    doFlash();
}
