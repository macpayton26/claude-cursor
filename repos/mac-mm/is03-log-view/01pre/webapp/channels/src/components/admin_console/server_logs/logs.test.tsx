// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {shallow} from 'enzyme';
import React from 'react';

import Toggle from 'components/toggle';

import Logs from './logs';
import LogList from './log_list';
import PlainLogList from './plain_log_list';

describe('components/admin_console/server_logs/Logs', () => {
    const getLogs = jest.fn(() => Promise.resolve({}));
    const getPlainLogs = jest.fn(() => Promise.resolve({}));

    const baseProps = {
        logs: [],
        plainLogs: [],
        isPlainLogs: false,
        actions: {getLogs, getPlainLogs},
    };

    afterEach(() => {
        jest.clearAllMocks();
    });

    // -------------------------------------------------------------------------
    // Toggle rendering
    // -------------------------------------------------------------------------

    test('renders a view-mode toggle button', () => {
        const wrapper = shallow(<Logs {...baseProps}/>);

        expect(wrapper.find(Toggle)).toHaveLength(1);
    });

    test('toggle is enabled when isPlainLogs is false (JSON format configured)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        const toggle = wrapper.find(Toggle);
        expect(toggle).toHaveLength(1);
        expect(toggle.prop('disabled')).toBe(false);
    });

    test('toggle is disabled when isPlainLogs is true (plain format configured)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        const toggle = wrapper.find(Toggle);
        expect(toggle).toHaveLength(1);
        expect(toggle.prop('disabled')).toBe(true);
    });

    test('toggle toggled prop reflects current view mode (plain view → toggled true)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        // Plain view is active, so toggle reflects "plain" is on
        const toggle = wrapper.find(Toggle);
        expect(toggle.prop('toggled')).toBe(true);
    });

    test('toggle toggled prop reflects current view mode (formatted view → toggled false)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // Formatted view is active by default when JSON format; toggle reflects plain is off
        const toggle = wrapper.find(Toggle);
        expect(toggle.prop('toggled')).toBe(false);
    });

    // -------------------------------------------------------------------------
    // Default views
    // -------------------------------------------------------------------------

    test('defaults to formatted (LogList) view when JSON format is configured', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        expect(wrapper.find(LogList)).toHaveLength(1);
        expect(wrapper.find(PlainLogList)).toHaveLength(0);
    });

    test('defaults to plain (PlainLogList) view when plain format is configured', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        expect(wrapper.find(PlainLogList)).toHaveLength(1);
        expect(wrapper.find(LogList)).toHaveLength(0);
    });

    // -------------------------------------------------------------------------
    // Toggle interaction
    // -------------------------------------------------------------------------

    test('clicking the toggle switches from formatted to plain view', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // Formatted view is shown initially
        expect(wrapper.find(LogList)).toHaveLength(1);

        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();

        // After toggle, plain view should be shown
        expect(wrapper.find(PlainLogList)).toHaveLength(1);
        expect(wrapper.find(LogList)).toHaveLength(0);
    });

    test('clicking the toggle again switches back from plain to formatted view', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // Switch to plain
        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();
        expect(wrapper.find(PlainLogList)).toHaveLength(1);

        // Switch back to formatted
        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();
        expect(wrapper.find(LogList)).toHaveLength(1);
        expect(wrapper.find(PlainLogList)).toHaveLength(0);
    });

    test('disabled toggle does not change view when clicked', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        // Toggle is disabled; clicking it must not change view (plain stays plain)
        const toggle = wrapper.find(Toggle);
        expect(toggle.prop('disabled')).toBe(true);

        // Simulate invoking the onToggle callback directly to mimic a click
        // that somehow fires despite disabled state
        const onToggle = toggle.prop('onToggle') as () => void;
        onToggle();
        wrapper.update();

        // View must remain plain
        expect(wrapper.find(PlainLogList)).toHaveLength(1);
        expect(wrapper.find(LogList)).toHaveLength(0);
    });

    // -------------------------------------------------------------------------
    // Data fetching on mount
    // -------------------------------------------------------------------------

    test('calls getLogs on mount when showing formatted view (isPlainLogs false)', () => {
        shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        expect(getLogs).toHaveBeenCalledTimes(1);
        expect(getPlainLogs).not.toHaveBeenCalled();
    });

    test('calls getPlainLogs on mount when showing plain view (isPlainLogs true)', () => {
        shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        expect(getPlainLogs).toHaveBeenCalledTimes(1);
        expect(getLogs).not.toHaveBeenCalled();
    });

    // -------------------------------------------------------------------------
    // Data fetching on toggle switch
    // -------------------------------------------------------------------------

    test('calls getPlainLogs when switching to plain view via toggle', async () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // getLogs fired on mount; reset counters
        jest.clearAllMocks();

        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();

        // Allow async actions to settle
        await Promise.resolve();

        expect(getPlainLogs).toHaveBeenCalledTimes(1);
        expect(getLogs).not.toHaveBeenCalled();
    });

    test('calls getLogs when switching back to formatted view via toggle', async () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // Switch to plain view first
        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();
        jest.clearAllMocks();

        // Switch back to formatted
        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();
        await Promise.resolve();

        expect(getLogs).toHaveBeenCalledTimes(1);
        expect(getPlainLogs).not.toHaveBeenCalled();
    });

    // -------------------------------------------------------------------------
    // Pagination in plain view
    // -------------------------------------------------------------------------

    test('calls getPlainLogs on page change when in plain view', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        jest.clearAllMocks();

        // Simulate moving to the next page
        (wrapper.instance() as Logs).nextPage();
        wrapper.update();

        expect(getPlainLogs).toHaveBeenCalledTimes(1);
    });

    test('does not call getPlainLogs on page change when in formatted view', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        jest.clearAllMocks();

        (wrapper.instance() as Logs).nextPage();
        wrapper.update();

        expect(getPlainLogs).not.toHaveBeenCalled();
    });

    test('resets page to 0 when switching views to avoid stale pagination', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        // Advance to page 2 in formatted view
        const instance = wrapper.instance() as Logs;
        instance.nextPage();
        instance.nextPage();
        wrapper.update();
        expect(wrapper.state('page')).toBe(2);

        // Switch to plain view
        (wrapper.find(Toggle).prop('onToggle') as () => void)();
        wrapper.update();

        expect(wrapper.state('page')).toBe(0);
    });

    // -------------------------------------------------------------------------
    // Snapshot tests (canonical states only)
    // -------------------------------------------------------------------------

    test('matches snapshot in formatted view (isPlainLogs false)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={false}
            />,
        );

        expect(wrapper).toMatchSnapshot();
    });

    test('matches snapshot in plain view (isPlainLogs true)', () => {
        const wrapper = shallow(
            <Logs
                {...baseProps}
                isPlainLogs={true}
            />,
        );

        expect(wrapper).toMatchSnapshot();
    });
});
