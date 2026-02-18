# Requirement 1:
[GitHub Issue #13145](https://github.com/mattermost/mattermost/issues/13145): Add aria-labels to post boxes and search bars.
- **Requirement**: Add WCAG-compliant `aria-label` attributes to `textarea` elements in the center channel post box, right-hand sidebar post box, and search input elements.
- **Acceptance Criteria**:
    - All `POST textarea`s must have descriptive `aria-label`s
    - Search input must have a descriptive `aria-label`s
    - Must pass [axe DevTools](https://chromewebstore.google.com/detail/axe-devtools-web-accessib/lhdoppojpmngadmnindnejefpokejbdd?pli=1) Chrome extension validation - i.e., no WCAG warnings for these elements.
- [Related Pull Request](https://github.com/mattermost/mattermost-webapp/pull/4364)

# Requirement 2:
[GitHub Issue #20072](https://github.com/mattermost/mattermost/issues/20072): Remove channel actions from DMs and GMs
- **Requirement**: Remove the "Channel Actions" menu entry from the channel header for direct messages and group messages.
- **Acceptance Criteria**:
    - Channel Actions menu should appear in public and private channels.
    - Channel Actions menu should NOT appear in DM channels.
    - Channel Actions menu should NOT appear in GM channels.
- [Related Pull Request](https://github.com/mattermost/mattermost-plugin-playbooks/pull/1216)