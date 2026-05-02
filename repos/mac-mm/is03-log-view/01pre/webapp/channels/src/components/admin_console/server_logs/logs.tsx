// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import debounce from 'lodash/debounce';
import React from 'react';
import {FormattedMessage, defineMessages} from 'react-intl';

import type {
    LogFilter,
    LogLevels,
    LogObject,
    LogServerNames,
} from '@mattermost/types/admin';

import Toggle from 'components/toggle';
import AdminHeader from 'components/widgets/admin_console/admin_header';

import LogList from './log_list';
import PlainLogList from './plain_log_list';

import './log_list.scss';

type Props = {
    logs: LogObject[];
    plainLogs: string[];
    isPlainLogs: boolean;
    actions: {
        getLogs: (logFilter: LogFilter) => Promise<unknown>;
        getPlainLogs: (
            page?: number | undefined,
            perPage?: number | undefined
        ) => Promise<unknown>;
    };
};

type State = {
    dateFrom: string;
    dateTo: string;
    filteredLogs: LogObject[];
    loadingLogs: boolean;
    logLevels: LogLevels;
    search: string;
    serverNames: LogServerNames;
    page: number;
    perPage: number;
    loadingPlain: boolean;
    viewPlain: boolean;
};

const messages = defineMessages({
    title: {id: 'admin.logs.title', defaultMessage: 'Server Logs'},
    bannerDesc: {id: 'admin.logs.bannerDesc', defaultMessage: 'To look up users by User ID or Token ID, go to User Management > Users and paste the ID into the search filter.'},
    plainViewToggleLabel: {id: 'admin.logs.plainViewToggleLabel', defaultMessage: 'Plain view'},
    plainViewToggleDisabledTooltip: {id: 'admin.logs.plainViewToggleDisabledTooltip', defaultMessage: 'Formatted view is unavailable because file logs are not configured to use JSON format.'},
});

export const searchableStrings = [
    messages.title,
    messages.bannerDesc,
];

export default class Logs extends React.PureComponent<Props, State> {
    constructor(props: Props) {
        super(props);
        this.state = {
            dateFrom: '',
            dateTo: '',
            filteredLogs: [],
            loadingLogs: true,
            logLevels: [],
            search: '',
            serverNames: [],
            page: 0,
            perPage: 1000,
            loadingPlain: true,
            viewPlain: props.isPlainLogs,
        };
    }

    componentDidMount() {
        if (this.state.viewPlain) {
            this.reloadPlain();
        } else {
            this.reload();
        }
    }

    componentDidUpdate(prevProps: Props, prevState: State) {
        if (this.state.page !== prevState.page && this.state.viewPlain) {
            this.reloadPlain();
        }
    }

    nextPage = () => {
        this.setState({page: this.state.page + 1});
    };

    previousPage = () => {
        this.setState({page: this.state.page - 1});
    };

    reload = async () => {
        this.setState({loadingLogs: true});
        await this.props.actions.getLogs({
            serverNames: this.state.serverNames,
            logLevels: this.state.logLevels,
            dateFrom: this.state.dateFrom,
            dateTo: this.state.dateTo,
        });
        this.setState({loadingLogs: false});
    };

    reloadPlain = async () => {
        this.setState({loadingPlain: true});
        await this.props.actions.getPlainLogs(
            this.state.page,
            this.state.perPage,
        );
        this.setState({loadingPlain: false});
    };

    onSearchChange = (search: string) => {
        this.setState({search}, () => this.performSearch());
    };

    performSearch = debounce(() => {
        const {search} = this.state;
        const filteredLogs = this.props.logs.filter((log) => {
            // to be improved
            return `${log.caller}${log.msg}${log.worker}${log.worker}`.toLowerCase().includes(search.toLowerCase());
        });
        this.setState({filteredLogs});
    }, 200);

    onFiltersChange = ({
        dateFrom,
        dateTo,
        logLevels,
        serverNames,
    }: LogFilter) => {
        this.setState({dateFrom, dateTo, logLevels, serverNames}, () =>
            this.reload(),
        );
    };

    handleToggleView = () => {
        const viewPlain = !this.state.viewPlain;
        this.setState({viewPlain, page: 0}, () => {
            if (viewPlain && this.props.plainLogs.length === 0) {
                this.reloadPlain();
            } else if (!viewPlain && this.props.logs.length === 0) {
                this.reload();
            }
        });
    };

    render() {
        const {isPlainLogs} = this.props;
        const {viewPlain} = this.state;

        const viewToggle = (
            <div className='logs-view-toggle'>
                <label
                    className='logs-view-toggle__label'
                    title={isPlainLogs ? messages.plainViewToggleDisabledTooltip.defaultMessage : undefined}
                >
                    <Toggle
                        id='logs-plain-view-toggle'
                        toggled={viewPlain}
                        onToggle={this.handleToggleView}
                        disabled={isPlainLogs}
                        toggleClassName='btn-toggle-primary'
                        size='btn-sm'
                    />
                    <span className='logs-view-toggle__text'>
                        <FormattedMessage {...messages.plainViewToggleLabel}/>
                    </span>
                </label>
            </div>
        );

        const content = viewPlain ? (
            <>
                <div className='banner'>
                    <div className='banner__content'>
                        <FormattedMessage {...messages.bannerDesc}/>
                    </div>
                </div>
                <button
                    type='submit'
                    className='btn btn-primary'
                    onClick={this.reloadPlain}
                >
                    <FormattedMessage
                        id='admin.logs.ReloadLogs'
                        defaultMessage='Reload Logs'
                    />
                </button>
                <PlainLogList
                    logs={this.props.plainLogs}
                    nextPage={this.nextPage}
                    previousPage={this.previousPage}
                    page={this.state.page}
                    perPage={this.state.perPage}
                />
            </>
        ) : (
            <>
                <div className='logs-banner'>
                    <div className='banner'>
                        <div className='banner__content'>
                            <FormattedMessage {...messages.bannerDesc}/>
                        </div>
                    </div>
                    <button
                        type='submit'
                        className='btn btn-primary'
                        onClick={this.reload}
                    >
                        <FormattedMessage
                            id='admin.logs.ReloadLogs'
                            defaultMessage='Reload Logs'
                        />
                    </button>
                </div>
                <LogList
                    loading={this.state.loadingLogs}
                    logs={this.state.search ? this.state.filteredLogs : this.props.logs}
                    onSearchChange={this.onSearchChange}
                    search={this.state.search}
                    onFiltersChange={this.onFiltersChange}
                    filters={{
                        dateFrom: this.state.dateFrom,
                        dateTo: this.state.dateTo,
                        logLevels: this.state.logLevels,
                        serverNames: this.state.serverNames,
                    }}
                />
            </>
        );
        return (
            <div className='wrapper--admin'>
                <AdminHeader>
                    <FormattedMessage {...messages.title}/>
                </AdminHeader>
                <div className='admin-console__wrapper'>
                    <div className='admin-logs-content admin-console__content'>
                        {viewToggle}
                        {content}
                    </div>
                </div>
            </div>
        );
    }
}
