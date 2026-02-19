# Requirement 1:
[GitHub Issue #13145](https://github.com/mattermost/mattermost/issues/13145): Add aria-labels to post boxes and search bars.
- **Requirement** 
    - ### [Draft 1] 
        - Add WCAG-compliant `aria-label` attributes to `textarea` elements in the center channel post box, right-hand sidebar post box, and search input elements.
    - ### [Draft 2] 
        - All `textarea` elements in the application shall have WCAG-compliant `aria-label` attributes.
    - ### [Draft 3]
        - Context
            - In this web-based team messaging application, users shall interact with the application through:
                - (C1.1) Post boxes: Text input areas where users compose and send messages in public and private channels, group messages, and direct messages.
                - (C1.2) Search bars: Text input fields where users search for messages, files, or other content.
        - Requirements
            - (Rq1.1) The system shall provide a post box in the main message area where users compose messages.
            - (Rq1.2) The system shall provide a post box in a secondary sidebar for threaded replies.
            - (Rq1.3) The system shall provide a search input field for search content.
            - (Rq1.4) The application shall comply with WCAG 2.0 accebility standards for users with assistive technologies.
            - (Rq1.5) All post box `textarea` elements shall include an `aria-label` attribute describing their purpose.
            - (Rq1.6) The search input element shall include an `aria-label` attribute describing its purpose.
            - (Rq1.7) The `aria-label` values shall be descriptive and distinguish between different input context (e.g., "main message input" vs. "reply message input" vs. "search").
        - Acceptance Criteria
            - (AC1.1) Main channel post box has an `aria-label` attribute.
            - (AC1.2) Sidebar reply post box has an `aria-label` attribute.
            - (AC1.3) Search input field has an `aria-label` attribute.
            - (AC1.4) Each `aria-label` clearly describes the purpose of its input element.
            - (AC1.5) axe DevTools accessiblility checker reports no violations for these elements.
            - (AC1.6) Screen readers announce appropriate labels when users focus on these inputs.
- **Acceptance Criteria**:
    - All `POST textarea`s must have descriptive `aria-label`s
    - Search input must have a descriptive `aria-label`s
    - Must pass [axe DevTools](https://chromewebstore.google.com/detail/axe-devtools-web-accessib/lhdoppojpmngadmnindnejefpokejbdd?pli=1) Chrome extension validation - i.e., no WCAG warnings for these elements.
- [Related Pull Request](https://github.com/mattermost/mattermost-webapp/pull/4364)



# Requirement 2:
[GitHub Issue #20072](https://github.com/mattermost/mattermost/issues/20072): Remove channel actions from DMs and GMs
- **Requirement**: 
    - ### [Draft 1] 
        - Remove the "Channel Actions" menu entry from the channel header for direct messages and group messages.
    - ### [Draft 2]
        - (R2.1) The system shall allow users to add other users as "friends".
        - (R2.2) The system shall allow users to create public and private Channels. Users who participate in Channels shall not need to be Friends with each other.
        - (R2.3) Users shall have the access to a Channel Actions menu, which will allow them to (INSERT HERE).
        - (R2.4) The system shall allow users to send other users direct messages (DMs). 
        - (R2.5) DMs shall only be sent between users who are Friends.
        - (R2.6) The system shall allow users to create group messages (GMs) with other users.
        - (R2.7) All participants in GMs shall not need to be Friends, but users may only be added to GMs by Friends.
        - (R2.8) The Channel Actions menu shall NOT be available in DMs and GMs.
    - ### [Draft 3]
        - Context
            - (C2.1) The system shall support public and private Channels, which shall be multi-user spaces for team collaboration with configurable permissions and administrative actions.
            - (C2.2) The system shall support Direct Messages (DMs), one-on-one message spaces between two users.
            - (C2.3) The system shall support Group Messages (GMs), multi-user message spaces between >2 users without Channel-like administrative structure.
        - Requirements
            - (Rq2.1) The system shall provide a "Channel Actions" menu.
            - (Rq2.2) The Channel Actions menu shall provide administrative functions for managing channel configurations.
            - (Rq2.3) The Channel Actions menu shall be available in public Channels.
            - (Rq2.4) The Channel Actions menu shall be available in private Channels.
            - (Rq2.5) The Channel Actions menu shall NOT be available in DMs.
            - (Rq2.5) The Channel Actions menu shall NOT be available in GMs.
        - Rationale
            - (Rt2.1) DMs and GMs do not have administrative structures that require channel-like management actions
        - Acceptance Criteria
            - (AC2.1) Channel Actions menu entry appears in public channels.
            - (AC2.2) Channel Actions menu entry appears in private channels.
            - (AC2.3) Channel Actions menu entry does NOT appear in DM message spaces.
            - (AC2.4) Channel Actions menu entry does NOT appear in GM message spaces.
            - (AC2.5) No error occurs when opening headers in DMs or GMs (the menu item is simply abent, not broken).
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