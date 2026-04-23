// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {shallow} from 'enzyme';

import SuggestionBox from 'components/suggestion/suggestion_box.jsx';
import Textbox from 'components/textbox/textbox.jsx';

jest.mock('components/suggestion/at_mention_provider', () => jest.fn().mockImplementation(() => ({
    handlePretextChanged: jest.fn(),
})));
jest.mock('components/suggestion/channel_mention_provider.jsx', () => jest.fn().mockImplementation(() => ({
    handlePretextChanged: jest.fn(),
})));
jest.mock('components/suggestion/command_provider.jsx', () => jest.fn().mockImplementation(() => ({
    handlePretextChanged: jest.fn(),
})));
jest.mock('components/suggestion/emoticon_provider.jsx', () => jest.fn().mockImplementation(() => ({
    handlePretextChanged: jest.fn(),
})));

describe('components/Textbox', () => {
    const baseProps = {
        id: 'post_textbox',
        channelId: 'channel-id',
        value: '',
        onChange: jest.fn(),
        onKeyPress: jest.fn(),
        createMessage: 'Write to General',
        supportsCommands: true,
        characterLimit: 4000,
        currentUserId: 'user-id',
        profilesInChannel: [],
        profilesNotInChannel: [],
        actions: {
            autocompleteUsersInChannel: jest.fn(),
            autocompleteChannels: jest.fn(),
        },
    };

    // -------------------------------------------------------------------------
    // Accessibility — placeholder flows through so AutosizeTextarea can derive
    // its aria-label from it.
    // -------------------------------------------------------------------------

    describe('aria-label via placeholder passthrough', () => {
        test('SuggestionBox receives createMessage as placeholder', () => {
            // Textbox passes createMessage to SuggestionBox as `placeholder`.
            // SuggestionBox then passes it to AutosizeTextarea, which derives
            // aria-label from it.  This is the chain that labels the <textarea>.
            const wrapper = shallow(
                <Textbox {...baseProps}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('placeholder')).toBe('Write to General');
        });

        test('SuggestionBox placeholder reflects an updated createMessage prop', () => {
            const wrapper = shallow(
                <Textbox {...baseProps}/>
            );

            wrapper.setProps({createMessage: 'Write to Town Square'});

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('placeholder')).toBe('Write to Town Square');
        });

        test('SuggestionBox placeholder is present for the RHS reply box', () => {
            // The RHS uses a separate Textbox with id='reply_textbox'.
            const props = {
                ...baseProps,
                id: 'reply_textbox',
                isRHS: true,
                createMessage: 'Reply to thread',
            };

            const wrapper = shallow(
                <Textbox {...props}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('placeholder')).toBe('Reply to thread');
        });

        test('placeholder is non-empty so aria-label in AutosizeTextarea is non-empty', () => {
            // An empty placeholder would cause AutosizeTextarea to set aria-label=""
            // which still fails the aXe label check.  createMessage should always
            // be a meaningful, non-empty string.
            const wrapper = shallow(
                <Textbox {...baseProps}/>
            );

            const placeholder = wrapper.find(SuggestionBox).prop('placeholder');
            expect(placeholder).toBeTruthy();
            expect(placeholder.trim().length).toBeGreaterThan(0);
        });

        test('SuggestionBox receives the correct id for label targeting', () => {
            // The id ('post_textbox' / 'reply_textbox') flows to the underlying
            // <textarea> and can be targeted by an external <label for="post_textbox">.
            const wrapper = shallow(
                <Textbox {...baseProps}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('id')).toBe('post_textbox');
        });
    });

    // -------------------------------------------------------------------------
    // Negative / edge cases
    // -------------------------------------------------------------------------

    describe('edge cases', () => {
        test('does not crash when createMessage is an empty string', () => {
            // Empty string is not ideal (aria-label will be ''), but the component
            // must not throw.  The real fix is ensuring callers always supply a
            // meaningful createMessage.
            const props = {...baseProps, createMessage: ''};

            expect(() => {
                shallow(<Textbox {...props}/>);
            }).not.toThrow();
        });
    });
});
