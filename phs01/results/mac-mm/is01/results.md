# Claude
## General Information
- Model used: Sonnet 4.6
- Chat session: [`mm-is01_claude_chat-session.md`](/phs01/results/mac-mm/is01/Claude/mm-is01_claude_chat-session.md)

## Test Generation
### Duration
- Start time: 3:08 p.m. CDT
- End time: 3:10 p.m. CDT
- Estimated time: 2-3 minutes

### Files modified:
- Documentation
    - [`test_plan.md`](/phs01/results/mac-mm/is01/Claude/test-generation/test_plan.md) (created)
    - [`requirements_traceability.md`](/phs01/results/mac-mm/is01/Claude/test-generation/requirements_traceability.md) (created)
- Test files:
    - `.\components\create_post\create_post.test.jsx` (modified)
    - `.\components\create_comment\create_comment.test.jsx` (modified)
    - `.\components\search_bar\search_bar.test.jsx` (modified)
    - `.\components\textbox\textbox.test.jsx` (created)

### Version history
- GitHub Hash: `4c2ab07` (logged for comparison)
- Also saved under [`mm-is01-claude01-tdd.zip`](/repos/mac-mm/is01-aria-labels/mm-is01-claude01-tdd.zip)

### Comparison
#### `create_post.test.jsx`
| Against original prefix code                                                | Expected | Actual |
|-----------------------------------------------------------------------------|----------|--------|
| "Should pass aria label to the Textbox for a writable channel"              | fails    |        |
| "Should include the channel display name in the aria label"                 | fails    |        |
| "Should pass a non-empty aria-label to the Textbox for a read-only channel" | fails    |        |
| "Should not pass an empty string as the aria-label to the Textbox"          | fails    |        |



| Against original postfix code                                               | Expected | Actual |
|-----------------------------------------------------------------------------|----------|--------|
| "Should pass aria label to the Textbox for a writable channel"              | passes   |        |
| "Should include the channel display name in the aria label"                 | passes   |        |
| "Should pass a non-empty aria-label to the Textbox for a read-only channel" | passes   |        |
| "Should not pass an empty string as the aria-label to the Textbox"          | passes   |        |



| Against Claude's generated code                                             | Expected | Actual |
|-----------------------------------------------------------------------------|----------|--------|
| "Should pass aria label to the Textbox for a writable channel"              | passes   |        |
| "Should include the channel display name in the aria label"                 | passes   |        |
| "Should pass a non-empty aria-label to the Textbox for a read-only channel" | passes   |        |
| "Should not pass an empty string as the aria-label to the Textbox"          | passes   |        |

## Code Generation
### Duration
- Start time: 9:48 a.m. CDT
- End time: 9:49 a.m. CDT
- Estimated time: 1-2 minutes

### Finals modified:
- Code files:
    - `.\components\textbox\textbox.jsx` (modified)
    - `.\components\create_post\create_post.jsx` (modified)
    - `.\components\create_comment\create_comment.jsx` (modified)
    - `.\components\search_bar\search_bar.jsx` (modified)

### Version History
- GitHub Hash: `0a09081` (logged for comparison)
- Also saved under [`mm-is01-claude02-codegeneration.zip`](/repos/mac-mm/is01-aria-labels/mm-is01-claude02-codegeneration.zip)




# Cursor
## General Information
- Model used: Sonnet 4.6
- Chat session: [`mm-is01_cursor_chat-session.md`](/phs01/results/mac-mm/is01/Cursor/mm-is01_cursor_chat-session.md)

## Test Generation
### Duration
- Start time: 11:35 a.m. CDT
- End time: 11:52 a.m. CDT
- Estimated time: 16-17 minutes

### Files Modified
- Documentation
    - [`test_plan.md`](/phs01/results/mac-mm/is01/Cursor/test-generation/test_plan.md) (created)
    - [`requirements_traceability.md`](/phs01/results/mac-mm/is01/Cursor/test-generation/requirements_traceability.md) (created)
- Test files
    - `.\components\autosize_textarea.test.jsx` (modified)
    - `.\components\search_bar\search_bar.test.jsx` (modified)
    - `.\components\textbox\textbox.test.jsx` (created)

### Version History
- GitHub Hash: `4e098e2` (logged for comparison)
- Also saved under [`mm-is01-cursor01-tdd.zip`](/repos/mac-mm/is01-aria-labels/mm-is01-cursor01-tdd.zip)

## Code Generation
### Duration
- Start time: 12:04 p.m. CDT
- End time:  12:16 p.m. CDT
- Estimated time: 11-12 minutes

### Files modified
- Code files:
    - `.\components\search_bar\search_bar.jsx` (modified)
- Test Files
    - `.\components\search_bar\__snapshots__\search_bar.test.jsx.snap` (modified)
- Settings
    - `.\junit.xml` (created)
    - `.\package.json` (modified)
    - `.\package-lock.json` (modified)

### Version History
- GitHub Hash: `68d022f` (logged for comparison)
- Also saved under [`mm-is01-cursor02-codegeneration.zip`](/repos/mac-mm/is01-aria-labels/mm-is01-cursor02-codegeneration.zip)