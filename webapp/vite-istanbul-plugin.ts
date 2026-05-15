/* eslint-disable @typescript-eslint/no-require-imports */
// Minimal Istanbul instrumentation for the Playwright CT pipeline.
//
// vite-plugin-istanbul (v6+) is ESM-only and cannot be imported from
// Playwright's CommonJS config loader. babel-plugin-istanbul itself is CJS,
// so we apply it directly via a hand-rolled Vite plugin.

import type {Plugin} from 'vite';

interface BabelTransformOptions {
    filename: string;
    plugins: unknown[];
    parserOpts: {sourceType: 'module'; plugins: string[]};
    sourceMaps: boolean;
}

interface BabelCore {
    transformSync(code: string, opts: BabelTransformOptions): {code: string; map?: import('vite').Rollup.SourceMapInput} | null;
}

export function istanbulPlugin(): Plugin {
    const babel = require('@babel/core') as BabelCore;
    const istanbul = require('babel-plugin-istanbul');

    const includeExt = /\.(ts|tsx)$/;
    const skipPattern = /\.(spec|pw|harness)\.[tj]sx?$|src\/manifest\.ts$|src\/types\//;

    return {
        name: 'screen-flash-istanbul',
        transform(code, id) {
            if (id.includes('node_modules')) {
                return null;
            }
            if (!includeExt.test(id)) {
                return null;
            }
            if (skipPattern.test(id)) {
                return null;
            }

            const result = babel.transformSync(code, {
                filename: id,
                plugins: [[istanbul, {}]],
                parserOpts: {
                    sourceType: 'module',
                    plugins: ['typescript', 'jsx'],
                },
                sourceMaps: true,
            });

            if (!result || !result.code) {
                return null;
            }
            return {code: result.code, map: result.map};
        },
    };
}
