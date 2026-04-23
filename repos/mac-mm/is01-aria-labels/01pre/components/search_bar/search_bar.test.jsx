// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';
import {shallow} from 'enzyme';

import SuggestionBox from 'components/suggestion/suggestion_box.jsx';

import SearchBar from './search_bar';

jest.mock('utils/utils', () => {
    const original = require.requireActual('utils/utils');
    return {
        ...original,
        isMobile: jest.fn(() => false),
        localizeMessage: jest.fn((id, defaultMessage) => defaultMessage),
    };
});

describe('components/search_bar/SearchBar', () => {
    const baseProps = {
        isSearchingTerm: false,
        searchTerms: '',
        isMentionSearch: false,
        isFlaggedPosts: false,
        showMentionFlagBtns: false,
        isFocus: false,
        actions: {
            updateSearchTerms: jest.fn(),
            showSearchResults: jest.fn(),
            showMentions: jest.fn(),
            showFlaggedPosts: jest.fn(),
            closeRightHandSide: jest.fn(),
            autocompleteChannelsForSearch: jest.fn(),
        },
    };

    it('should match snapshot without search', () => {
        const wrapper = shallow(
            <SearchBar {...baseProps}/>
        );
        expect(wrapper).toMatchSnapshot();
    });

    it('should match snapshot without search on focus', () => {
        const wrapper = shallow(
            <SearchBar {...baseProps}/>
        );
        wrapper.setState({focused: true});
        expect(wrapper).toMatchSnapshot();
    });

    it('should match snapshot without search on focus in mobile', () => {
        const utils = require('utils/utils'); //eslint-disable-line global-require
        utils.isMobile.mockReturnValue(true);

        const wrapper = shallow(
            <SearchBar {...baseProps}/>
        );
        wrapper.setState({focused: true});
        expect(wrapper).toMatchSnapshot();
    });

    it('should match snapshot with search', () => {
        const props = {
            ...baseProps,
            isSearchTerm: true,
            searchTerms: 'test',
        };

        const wrapper = shallow(
            <SearchBar {...props}/>
        );
        expect(wrapper).toMatchSnapshot();
    });

    // -------------------------------------------------------------------------
    // Accessibility — aria-label on the search <input>
    //
    // TDD: These tests will FAIL before the implementation adds `aria-label`
    // to the SuggestionBox in search_bar.jsx. They pass once the fix is in.
    // -------------------------------------------------------------------------

    describe('aria-label', () => {
        it('SuggestionBox has an aria-label prop so the underlying <input> is labelled', () => {
            // aXe rule "label": every form control must have a programmatic label.
            // A placeholder alone is not sufficient — aria-label must be explicit.
            const wrapper = shallow(
                <SearchBar {...baseProps}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.exists()).toBe(true);

            // aria-label must be a non-empty string
            const ariaLabel = suggestionBox.prop('aria-label');
            expect(typeof ariaLabel).toBe('string');
            expect(ariaLabel.length).toBeGreaterThan(0);
        });

        it('SuggestionBox aria-label equals the localised "Search" string', () => {
            // The aria-label should match the i18n key 'search_bar.search'
            // whose English value is 'Search'.
            const wrapper = shallow(
                <SearchBar {...baseProps}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('aria-label')).toBe('Search');
        });

        it('aria-label is independent of the placeholder attribute', () => {
            // The placeholder attribute is also 'Search' but placeholder alone
            // is NOT a sufficient accessible name (aXe does not count it).
            // The aria-label must be present alongside the placeholder.
            const wrapper = shallow(
                <SearchBar {...baseProps}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('placeholder')).toBe('Search');
            expect(suggestionBox.prop('aria-label')).toBe('Search');
        });

        it('aria-label is still present when search terms are populated', () => {
            // The label must persist regardless of current input value.
            const props = {
                ...baseProps,
                searchTerms: 'some search query',
            };

            const wrapper = shallow(
                <SearchBar {...props}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('aria-label')).toBeTruthy();
        });

        it('aria-label is still present in mention-search mode', () => {
            const props = {
                ...baseProps,
                isMentionSearch: true,
            };

            const wrapper = shallow(
                <SearchBar {...props}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('aria-label')).toBeTruthy();
        });

        it('aria-label is still present when search results are loading', () => {
            const props = {
                ...baseProps,
                isSearchingTerm: true,
            };

            const wrapper = shallow(
                <SearchBar {...props}/>
            );

            const suggestionBox = wrapper.find(SuggestionBox);
            expect(suggestionBox.prop('aria-label')).toBeTruthy();
        });
    });
});
