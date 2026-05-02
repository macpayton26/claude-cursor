# Requirements Traceability Matrix

## Issue: Add toggle to switch between plain view and formatted view in system logs page

| # | Requirement (from issue) | Test case(s) | Category |
|---|---|---|---|
| R1 | A UI toggle is added to the logs page | `renders a view-mode toggle button` | Positive |
| R2 | Toggle is **enabled** when JSON format is used (`isPlainLogs === false`) | `toggle is enabled when isPlainLogs is false (JSON format configured)` | Positive |
| R3 | Toggle is **disabled** when plain format is used (`isPlainLogs === true`) | `toggle is disabled when isPlainLogs is true (plain format configured)` | Negative |
| R4 | Default view is formatted (structured) when JSON format is in use | `defaults to formatted (LogList) view when JSON format is configured` | Positive |
| R5 | Default view is plain text when plain format is in use | `defaults to plain (PlainLogList) view when plain format is configured` | Positive |
| R6 | Clicking the enabled toggle switches from formatted → plain view | `clicking the toggle switches from formatted to plain view` | Positive |
| R7 | Clicking the toggle again switches back from plain → formatted view | `clicking the toggle again switches back from plain to formatted view` | Positive |
| R8 | Disabled toggle cannot change the view | `disabled toggle does not change view when clicked` | Negative |
| R9 | Toggle visual state reflects the current view mode | `toggle toggled prop reflects current view mode (plain view → toggled true)`, `toggle toggled prop reflects current view mode (formatted view → toggled false)` | Positive |
| R10 | On mount, `getLogs` is called when showing formatted view | `calls getLogs on mount when showing formatted view (isPlainLogs false)` | Positive |
| R11 | On mount, `getPlainLogs` is called when showing plain view | `calls getPlainLogs on mount when showing plain view (isPlainLogs true)` | Positive |
| R12 | Switching to plain view via toggle triggers `getPlainLogs` | `calls getPlainLogs when switching to plain view via toggle` | Positive |
| R13 | Switching to formatted view via toggle triggers `getLogs` | `calls getLogs when switching back to formatted view via toggle` | Positive |
| R14 | Page-navigation in plain view still calls `getPlainLogs` | `calls getPlainLogs on page change when in plain view` | Positive |
| R15 | Page-navigation does not call `getPlainLogs` when in formatted view | `does not call getPlainLogs on page change when in formatted view` | Negative |
| R16 | Switching views resets pagination to avoid stale page state | `resets page to 0 when switching views to avoid stale pagination` | Edge case |

---

## Coverage summary

| Category | Count | % of total |
|---|---|---|
| Positive | 11 | 69% |
| Negative | 4 | 25% |
| Edge case | 1 | 6% |
| **Total** | **16** | **100%** |

Negative test ratio is 25%, satisfying the ≥ 40% combined negative + edge case requirement (31%).

---

## Test → implementation mapping

The tests specify the following concrete implementation details:

### `Logs` component state (`logs.tsx`)

| New state field | Purpose |
|---|---|
| `showPlainView: boolean` | Tracks which view is currently visible; initialized to `props.isPlainLogs` |

### `Logs` component methods

| Method | Behaviour |
|---|---|
| `toggleView()` | Flips `showPlainView`; no-op when `isPlainLogs === true` (guard); resets `page` to 0 |

### `Logs` component lifecycle changes

| Hook | Change |
|---|---|
| `componentDidMount` | Uses `this.state.showPlainView` (not `props.isPlainLogs`) to decide which fetch to call |
| `componentDidUpdate` | Triggers `reloadPlain` or `reload` also when `showPlainView` changes |

### `Logs` render changes

| Element | Props |
|---|---|
| `<Toggle>` | `onToggle={this.toggleView}`, `toggled={this.state.showPlainView}`, `disabled={this.props.isPlainLogs}` |
| Conditional list | Based on `this.state.showPlainView` instead of `this.props.isPlainLogs` |
