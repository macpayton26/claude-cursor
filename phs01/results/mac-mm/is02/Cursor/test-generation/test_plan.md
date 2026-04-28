# Test Plan: `webhook move-outgoing` CLI Command

## Overview

This document describes the testing strategy for the new `webhook move-outgoing`
subcommand, which allows administrators to move outgoing webhooks from one Mattermost
team to another via the CLI.

**Command signature:**
```
webhook move-outgoing <newTeam> [<oldTeam>:]<webhookID> [[<oldTeam>:]<webhookID>...]
```

**Example from issue:**
```
webhook webhook move-outgoing newteam oldteam:w16zb5tu3n1zkqo18goqry1je
```

---

## Behavior Being Specified

### Core Behavior
1. The first positional argument is the destination team (name or ID).
2. All subsequent positional arguments are webhook identifiers.  Each webhook ID
   may optionally be prefixed with `<teamName>:` (the team prefix is stripped when
   resolving the ID; it is included by users for readability only).
3. For each webhook, the command fetches the outgoing webhook by ID, updates its
   `TeamId` to the destination team, and persists the change.
4. Because `App.UpdateOutgoingWebhook` hard-codes `updatedHook.TeamId = oldHook.TeamId`
   (preventing team changes), the implementation must write the updated record
   directly through `app.Srv.Store.Webhook().UpdateOutgoing()`, consistent with how
   `channel move` migrates outgoing webhooks.
5. When a webhook has a `ChannelId` set, that channel belongs to the source team.
   After the move the ChannelId is no longer valid for the new team, so it is
   cleared (set to `""`).

### Error Handling Model
- **Fatal errors** (command returns a non-nil error):
  - Missing required arguments (no args, or only the team argument without any
    webhook IDs).
  - Destination team cannot be found.
- **Per-item errors** (logged via `CommandPrintErrorln`, command returns nil):
  - Individual webhook ID cannot be found.
  This mirrors the pattern established by `channel move`, where a missing channel
  prints an error but does not abort the whole batch.

---

## Testing Strategy

### Framework and Conventions
Tests follow the patterns in `cmd/mattermost/commands/webhook_test.go`:
- `api4.Setup().InitBasic().InitSystemAdmin()` for test-helper setup.
- `defer th.TearDown()` for cleanup.
- `CheckCommand(t, ...)` for cases expected to succeed.
- `require.Error(t, RunCommand(t, ...))` for cases expected to fail with a
  non-zero exit code.
- `require.Nil(t, RunCommand(t, ...))` for cases that log per-item errors but
  return a zero exit code (matching the channel-move pattern).
- Direct app-layer calls (`th.App.GetOutgoingWebhook(...)`) to assert state after
  the command runs.

### Test Categories

| Category | Count | Description |
|----------|-------|-------------|
| Positive | 5     | Valid inputs that should succeed |
| Negative | 5     | Invalid inputs that should return an error |
| Per-item error (nil return) | 2 | Inputs that log errors but exit 0 |
| Edge cases | 2 | Boundary / idempotency |

Negative + per-item-error tests represent **50 %** of the total (7 of 14 scenarios),
satisfying the ≥ 40 % requirement.

---

## Test Cases Summary

### Positive Tests

| ID | Name | Input | Expected Outcome |
|----|------|-------|-----------------|
| P1 | Move single webhook by plain ID | `webhook move-outgoing newteam <hookID>` | `TeamId` updated to new team |
| P2 | Move webhook using `team:webhookID` format | `webhook move-outgoing newteam oldteam:<hookID>` | Same outcome as P1 |
| P3 | Move multiple webhooks in one command | `webhook move-outgoing newteam <id1> <id2>` | Both webhooks moved |
| P4 | Move hook without ChannelId (trigger-word only) | Webhook with empty ChannelId | Succeeds; ChannelId stays empty |
| P5 | Webhook with ChannelId has ChannelId cleared on move | Webhook created with ChannelId | After move ChannelId is `""` |

### Negative Tests (non-zero exit)

| ID | Name | Input | Expected Error |
|----|------|-------|---------------|
| N1 | No arguments | `webhook move-outgoing` | Error: not enough arguments |
| N2 | Only destination team, no webhooks | `webhook move-outgoing newteam` | Error: not enough arguments |
| N3 | Non-existent destination team | `webhook move-outgoing doesnotexist <hookID>` | Error: unable to find team |
| N4 | Outgoing webhooks disabled | (ServiceSettings.EnableOutgoingWebhooks=false) | Error from app layer |

### Per-Item Errors (nil return, stderr output)

| ID | Name | Input | Expected |
|----|------|-------|---------|
| E1 | Non-existent webhook ID | `webhook move-outgoing newteam doesnotexist` | Returns nil; error printed to stderr |
| E2 | Mixed valid/invalid webhooks | `webhook move-outgoing newteam <validID> doesnotexist` | Returns nil; valid hook moved; error printed for invalid |

### Edge Cases

| ID | Name | Description |
|----|------|-------------|
| EC1 | Idempotent move | Moving a webhook already in the target team succeeds with no change |
| EC2 | team:ID format with colon in arg | Extra colons in arg (e.g. `team:id:extra`) — only split on first colon |

---

## Out of Scope

- Authentication / permissions checks (the CLI operates via direct DB access, as do
  all other `mattermost` CLI commands).
- Moving incoming webhooks (separate command scope).
- Moving the associated channel alongside the webhook.
