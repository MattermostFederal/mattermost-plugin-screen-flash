import crypto from 'crypto';
import fs from 'fs';
import path from 'path';

import {expect, test as base} from '@playwright/experimental-ct-react';

// Captures Istanbul coverage (window.__coverage__, populated by the
// in-tree vite-istanbul-plugin) after every test and writes it to
// .nyc_output so `nyc report` can pick it up alongside spec-test coverage
// produced by c8.
const coverageDir = path.resolve(__dirname, '.nyc_output');

interface BrowserWithCoverage extends Window {
    __coverage__?: unknown;
}

export const test = base.extend({
    // eslint-disable-next-line react-hooks/rules-of-hooks -- `use` is the Playwright fixture API, not a React hook
    page: async ({page}, runTest) => {
        await runTest(page);

        // eslint-disable-next-line no-underscore-dangle -- __coverage__ is the istanbul-defined global
        const coverage = await page.evaluate(() => (window as unknown as BrowserWithCoverage).__coverage__);
        if (!coverage) {
            return;
        }

        fs.mkdirSync(coverageDir, {recursive: true});
        fs.writeFileSync(
            path.join(coverageDir, `ct-${crypto.randomUUID()}.json`),
            JSON.stringify(coverage),
        );
    },
});

export {expect};
