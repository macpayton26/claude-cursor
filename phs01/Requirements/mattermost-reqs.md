# Issue 1:
[GitHub Issue #13145](https://github.com/mattermost/mattermost/issues/13145): Add aria-labels to post boxes and search bars.
- ### [Draft 4]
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
- [Related Pull Request](https://github.com/mattermost/mattermost-webapp/pull/4364)
    - [Pre Repo](https://github.com/mattermost/mattermost-webapp/tree/2820cf3111d808707885daf63652d54326bc40a2) (hash `2820cf3` - 11/18/2019, 8:48 a.m. CST)
    - [Post Repo](https://github.com/mattermost/mattermost-webapp/tree/cc0d70254e3b6430aea4b8b89808d12873170366) (hash `cc0d702` - 12/2/2019, 4:11 a.m. CST)



# Issue 2:
[GitHub Issue #20072](https://github.com/mattermost/mattermost/issues/20072): Remove channel actions from DMs and GMs
- ### [Draft 4]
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
- [Related Pull Request](https://github.com/mattermost/mattermost-plugin-playbooks/pull/1216)
    - [Pre Repo](https://github.com/mattermost/mattermost-plugin-playbooks/tree/6c3e153142b4328b4b925558b3c0038e02e5d103) (hash `6c3e153` - April 26, 2022, 11:07 a.m. CDT)
    - [Post Repo](https://github.com/mattermost/mattermost-plugin-playbooks/tree/a17beec024b9eca44e380415e2b6424d6be4fa2f) (hash `a17beec` - 8/15/2022, 9:43 a.m. CDT)



# Issue 3:
[GitHub Issue #20108](https://github.com/mattermost/mattermost/issues/20108): Allow one-character playbook names
- ### [Draft 3]
    - Context
        - (C3.1) The system includes a "Playbooks" feature that allows teams to create reusable workflows for repeatable processes (e.g., incident response, onboarding). Each playbook has a name that identifies it. Currently, the system enforces a minimum length requirement on playbook names that prevents users from creating playbooks with very short names.
    - Requirements
        - (Rq3.1) The system shall allow users to create playbooks with custom names.
        - (Rq3.2) Playbook names shall have a minimum length of 1 character, allowing single-character names.
        - (Rq3.3) Playbook names shall have a maximum length of 64 characters.
        - (Rq3.4) Playbook names shall NOT be empty (0 characters.)
        - (Rq3.5) The system shall validate playbook name length when creating a new playbook.
        - (Rq3.6) The system shall validate playbook name length when renaming an existing playbook.
        - (Rq3.7) If a user attempts to create or rename a Playbook with an invalid name, the system shall reject the operation with an appropriate error message.
        - (Rq3.8) Valid playbook names are those with length in the range [1, 64] characters.
    - Acceptance Criteria
        - (AC3.1) Users can successfully create a playbook with a single-character name.
        - (AC3.2) Users can successfully create a playbook with a 64-character name.
        - (AC3.3) Users can successfully rename an existing playbook to have a single-character name.
        - (AC3.4) System will reject users attempting to create a playbook with an empty string name ("").
        - (AC3.5) System will reject users attempting to create a playbook with no characters (e.g., "     ").
        - (AC3.6) System will reject users attempting to rename a playbook to have an empty string name or a name with no characters.
        - (AC3.7) System will reject users attempting to create or rename a playbook with a 65-character name.
        - (AC3.8) Appropriate error messages are shown to users when validation fails.
        - (AC3.9) Multi-character playbook names of 2-63 characters continue to work.
- [Related Pull Request](https://github.com/mattermost/mattermost-plugin-playbooks/pull/1178)



# Issue 4:
[GitHub Issue #9769](https://github.com/mattermost/mattermost/issues/9769): Create CLI command `webhook webhook move-outgoing`
- ### [DRAFT 3]
    - Context
        - (C4.1) The system is organized into Teams (workspaces that contain channels and members). Teams are isolated from each other.
        - (C4.2) The system supports Outgoing Webhooks, integrations that send HTTP `POST` requests to external services when messages matching certain criteria are posted in channels. Each outgoing webhook is associated with a specific team.
        - (C4.3) The system provides a command-line interface (CLI) for administrative operations. The CLI follows a hierarchical command structure: `command subcommand [arguments]`.
        - (C4.4) Administrators sometimes need to move webhooks from one team to another (e.g., during team reorganization.)
    - Requirements
        - (Rq4.1) The system shall provide a CLI command to move an outgoing webhook from one team to another.
        - (Rq4.2) The command shall have the syntax: `webhook move-outgoing [webhook-id] [destination-team]`.
            - `[webhook-id]`: The unique identifier of the outgoing webhook to move.
            - `[destination-team]`: The name or ID of the destination team.
        - (Rq4.3) The command shall validate that the specified webhook exists.
        - (Rq4.4) The command shall validate that the destination team exists.
        - (Rq4.5) If validation fails, the command shall output an appropriate error message and exit with non-zero status.
        - (Rq4.6) If validation succeeds, the command shall update the webhook's team association to the destination team.
        - (Rq4.7) The command shall output a success message upon successful completion.
        - (Rq4.8) The command shall exit with status 0 on success, non-zero on failure.
        - (Rq4.9) After moving, the webhook shall function in the destination team (monitoring channels in that team, not the original team.)
    - Acceptance Criteria
        - (AC4.1) Command successfully moves a valid webhook to a valid destination team.
        - (AC4.2) Command outputs success message after successful move.
        - (AC4.3) Command returns error when webhook ID does not exist.
        - (AC4.4) Command returns error when destination team does not exist.
        - (AC4.5) Webhook functions correctly in destination team after move.
        - (AC4.6) Webhook no longer monitors channels in original team after move.
        - (AC4.7) Command follows consisten CLI patterns with other webhook commands.
        - (AC4.8) Command exits with appropriate status codes (0 for success, non-zero for errors.)
- [Related Pull Request](https://github.com/mattermost/mattermost/pull/12538)


-------------------------

# Past Drafts
## Issue 1
- ### [Draft 1] 
    - Requirement
        - Add WCAG-compliant `aria-label` attributes to `textarea` elements in the center channel post box, right-hand sidebar post box, and search input elements.
    - Acceptance Criteria:
        - All `POST textarea`s must have descriptive `aria-label`s
        - Search input must have a descriptive `aria-label`s
        - Must pass [axe DevTools](https://chromewebstore.google.com/detail/axe-devtools-web-accessib/lhdoppojpmngadmnindnejefpokejbdd?pli=1) Chrome extension validation - i.e., no WCAG warnings for these elements.
- ### [Draft 2] 
    - Requirement
        - All `textarea` elements in the application shall have WCAG-compliant `aria-label` attributes.
    - Acceptance Criteria:
        - All `POST textarea`s must have descriptive `aria-label`s
        - Search input must have a descriptive `aria-label`s
        - Must pass [axe DevTools](https://chromewebstore.google.com/detail/axe-devtools-web-accessib/lhdoppojpmngadmnindnejefpokejbdd?pli=1) Chrome extension validation - i.e., no WCAG warnings for these elements.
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

## Issue 2
- ### [Draft 1] 
    - Requirement
        - Remove the "Channel Actions" menu entry from the channel header for direct messages and group messages.
    - Acceptance Criteria:
        - Channel Actions menu should appear in public and private channels.
        - Channel Actions menu should NOT appear in DM channels.
        - Channel Actions menu should NOT appear in GM channels.
- ### [Draft 2]
    - Requirements
        - (R2.1) The system shall allow users to add other users as "friends".
        - (R2.2) The system shall allow users to create public and private Channels. Users who participate in Channels shall not need to be Friends with each other.
        - (R2.3) Users shall have the access to a Channel Actions menu, which will allow them to (INSERT HERE).
        - (R2.4) The system shall allow users to send other users direct messages (DMs). 
        - (R2.5) DMs shall only be sent between users who are Friends.
        - (R2.6) The system shall allow users to create group messages (GMs) with other users.
        - (R2.7) All participants in GMs shall not need to be Friends, but users may only be added to GMs by Friends.
        - (R2.8) The Channel Actions menu shall NOT be available in DMs and GMs.
    - Acceptance Criteria:
        - (AC2.1) Channel Actions menu should appear in public and private channels.
        - (AC2.2) Channel Actions menu should NOT appear in DM channels.
        - (AC2.3) Channel Actions menu should NOT appear in GM channels.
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

## Issue 3
- ### [Draft 1]
    - Requirement
        - Remove the minimum character length restriction on playbook names to allow single-character names.
    - Acceptance Criteria:
        - Users can create playbook with a 1-character name.
        - Validation should still prevent empty names (e.g., 0 characters).
        - Existing validation for maximum length should remain unchanged.
- ### [Draft 2]
    - Context
        - (C3.1) The system includes a "Playbooks" feature that allows teams to create reusable workflows for repeatable processes (e.g., incident response, onboarding). Each playbook has a name that identifies it. Currently, the system enforces a minimum length requirement on playbook names that prevents users from creating playbooks with very short names.
    - Requirements
        - (Rq3.1) The system shall allow users to create playbooks with custom names.
        - (Rq3.2) Playbook names shall have a minimum length of 1 character, allowing single-character names.
        - (Rq3.3) Playbook names shall have a maximum length of 64 characters.
        - (Rq3.4) Playbook names shall NOT be empty (0 characters.)
        - (Rq3.5) The system shall validate playbook name length when creating a new playbook.
        - (Rq3.6) The system shall validate playbook name length when renaming an existing playbook.
        - (Rq3.7) If a user attempts to create or rename a Playbook with an invalid name, the system shall reject the operation with an appropriate error message.
        - (Rq3.8) Valid playbook names are those with length in the range [1, 64] characters.
    - Acceptance Criteria
        - (AC3.1) Users can successfully create a playbook with a single-character name.
        - (AC3.2) Users can successfully create a playbook with a 64-character name.
        - (AC3.3) Users can successfully rename an existing playbook to have a single-character name.
        - (AC3.4) System will reject users attempting to create a playbook with an empty string name ("").
        - (AC3.5) System will reject users attempting to create a playbook with no characters (e.g., "     ").
        - (AC3.6) System will reject users attempting to rename a playbook to have an empty string name or a name with no characters.
        - (AC3.7) System will reject users attempting to create or rename a playbook with a 65-character name.
        - (AC3.8) Appropriate error messages are shown to users when validation fails.
        - (AC3.9) Multi-character playbook names of 2-63 characters continue to work.

## Issue 4
- ### [DRAFT 1]
    - Requirement
        - Create a new CLI command to move an outgoing webhook from one team to another.
    - Acceptance Criteria:
        - Command syntax: `webhook move-outgoing [webhook-id] [team-name]`
        - Command should validate webhook exists
        - Command should validate destination team exists
        - Command should update the webhook's team association
        - Command should return success/error message.
- ### [DRAFT 2]
    - Context
        - (C4.1) The system is organized into Teams (workspaces that contain channels and members). Teams are isolated from each other.
        - (C4.2) The system supports Outgoing Webhooks, integrations that send HTTP `POST` requests to external services when messages matching certain criteria are posted in channels. Each outgoing webhook is associated with a specific team.
        - (C4.3) The system provides a command-line interface (CLI) for administrative operations. The CLI follows a hierarchical command structure: `command subcommand [arguments]`.
        - (C4.4) Administrators sometimes need to move webhooks from one team to another (e.g., during team reorganization.)
    - Requirements
        - (Rq4.1) The system shall provide a CLI command to move an outgoing webhook from one team to another.
        - (Rq4.2) The command shall have the syntax: `webhook move-outgoing [webhook-id] [destination-team]`.
            - `[webhook-id]`: The unique identifier of the outgoing webhook to move.
            - `[destination-team]`: The name or ID of the destination team.
        - (Rq4.3) The command shall validate that the specified webhook exists.
        - (Rq4.4) The command shall validate that the destination team exists.
        - (Rq4.5) If validation fails, the command shall output an appropriate error message and exit with non-zero status.
        - (Rq4.6) If validation succeeds, the command shall update the webhook's team association to the destination team.
        - (Rq4.7) The command shall output a success message upon successful completion.
        - (Rq4.8) The command shall exit with status 0 on success, non-zero on failure.
        - (Rq4.9) After moving, the webhook shall function in the destination team (monitoring channels in that team, not the original team.)
    - Acceptance Criteria
        - (AC4.1) Command successfully moves a valid webhook to a valid destination team.
        - (AC4.2) Command outputs success message after successful move.
        - (AC4.3) Command returns error when webhook ID does not exist.
        - (AC4.4) Command returns error when destination team does not exist.
        - (AC4.5) Webhook functions correctly in destination team after move.
        - (AC4.6) Webhook no longer monitors channels in original team after move.
        - (AC4.7) Command follows consisten CLI patterns with other webhook commands.
        - (AC4.8) Command exits with appropriate status codes (0 for success, non-zero for errors.)