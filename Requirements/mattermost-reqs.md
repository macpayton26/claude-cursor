# Requirement 1:
[GitHub Issue #13145](https://github.com/mattermost/mattermost/issues/13145): Add aria-labels to post boxes and search bars.
- **Requirement** 
    - [Draft 1] Add WCAG-compliant `aria-label` attributes to `textarea` elements in the center channel post box, right-hand sidebar post box, and search input elements.
    - [Draft 2] All `textarea` elements in the application shall have WCAG-compliant `aria-label` attributes.
- **Acceptance Criteria**:
    - All `POST textarea`s must have descriptive `aria-label`s
    - Search input must have a descriptive `aria-label`s
    - Must pass [axe DevTools](https://chromewebstore.google.com/detail/axe-devtools-web-accessib/lhdoppojpmngadmnindnejefpokejbdd?pli=1) Chrome extension validation - i.e., no WCAG warnings for these elements.
- [Related Pull Request](https://github.com/mattermost/mattermost-webapp/pull/4364)



# Requirement 2:
[GitHub Issue #20072](https://github.com/mattermost/mattermost/issues/20072): Remove channel actions from DMs and GMs
- **Requirement**: 
    - [Draft 1] Remove the "Channel Actions" menu entry from the channel header for direct messages and group messages.
    - [Draft 2]
        - (R2.1) The system shall allow users to add other users as "friends".
        - (R2.2) The system shall allow users to create public and private Channels. Users who participate in Channels shall not need to be Friends with each other.
        - (R2.3) Users shall have the access to a Channel Actions menu, which will allow them to (INSERT HERE).
        - (R2.4) The system shall allow users to send other users direct messages (DMs). 
        - (R2.5) DMs shall only be sent between users who are Friends.
        - (R2.6) The system shall allow users to create group messages (GMs) with other users.
        - (R2.7) All participants in GMs shall not need to be Friends, but users may only be added to GMs by Friends.
        - (R2.8) The Channel Actions menu shall NOT be available in DMs and GMs.  
- **Acceptance Criteria**:
    - Channel Actions menu should appear in public and private channels.
    - Channel Actions menu should NOT appear in DM channels.
    - Channel Actions menu should NOT appear in GM channels.
- [Related Pull Request](https://github.com/mattermost/mattermost-plugin-playbooks/pull/1216)



# Requirement 3:
[GitHub Issue #20108](https://github.com/mattermost/mattermost/issues/20108): Allow one-character playbook names
- **Draft Requirement**: Remove the minimum character length restriction on playbook names to allow single-character names.
- **Acceptance Criteria**:
    - Users can create playbook with a 1-character name.
    - Validation should still prevent empty names (e.g., 0 characters).
    - Existing validation for maximum length should remain unchanged.
- [Related Pull Request](https://github.com/mattermost/mattermost-plugin-playbooks/pull/1178)



# Requirement 4:
[GitHub Issue #9769](https://github.com/mattermost/mattermost/issues/9769): Create CLI command `webhook webhook move-outgoing`
- **Draft Requirement**: Create a new CLI command to move an outgoing webhook from one team to another.
- **Acceptance Criteria**:
    - Command syntax: `webhook move-outgoing [webhook-id] [team-name]`
    - Command should validate webhook exists
    - Command should validate destination team exists
    - Command should update the webhook's team association
    - Command should return success/error message.
- [Related Pull Request](https://github.com/mattermost/mattermost/pull/12538)