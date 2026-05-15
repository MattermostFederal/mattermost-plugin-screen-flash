import React from 'react';

import {cancelFlash, flashScreen} from './flash';
import type {FlashConfig} from './flash';

export const FlashHarness: React.FC<{config: FlashConfig}> = ({config}) => (
    <div>
        <button
            data-testid='trigger'
            type='button'
            onClick={() => flashScreen(config)}
        >
            {'Flash'}
        </button>
        <button
            data-testid='cancel'
            type='button'
            onClick={() => cancelFlash()}
        >
            {'Cancel'}
        </button>
    </div>
);
