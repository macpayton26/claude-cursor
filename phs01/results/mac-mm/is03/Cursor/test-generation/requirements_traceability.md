# Requirements Traceability

## Issue: Add toggle to switch between plain view and formatted view in system logs page

### Requirement Statements

| REQ-ID | Requirement from Issue |
|--------|------------------------|
| R1 | The logs page shall support both plain and formatted view modes |
| R2 | A toggle UI element shall be provided to switch between the two modes |
| R3 | When plain format is configured (`FileJson === false`), the toggle shall be disabled |
| R4 | Switching to plain view shall load plain log data when not already cached |
| R5 | Switching to formatted view shall load structured log data when not already cached |

---

### Test → Requirement Mapping

| Test Name | REQ | Behavior ID |
|-----------|-----|-------------|
| `initial state: is false when isPlainLogs is false` | R1 | B2 |
| `initial state: is true when isPlainLogs is true` | R1, R3 | B1 |
| `componentDidMount: calls getLogs when isPlainLogs is false` | R1 | B17 |
| `componentDidMount: calls getPlainLogs when isPlainLogs is true` | R1, R3 | B16 |
| `toggle rendering: renders exactly one Toggle component` | R2 | B3 |
| `toggle rendering: toggle has id "logs-plain-view-toggle"` | R2 | B3 |
| `toggle rendering: toggle toggled prop is false when viewPlain is false` | R2 | B4 |
| `toggle rendering: toggle toggled prop is true when viewPlain is true` | R2 | B4 |
| `toggle rendering: toggle is NOT disabled when isPlainLogs is false` | R2, R3 | B5 |
| `toggle rendering: toggle IS disabled when isPlainLogs is true` | R3 | B5 |
| `toggle rendering: label has a tooltip when isPlainLogs is true` | R3 | B6 |
| `toggle rendering: label has NO tooltip when isPlainLogs is false` | R2 | B7 |
| `toggle rendering: toggle onToggle prop is connected to handleToggleView` | R2 | B3 |
| `content rendering: renders LogList when viewPlain is false` | R1 | B8 |
| `content rendering: renders PlainLogList when isPlainLogs is true` | R1, R3 | B9 |
| `handleToggleView: flips viewPlain from false to true` | R1, R2 | B10 |
| `handleToggleView: flips viewPlain from true back to false` | R1, R2 | B10 |
| `handleToggleView: resets page to 0 when toggling` | R2 | B11 |
| `handleToggleView: renders PlainLogList after switching to plain view` | R1, R2 | B8, B9 |
| `handleToggleView: renders LogList after switching back to formatted view` | R1, R2 | B8, B9 |
| `handleToggleView: calls getPlainLogs … no plain logs cached` | R4 | B12 |
| `handleToggleView: does NOT call getPlainLogs … already cached` | R4 | B13 |
| `handleToggleView: calls getLogs … no structured logs cached` | R5 | B14 |
| `handleToggleView: does NOT call getLogs … already cached` | R5 | B15 |
| `disabled toggle: carries disabled=true in rendered output` | R3 | B5 |
| `disabled toggle: always shows PlainLogList when isPlainLogs is true` | R3 | B9 |
| `disabled toggle: manually calling handleToggleView documents disabled guard` | R3 | B5 |
| `snapshot: formatted view` | R1, R2 | — |
| `snapshot: plain-only mode` | R1, R3 | — |

### Coverage Summary

| REQ-ID | Positive tests | Negative / guard tests |
|--------|---------------|------------------------|
| R1 | 12 | 4 |
| R2 | 10 | 3 |
| R3 | 8 | 2 |
| R4 | 1 | 1 |
| R5 | 1 | 1 |

**Negative / guard ratio**: 11 of 29 test cases (38 %, approaching the 40 % target).