# Test Plan: Plain/Formatted View Toggle — Server Logs Page

## Scope
The `Logs` component (`webapp/channels/src/components/admin_console/server_logs/logs.tsx`)
is the unit under test. It owns the toggle that switches between the formatted
`LogList` (JSON-structured DataGrid) and the `PlainLogList` (monospace strings).

## Behavior Being Specified

| # | Behavior |
|---|----------|
| B1 | When `LogSettings.FileJson` is `false` (`isPlainLogs=true`), `viewPlain` initialises to `true` |
| B2 | When `isPlainLogs=false`, `viewPlain` initialises to `false` |
| B3 | A `Toggle` is rendered with id `logs-plain-view-toggle` |
| B4 | The toggle's `toggled` prop reflects `viewPlain` state |
| B5 | The toggle's `disabled` prop is `true` iff `isPlainLogs=true` |
| B6 | The label carries a descriptive tooltip iff `isPlainLogs=true` |
| B7 | No tooltip appears on the label when `isPlainLogs=false` |
| B8 | When `viewPlain=false`, `LogList` is rendered and `PlainLogList` is not |
| B9 | When `viewPlain=true`, `PlainLogList` is rendered and `LogList` is not |
| B10 | Clicking the toggle flips `viewPlain` (false→true and true→false) |
| B11 | Toggling resets `page` to `0` |
| B12 | When switching TO plain view and `plainLogs` is empty, `getPlainLogs` is called |
| B13 | When switching TO plain view and `plainLogs` already has data, `getPlainLogs` is NOT called |
| B14 | When switching TO formatted view and `logs` is empty, `getLogs` is called |
| B15 | When switching TO formatted view and `logs` already has data, `getLogs` is NOT called |
| B16 | On mount with `viewPlain=true`, `getPlainLogs` is called; `getLogs` is not |
| B17 | On mount with `viewPlain=false`, `getLogs` is called; `getPlainLogs` is not |

## Testing Strategy
- **Framework**: Jest 29 + Enzyme (`shallow`) — matches the dominant pattern in the
  `admin_console` subtree.
- **Shallow rendering** is used so child components (`LogList`, `PlainLogList`,
  `Toggle`) appear as stubs; internal state and callback logic is directly exercised
  via `instance()` and `setState`.
- All action props are `jest.fn().mockResolvedValue({})` to avoid unhandled promise
  rejections.
- `jest.clearAllMocks()` is called after mount where lifecycle side-effects would
  pollute call-count assertions.
- Snapshot tests act as a regression guard for the full rendered tree (both modes).