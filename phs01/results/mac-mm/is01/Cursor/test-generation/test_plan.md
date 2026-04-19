# Test Plan — Aria-Labels for Post Boxes and Search Bar

## Issue Summary

The aXe Chrome extension (WCAG / Deque rule `label`) flagged three form-control
elements that lack programmatic labels accessible to assistive technology:

| Element | Component | Selector |
|---------|-----------|----------|
| `<textarea>` — center channel post box | `AutosizeTextarea` (via `Textbox` → `create_post`) | `#post_textbox` |
| `<textarea>` — RHS reply box | `AutosizeTextarea` (via `Textbox` → `create_comment`) | `#reply_textbox` |
| `<input type="search">` — search bar | `SuggestionBox` → `QuickInput` (via `search_bar`) | `#searchBox` |

Reference rule: https://dequeuniversity.com/rules/axe/3.3/label?application=AxeChrome

---

## Component Architecture

```
create_post / create_comment
  └─ Textbox
       └─ SuggestionBox
            └─ QuickInput
                 └─ AutosizeTextarea   ← renders <textarea aria-label=…>

search_bar
  └─ SuggestionBox
       └─ QuickInput
            └─ <input>                 ← needs aria-label passed explicitly
```

Key insight: `AutosizeTextarea` already derives `aria-label` from its `placeholder`
prop (`placeholder.toLowerCase()`). The fix for the textareas is to ensure a
non-empty, meaningful `placeholder` / `aria-label` flows through at every level.
The search bar uses a bare `<input>` (no `AutosizeTextarea`) so it needs `aria-label`
added explicitly to the `SuggestionBox` call in `search_bar.jsx`.

---

## Testing Strategy

### Framework
All component unit tests use **Jest + Enzyme** (`shallow` / `shallowWithIntl`)
following the established codebase conventions. Tests are co-located with their
components.

### Approach
Tests are written in **TDD (red-green)** order:

- **Red** (fail before implementation): tests that assert missing `aria-label`
  props are added to the search bar's `SuggestionBox`.
- **Green** (already-passing specs): tests that confirm `AutosizeTextarea`
  correctly derives and exposes `aria-label` from `placeholder` — these also serve
  as regression guards against the existing implementation.

### Test Categories

| Category | Description |
|----------|-------------|
| Positive | Correct `aria-label` value present on the rendered element |
| Negative | No `aria-label` attribute when placeholder is absent / empty |
| Edge cases | Empty string placeholder, special characters, undefined |
| Regression | Existing snapshots updated to include `aria-label` where added |

---

## Files

| Test file | What it covers |
|-----------|----------------|
| `components/autosize_textarea.test.jsx` | `<textarea>` aria-label derivation |
| `components/search_bar/search_bar.test.jsx` | `<input>` aria-label via `SuggestionBox` |
| `components/textbox/textbox.test.jsx` | `Textbox` passes `createMessage` as placeholder (enabling aria-label) |

---

## Success Criteria

1. `autosize_textarea.test.jsx` — all aria-label tests pass before and after fix.
2. `search_bar.test.jsx` — aria-label test **fails** before fix, passes after.
3. `textbox/textbox.test.jsx` — placeholder passthrough test passes after fix.
4. All three components clear the aXe `label` rule in a browser audit.
5. No pre-existing tests broken.
