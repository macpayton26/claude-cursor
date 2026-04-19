# Requirements Traceability Matrix

## Issue: Add aria-labels to post boxes and search bars

Reference: https://dequeuniversity.com/rules/axe/3.3/label?application=AxeChrome

---

## Requirements

| ID | Requirement |
|----|-------------|
| R1 | The center-channel post box `<textarea>` must have an `aria-label` attribute |
| R2 | The RHS reply box `<textarea>` must have an `aria-label` attribute |
| R3 | The search bar `<input>` must have an `aria-label` attribute |
| R4 | `aria-label` values must be non-empty (empty string fails the aXe rule) |
| R5 | The hidden reference `<textarea>` must be invisible to the accessibility tree (`aria-hidden`) |
| R6 | The `aria-label` on post box textareas must reflect the purpose of the field (not a generic value) |
| R7 | The `aria-label` on the search input must match the localised "Search" string |

---

## Test Cases → Requirements

### `components/autosize_textarea.test.jsx`

| Test Case | Requirement(s) | Red/Green |
|-----------|---------------|-----------|
| `aria-label > primary textarea has aria-label derived from placeholder (lowercase)` | R1, R2, R4 | Green (already implemented) |
| `aria-label > primary textarea aria-label is already lowercase when placeholder is lowercase` | R1, R2 | Green |
| `aria-label > primary textarea aria-label lowercases a mixed-case placeholder` | R1, R2 | Green |
| `aria-label > primary textarea aria-label is empty string when placeholder is not provided` | R4 (edge) | Green — documents current behaviour; implementations should ensure placeholder is always provided |
| `aria-label > primary textarea aria-label is empty string when placeholder is empty string` | R4 (edge) | Green — same note as above |
| `aria-label > primary textarea aria-label handles placeholder with special characters` | R1, R2 | Green |
| `role and hidden reference > primary textarea has role="textbox"` | R1, R2 | Green |
| `role and hidden reference > reference textarea is aria-hidden` | R5 | Green |
| `role and hidden reference > reference textarea does NOT have role="textbox"` | R5 | Green |
| `id forwarding > primary textarea receives the id prop` | R1, R2 (label-for alternative) | Green |
| `id forwarding > reference textarea gets a suffixed id` | R5 | Green |

### `components/search_bar/search_bar.test.jsx`

| Test Case | Requirement(s) | Red/Green |
|-----------|---------------|-----------|
| `aria-label > SuggestionBox has an aria-label prop so the underlying <input> is labelled` | R3, R4 | **Red** (fails before fix) |
| `aria-label > SuggestionBox aria-label equals the localised "Search" string` | R3, R7 | **Red** (fails before fix) |
| `aria-label > aria-label is independent of the placeholder attribute` | R3 | **Red** (fails before fix) |
| `aria-label > aria-label is still present when search terms are populated` | R3, R4 | **Red** (fails before fix) |
| `aria-label > aria-label is still present in mention-search mode` | R3, R4 | **Red** (fails before fix) |
| `aria-label > aria-label is still present when search results are loading` | R3, R4 | **Red** (fails before fix) |

> **All six "Red" tests become Green after adding `aria-label` to the `SuggestionBox`
> in `components/search_bar/search_bar.jsx`.**

### `components/textbox/textbox.test.jsx`

| Test Case | Requirement(s) | Red/Green |
|-----------|---------------|-----------|
| `aria-label via placeholder passthrough > SuggestionBox receives createMessage as placeholder` | R1, R2, R6 | Green |
| `aria-label via placeholder passthrough > SuggestionBox placeholder reflects an updated createMessage prop` | R1, R2 | Green |
| `aria-label via placeholder passthrough > SuggestionBox placeholder is present for the RHS reply box` | R2, R6 | Green |
| `aria-label via placeholder passthrough > placeholder is non-empty so aria-label in AutosizeTextarea is non-empty` | R4 | Green |
| `aria-label via placeholder passthrough > SuggestionBox receives the correct id for label targeting` | R1, R2 | Green |
| `edge cases > does not crash when createMessage is an empty string` | — (stability) | Green |

---

## Implementation Checklist (Derived from Tests)

- [ ] **`components/search_bar/search_bar.jsx`** — Add `aria-label` prop to the
  `<SuggestionBox>` with value `Utils.localizeMessage('search_bar.search', 'Search')`.
  This is the only change needed to make all Red tests Green.

- [x] **`components/autosize_textarea.tsx`** — Already derives `aria-label` from
  `placeholder` (line 154). No code change needed; tests confirm existing behaviour.

- [x] **`components/textbox/textbox.jsx`** — Already passes `createMessage` to
  `SuggestionBox` as `placeholder` (line 227). No code change needed; tests confirm
  existing prop wiring.

---

## Validation

After implementation, run:

```bash
jest components/autosize_textarea.test.jsx \
     components/search_bar/search_bar.test.jsx \
     components/textbox/textbox.test.jsx
```

All tests must be **Green**. Then open the app in Chrome with the aXe extension
active and confirm that:
- `#post_textbox` clears the `label` rule
- `#reply_textbox` clears the `label` rule
- `#searchBox` clears the `label` rule
