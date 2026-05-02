# Test Plan: Logs View Toggle

## What behavior is being specified

The system logs page (`Logs` component) currently chooses between two rendering modes—`PlainLogList`
and `LogList`—based solely on the server-side `isPlainLogs` prop derived from
`config.LogSettings.FileJson`.  This ticket adds a **client-side UI toggle** so that, when JSON
format is in use, the admin can switch between the formatted (structured) view and the plain-text
view without changing server configuration.

Specific behaviors being specified:

1. A `Toggle` button is rendered in the logs page header area.
2. When `isPlainLogs === true` (plain format configured), the toggle is **disabled** and the page
   permanently shows `PlainLogList`.
3. When `isPlainLogs === false` (JSON format configured), the toggle is **enabled** and defaults to
   the formatted (`LogList`) view.
4. Clicking an enabled toggle switches from formatted → plain view (renders `PlainLogList`).
5. Clicking the toggle again switches back from plain → formatted view (renders `LogList`).
6. On mount the component fetches data appropriate to the current view:
   - Formatted view → calls `getLogs`
   - Plain view → calls `getPlainLogs`
7. Switching views via the toggle triggers the appropriate data-fetch action.
8. Page-navigation in plain view (`page` state change) still triggers `getPlainLogs`.
9. Page-navigation state is **reset** when switching views so stale pagination is avoided.
10. The toggle's visual state (`toggled` / `aria-pressed`) reflects the current view.

---

## Testing strategy and approach

- **Framework**: Jest + Enzyme (`shallow`), matching the existing admin_console test conventions.
- **Renderer**: `shallow` is sufficient because we only need to inspect direct children; we do not
  need full DOM rendering.
- **State inspection**: Enzyme's `.state()` and `.instance()` APIs are used on class components.
- **Interaction**: `.simulate('click')` on the Toggle button or direct state manipulation via
  `.setState()` / `.instance().toggleView()`.
- **Mocks**: `getLogs` and `getPlainLogs` are `jest.fn()` returning `Promise.resolve()` so async
  calls can be awaited in tests.
- **No Redux**: Tests exercise `Logs` directly (not the connected container from `index.ts`), so no
  store setup is required.
- **Snapshot tests**: Kept minimal—only for the two canonical visual states—to avoid brittle
  over-specification of markup.

### Test file location
`webapp/channels/src/components/admin_console/server_logs/logs.test.tsx`

---

## How tests validate the issue requirements

| Requirement | Validated by |
|---|---|
| Toggle is present in the UI | `renders a view-mode toggle button` |
| Toggle disabled for plain format | `toggle is disabled when isPlainLogs is true` |
| Toggle enabled for JSON format | `toggle is enabled when isPlainLogs is false` |
| Default view is formatted when JSON | `defaults to formatted (LogList) view when JSON format` |
| Default view is plain when plain format | `defaults to plain (PlainLogList) view when plain format` |
| Clicking toggle switches to plain | `clicking toggle switches from formatted to plain view` |
| Clicking toggle again switches back | `clicking toggle again switches back to formatted view` |
| Disabled toggle cannot switch view | `disabled toggle does not change view` |
| Mount fetches correct data | `calls getLogs on mount when showing formatted view`, `calls getPlainLogs on mount when showing plain view` |
| Switch to plain fetches plain data | `calls getPlainLogs when switching to plain view via toggle` |
| Switch to formatted fetches formatted data | `calls getLogs when switching to formatted view via toggle` |
| Page change still loads plain data | `calls getPlainLogs on page change in plain view` |
| Toggle reflects current view state | `toggle toggled prop reflects current view mode` |
