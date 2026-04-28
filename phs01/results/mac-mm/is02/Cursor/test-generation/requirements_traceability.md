# Requirements Traceability Matrix

## Issue: Create CLI command `webhook move-outgoing`

> "Allow moving webhooks from one team to another."
> Example: `webhook webhook move-outgoing newteam oldteam:w16zb5tu3n1zkqo18goqry1je`

---

## Requirements Extracted from Issue

| Req ID | Requirement Description |
|--------|------------------------|
| R1 | A new `move-outgoing` subcommand must exist under the `webhook` command |
| R2 | The command accepts a destination team as the first positional argument (name or ID) |
| R3 | The command accepts one or more webhook identifiers as subsequent positional arguments |
| R4 | A webhook identifier may be prefixed with `<teamName>:` (e.g. `oldteam:webhookID`) |
| R5 | The specified outgoing webhooks are reassigned to the destination team |
| R6 | The command must fail if the destination team does not exist |
| R7 | The command must fail if no webhook IDs are supplied |
| R8 | A missing individual webhook should not abort the whole batch (logged, exit 0) |
| R9 | When a channel-bound webhook is moved, its ChannelId must be cleared (the channel belongs to the source team) |

---

## Test ↔ Requirement Mapping

| Test ID | Test Name (function / scenario) | Requirements Covered |
|---------|---------------------------------|----------------------|
| N1 | No arguments → `require.Error` | R1, R2, R7 |
| N2 | Only team arg, no webhooks → `require.Error` | R2, R7 |
| N3 | Non-existent destination team → `require.Error` | R6 |
| P1 | Move trigger-word webhook by plain ID → `CheckCommand` + assert TeamId | R1, R2, R3, R5 |
| P2 | Move back using `oldteam:hookID` format → `CheckCommand` + assert TeamId | R4, R5 |
| P3 | Move multiple webhooks in one call → `CheckCommand` + assert both TeamIds | R3, R5 |
| P4 | Trigger-word webhook ChannelId stays empty after move | R9 (ChannelId was already empty — confirmed no regression) |
| P5 | Channel-bound webhook ChannelId is cleared on move → assert ChannelId == `""` | R9 |
| E1 | Non-existent webhook ID → `require.Nil` (exit 0, error printed) | R8 |
| E2 | Mixed valid/invalid IDs → `require.Nil`, valid hook moved | R3, R5, R8 |
| EC1 | Idempotent move (webhook already in target team) → `CheckCommand` succeeds | R5 |
| EC2 | `team:id` format with first-colon split → `CheckCommand` + assert TeamId | R4, R5 |

---

## Coverage Analysis

| Req ID | Covered By Tests | Status |
|--------|-----------------|--------|
| R1 | All tests (command must exist for any to run) | ✅ |
| R2 | N1, N2, N3, P1–P5, E1, E2, EC1, EC2 | ✅ |
| R3 | P1, P2, P3, P4, P5, E1, E2, EC1, EC2 | ✅ |
| R4 | P2, EC2 | ✅ |
| R5 | P1, P2, P3, P4, P5, E2, EC1, EC2 | ✅ |
| R6 | N3 | ✅ |
| R7 | N1, N2 | ✅ |
| R8 | E1, E2 | ✅ |
| R9 | P4, P5 | ✅ |

All 9 requirements have corresponding test coverage.

---

## Positive / Negative Balance

| Category | Count | Percentage |
|----------|-------|------------|
| Positive (P1–P5, EC1, EC2) | 7 | 58 % |
| Negative / error (N1–N3, E1–E2) | 5 | 42 % |
| **Total** | **12** | **100 %** |

Negative tests represent **42 %**, satisfying the ≥ 40 % requirement.

---

## Implementation Notes for the Developer

These tests guide the following design decisions:

1. **Command registration** – Add `WebhookMoveOutgoingCmd` to `WebhookCmd.AddCommand()`
   in `cmd/mattermost/commands/webhook.go` and wire `RunE: moveOutgoingWebhookCmdF`.

2. **Argument validation** – Return an error when `len(args) < 2`.

3. **Team lookup** – Use the existing `getTeamFromTeamArg(app, args[0])` helper;
   return an error if the result is `nil`.

4. **Webhook ID parsing** – For each `args[1:]`, split on the first `":"` and use
   the right-hand side as the ID (or the whole string if no colon is present).

5. **Webhook retrieval** – Call `app.GetOutgoingWebhook(webhookId)`; on failure,
   call `CommandPrintErrorln(...)` and `continue` (do not return an error).

6. **TeamId update** – Set `hook.TeamId = newTeam.Id` then call
   `app.Srv.Store.Webhook().UpdateOutgoing(hook)` directly.
   `App.UpdateOutgoingWebhook` cannot be used because it explicitly preserves the
   old `TeamId`.

7. **ChannelId handling** – If `hook.ChannelId != ""`, set `hook.ChannelId = ""`
   before saving, since the channel belongs to the source team.
