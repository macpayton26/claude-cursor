# Test Plan: WCAG aria-label for Post Boxes and Search Bar

## What behavior is being specified

WCAG 2.1 (SC 1.3.1, 4.1.2) requires that every form control (textarea, input) has a programmatic label. The aXe Chrome extension flagged three components:

1. **Center channel post box** — the `<textarea>` rendered inside `Textbox` (id `post_textbox`) in `create_post.jsx`
2. **RHS reply box** — the `<textarea>` rendered inside `Textbox` (id `reply_textbox`) in `create_comment.jsx`
3. **Search input** — the `<input>` rendered inside `SuggestionBox` (id `searchBox`) in `search_bar.jsx`

Each element must receive an `aria-label` attribute (or a linked `<label>` element) so assistive technology can announce the field's purpose.

## Testing Strategy

### Framework
- **Jest + Enzyme** — matches the codebase's existing test tooling
- `shallowWithIntl` (from `tests/helpers/intl-test-helper`) for components using react-intl
- `shallow` (from enzyme) for components that don't use intl directly

### Approach
- **Shallow rendering** — tests stop at the component boundary (Textbox / SuggestionBox), verifying that the aria-label prop is passed from the parent. A separate `textbox.test.jsx` verifies that Textbox forwards the prop to its inner SuggestionBox.
- **TDD order**: Tests are written before implementation, so they fail until the aria-label props are added.
- **Arrange → Act → Assert** structure throughout.

### Test categories covered

| Category | Description |
|---|---|
| Positive | aria-label present, truthy, matches expected text |
| Negative | aria-label absent (before implementation), empty string rejected |
| Edge case | Read-only channel state, channel with no display_name |
| Prop passthrough | Textbox forwards aria-label to its inner SuggestionBox |

## How tests validate the issue requirements

| Requirement | Test location |
|---|---|
| `post_textbox` textarea has aria-label | `create_post.test.jsx` — "aria-label" describe block |
| Label reflects channel name for writable channel | `create_post.test.jsx` |
| Label uses read-only message when channel is read-only | `create_post.test.jsx` |
| `reply_textbox` textarea has aria-label | `create_comment.test.jsx` — "aria-label" describe block |
| RHS label uses read-only message when channel is read-only | `create_comment.test.jsx` |
| Search `SuggestionBox` has aria-label | `search_bar.test.jsx` |
| Search aria-label value is "Search" | `search_bar.test.jsx` |
| `Textbox` component forwards aria-label to SuggestionBox | `components/textbox/textbox.test.jsx` |
| Missing aria-label on Textbox SuggestionBox when not provided | `components/textbox/textbox.test.jsx` |
