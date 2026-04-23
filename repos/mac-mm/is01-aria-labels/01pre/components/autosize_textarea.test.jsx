// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {shallow} from 'enzyme';

import AutosizeTextarea from 'components/autosize_textarea';

describe('components/AutosizeTextarea', () => {
    test('should match snapshot, init', () => {
        const wrapper = shallow(
            <AutosizeTextarea/>
        );

        expect(wrapper).toMatchSnapshot();
    });

    // -------------------------------------------------------------------------
    // Accessibility — aria-label on <textarea>
    // -------------------------------------------------------------------------

    describe('aria-label', () => {
        test('primary textarea has aria-label derived from placeholder (lowercase)', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Write to channel'/>
            );

            // The primary, user-facing textarea must carry aria-label so that
            // screen-readers can announce the purpose of the input field.
            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('write to channel');
        });

        test('primary textarea aria-label is already lowercase when placeholder is lowercase', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='reply'/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('reply');
        });

        test('primary textarea aria-label lowercases a mixed-case placeholder', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Write a Reply'/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('write a reply');
        });

        test('primary textarea aria-label is empty string when placeholder is not provided', () => {
            // When no placeholder is given, aria-label falls back to empty string.
            // An empty aria-label is still present on the element; implementations
            // may choose to omit the attribute entirely in this case if needed.
            const wrapper = shallow(
                <AutosizeTextarea/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('');
        });

        test('primary textarea aria-label is empty string when placeholder is empty string', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder=''/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('');
        });

        test('primary textarea aria-label handles placeholder with special characters', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Search: @user #channel'/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('aria-label')).toBe('search: @user #channel');
        });
    });

    // -------------------------------------------------------------------------
    // Accessibility — role and hidden reference textarea
    // -------------------------------------------------------------------------

    describe('role and hidden reference', () => {
        test('primary textarea has role="textbox"', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Write a message'/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('role')).toBe('textbox');
        });

        test('reference (clone) textarea is aria-hidden so screen-readers skip it', () => {
            // AutosizeTextarea renders a hidden reference textarea for height
            // calculation. It must be hidden from the accessibility tree.
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Write a message'/>
            );

            // The reference textarea is the second one in the component
            const textareas = wrapper.find('textarea');
            expect(textareas.length).toBe(2);

            const referenceTextarea = textareas.last();
            expect(referenceTextarea.prop('aria-hidden')).toBe(true);
        });

        test('reference textarea does NOT have role="textbox" to avoid duplicate landmarks', () => {
            const wrapper = shallow(
                <AutosizeTextarea placeholder='Write a message'/>
            );

            const referenceTextarea = wrapper.find('textarea').last();
            expect(referenceTextarea.prop('role')).toBeUndefined();
        });
    });

    // -------------------------------------------------------------------------
    // Accessibility — id forwarding (for <label for="…"> support)
    // -------------------------------------------------------------------------

    describe('id forwarding', () => {
        test('primary textarea receives the id prop so a <label for> can target it', () => {
            const wrapper = shallow(
                <AutosizeTextarea id='post_textbox' placeholder='Write to channel'/>
            );

            const textarea = wrapper.find('textarea').first();
            expect(textarea.prop('id')).toBe('post_textbox');
        });

        test('reference textarea gets a suffixed id to avoid duplicate ids', () => {
            const wrapper = shallow(
                <AutosizeTextarea id='post_textbox' placeholder='Write to channel'/>
            );

            const referenceTextarea = wrapper.find('textarea').last();
            expect(referenceTextarea.prop('id')).toBe('post_textbox-reference');
        });
    });
});
