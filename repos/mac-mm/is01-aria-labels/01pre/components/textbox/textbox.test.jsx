// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {shallow} from 'enzyme';

import Textbox from 'components/textbox/textbox.jsx';

const baseProps = {
    id: 'test_textbox',
    value: '',
    onChange: jest.fn(),
    onKeyPress: jest.fn(),
    createMessage: 'Write a message',
    characterLimit: 4000,
    currentUserId: 'user-id-1',
    profilesInChannel: [],
    profilesNotInChannel: [],
    actions: {
        autocompleteUsersInChannel: jest.fn(),
        autocompleteChannels: jest.fn(),
    },
};

describe('components/textbox/Textbox', () => {
    describe('aria-label passthrough', () => {
        it('should forward aria-label to the inner SuggestionBox when provided', () => {
            const wrapper = shallow(
                <Textbox
                    {...baseProps}
                    aria-label='Write to Town Square'
                />
            );

            expect(wrapper.find('SuggestionBox').prop('aria-label')).toBe('Write to Town Square');
        });

        it('should forward any non-empty string aria-label to the inner SuggestionBox', () => {
            const wrapper = shallow(
                <Textbox
                    {...baseProps}
                    aria-label='Add a comment...'
                />
            );

            expect(wrapper.find('SuggestionBox').prop('aria-label')).toBe('Add a comment...');
        });

        it('should not have aria-label on the SuggestionBox when none is provided', () => {
            const wrapper = shallow(
                <Textbox {...baseProps}/>
            );

            expect(wrapper.find('SuggestionBox').prop('aria-label')).toBeUndefined();
        });

        it('should forward a different aria-label than the placeholder (createMessage)', () => {
            const ariaLabel = 'Accessible label';
            const wrapper = shallow(
                <Textbox
                    {...baseProps}
                    createMessage='Placeholder text'
                    aria-label={ariaLabel}
                />
            );

            const suggestionBox = wrapper.find('SuggestionBox');
            expect(suggestionBox.prop('aria-label')).toBe(ariaLabel);
            expect(suggestionBox.prop('placeholder')).toBe('Placeholder text');
        });
    });
});
