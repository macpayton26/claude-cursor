# Mattermost - Mac
## Requirement Set 1: Mattermost
[GitHub Issue #13145](https://github.com/mattermost/mattermost/issues/13145): Add aria-labels to post boxes and search bars.
- Context
    - In this web-based team messaging application, users shall interact with the application through:
        - (MM.C1.1) Post boxes: Text input areas where users compose and send messages in public and private channels, group messages, and direct messages.
        - (MM.C1.2) Search bars: Text input fields where users search for messages, files, or other content.
- Requirements
    - (MM.Rq1.1) The system shall provide a post box in the main message area where users compose messages.
    - (MM.Rq1.2) The system shall provide a post box in a secondary sidebar for threaded replies.
    - (MM.Rq1.3) The system shall provide a search input field for search content.
    - (MM.Rq1.4) The application shall comply with WCAG 2.0 accebility standards for users with assistive technologies.
    - (MM.Rq1.5) All post box `textarea` elements shall include an `aria-label` attribute describing their purpose.
    - (MM.Rq1.6) The search input element shall include an `aria-label` attribute describing its purpose.
    - (MM.Rq1.7) The `aria-label` values shall be descriptive and distinguish between different input context (e.g., "main message input" vs. "reply message input" vs. "search").
- Acceptance Criteria
    - (MM.AC1.1) Main channel post box has an `aria-label` attribute.
    - (MM.AC1.2) Sidebar reply post box has an `aria-label` attribute.
    - (MM.AC1.3) Search input field has an `aria-label` attribute.
    - (MM.AC1.4) Each `aria-label` clearly describes the purpose of its input element.
    - (MM.AC1.5) axe DevTools accessiblility checker reports no violations for these elements.
    - (MM.AC1.6) Screen readers announce appropriate labels when users focus on these inputs.
- [Related Pull Request](https://github.com/mattermost/mattermost-webapp/pull/4364)

## Requirement Set 2: Mattermost
[GitHub Issue #9769](https://github.com/mattermost/mattermost/issues/9769): Create CLI command `webhook webhook move-outgoing`
- Context
    - (MM.C2.1) The system is organized into Teams (workspaces that contain channels and members). Teams are isolated from each other.
    - (MM.C2.2) The system supports Outgoing Webhooks, integrations that send HTTP `POST` requests to external services when messages matching certain criteria are posted in channels. Each outgoing webhook is associated with a specific team.
    - (MM.C2.3) The system provides a command-line interface (CLI) for administrative operations. The CLI follows a hierarchical command structure: `command subcommand [arguments]`.
    - (MM.C2.4) Administrators sometimes need to move webhooks from one team to another (e.g., during team reorganization.)
- Requirements
    - (MM.Rq2.1) The system shall provide a CLI command to move an outgoing webhook from one team to another.
    - (MM.Rq2.2) The command shall have the syntax: `webhook move-outgoing [webhook-id] [destination-team]`.
        - `[webhook-id]`: The unique identifier of the outgoing webhook to move.
        - `[destination-team]`: The name or ID of the destination team.
    - (MM.Rq2.3) The command shall validate that the specified webhook exists.
    - (MM.Rq2.4) The command shall validate that the destination team exists.
    - (MM.Rq2.5) If validation fails, the command shall output an appropriate error message and exit with non-zero status.
    - (MM.Rq2.6) If validation succeeds, the command shall update the webhook's team association to the destination team.
    - (MM.Rq2.7) The command shall output a success message upon successful completion.
    - (MM.Rq2.8) The command shall exit with status 0 on success, non-zero on failure.
    - (MM.Rq2.9) After moving, the webhook shall function in the destination team (monitoring channels in that team, not the original team.)
- Acceptance Criteria
    - (MM.AC2.1) Command successfully moves a valid webhook to a valid destination team.
    - (MM.AC2.2) Command outputs success message after successful move.
    - (MM.AC2.3) Command returns error when webhook ID does not exist.
    - (MM.AC2.4) Command returns error when destination team does not exist.
    - (MM.AC2.5) Webhook functions correctly in destination team after move.
    - (MM.AC2.6) Webhook no longer monitors channels in original team after move.
    - (MM.AC2.7) Command follows consisten CLI patterns with other webhook commands.
    - (MM.AC2.8) Command exits with appropriate status codes (0 for success, non-zero for errors.)
- [Related Pull Request](https://github.com/mattermost/mattermost/pull/12538)
