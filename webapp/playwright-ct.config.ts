import path from 'path';

import {defineConfig, devices} from '@playwright/experimental-ct-react';

import {istanbulPlugin} from './vite-istanbul-plugin';

const collectCoverage = process.env.COVERAGE === '1';

export default defineConfig({
    testMatch: '**/*.pw.tsx',
    testDir: './src',
    retries: process.env.CI ? 1 : 0,
    use: {
        ctViteConfig: {
            resolve: {
                alias: {
                    manifest: path.resolve(__dirname, 'src/manifest.ts'),
                },
            },
            plugins: collectCoverage ? [istanbulPlugin()] : [],
        },
    },
    projects: [
        {
            name: 'chromium',
            use: {...devices['Desktop Chrome']},
        },
    ],
});
