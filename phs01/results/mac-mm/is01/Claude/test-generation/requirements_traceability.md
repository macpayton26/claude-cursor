# Requirements Traceability

## Issue: Add aria-labels to post boxes and search bars

Source: aXe Chrome extension / WCAG 2.1 SC 1.3.1 & 4.1.2
Reference: https://dequeuniversity.com/rules/axe/3.3/label?application=AxeChrome

---

## Requirements

| ID | Requirement |
|---|---|
| R1 | Center channel post box (`post_textbox`) must have an `aria-label` on its textarea |
| R2 | The center channel aria-label must reflect the channel name for writable channels |
| R3 | The center channel aria-label must be non-empty for read-only channels |
| R4 | RHS reply box (`reply_textbox`) must have an `aria-label` on its textarea |
| R5 | The RHS reply aria-label must be "Add a comment..." for writable threads |
| R6 | The RHS reply aria-label must be non-empty for read-only channels |
| R7 | Search input (`searchBox`) must have an `aria-label` on its input element |
| R8 | The search aria-label must be "Search" |
| R9 | The `Textbox` component must forward an `aria-label` prop to its inner `SuggestionBox` |
| R10 | The `Textbox` component must not add an `aria-label` to `SuggestionBox` when none is provided |

---

## Test Case to Requirement Map

| Test Case | File | Requirement(s) |
|---|---|---|
| "should pass aria-label to the Textbox for a writable channel" | `create_post.test.jsx` | R1, R2 |
| "should include the channel display name in the aria-label" | `create_post.test.jsx` | R2 |
| "should pass a non-empty aria-label to the Textbox for a read-only channel" | `create_post.test.jsx` | R1, R3 |
| "should not pass an empty string as the aria-label to the Textbox" | `create_post.test.jsx` | R1 |
| "should pass aria-label to the Textbox in the RHS reply box" | `create_comment.test.jsx` | R4 |
| "should pass 'Add a comment...' as the aria-label for a writable thread" | `create_comment.test.jsx` | R4, R5 |
| "should pass a non-empty aria-label to the Textbox for a read-only channel" | `create_comment.test.jsx` | R4, R6 |
| "should not pass an empty string as the aria-label to the Textbox" | `create_comment.test.jsx` | R4 |
| "should have an aria-label on the SuggestionBox search input" | `search_bar.test.jsx` | R7 |
| "should set the aria-label to 'Search' on the SuggestionBox" | `search_bar.test.jsx` | R7, R8 |
| "should have the same aria-label regardless of search terms" | `search_bar.test.jsx` | R8 |
| "should not have an empty string as the aria-label on the SuggestionBox" | `search_bar.test.jsx` | R7 |
| "should forward aria-label to the inner SuggestionBox when provided" | `textbox.test.jsx` | R9 |
| "should forward any non-empty string aria-label to the inner SuggestionBox" | `textbox.test.jsx` | R9 |
| "should not have aria-label on the SuggestionBox when none is provided" | `textbox.test.jsx` | R10 |
| "should forward a different aria-label than the placeholder" | `textbox.test.jsx` | R9 |

---

## Coverage analysis

- **Positive tests** (valid inputs / expected behavior): 10 of 16 test cases (62.5%)
- **Negative tests** (empty/missing values, absent props): 6 of 16 test cases (37.5%)
- **All 10 requirements** have at least one covering test case.

## Implementation guidance

To make the tests pass, the following changes are required:

### 1. `components/textbox/textbox.jsx`
- Add `aria-label` to `static propTypes` (optional string)
- Pass `aria-label={this.props['aria-label']}` to the `SuggestionBox` element

### 2. `components/create_post/create_post.jsx`
- Pass `aria-label={createMessage}` to the `<Textbox id='post_textbox' .../>` element
  - `createMessage` is already computed in `render()` as the localized placeholder string, making it the natural accessible label

### 3. `components/create_comment/create_comment.jsx`
- Pass `aria-label={createMessage}` to the `<Textbox id='reply_textbox' .../>` element

### 4. `components/search_bar/search_bar.jsx`
- Pass `aria-label={Utils.localizeMessage('search_bar.search', 'Search')}` to the `SuggestionBox` element
  - The same message key is already used for the placeholder, so no new translation string is needed
