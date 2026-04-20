# Test Plan: `webhook move-outgoing` Command

## Overview

This document describes the testing strategy for the `webhook move-outgoing` subcommand,
which allows moving outgoing webhooks from one team to another via the Mattermost CLI.

### Command Specification

```
webhook move-outgoing [newteam] [webhooks...]
```

**Example:**
```
webhook move-outgoing newteam oldteam:w16zb5tu3n1zkqo18goqry1je
```

- `newteam` — destination team name or ID
- `webhooks...` — one or more outgoing webhook identifiers, optionally prefixed as
  `[team]:[webhookID]` (the team prefix is ignored; the webhook ID portion is used for lookup)

---

## Behavior Being Specified

1. **Argument validation** — The command requires at least two positional arguments: a
   destination team and one or more webhook identifiers. Fewer arguments must produce an error.

2. **Destination team resolution** — The first argument is resolved to a `model.Team`. If the
   team does not exist the command must return a non-nil error.

3. **Webhook resolution** — Each remaining argument is parsed as `[team:]webhookID`. The webhook
   ID part is looked up via `app.GetOutgoingWebhook(id)`. If a webhook cannot be found, an error
   message is printed to stderr but the command continues processing remaining webhooks (consistent
   with `channel move` behaviour).

4. **Team ID update** — For every successfully resolved webhook the `TeamId` field is updated to
   the destination team's ID and persisted via `app.UpdateOutgoingWebhook`.

5. **Success output** — After a successful move the command prints a confirmation message
   containing the webhook ID and destination team name/ID.

---

## Testing Strategy

- **Framework:** Go standard `testing` package + `github.com/stretchr/testify/require`
- **Test helpers:** `CheckCommand` (expects success), `RunCommand` (returns error)
- **Fixtures:** created via `api4.Setup().InitBasic().InitSystemAdmin()` + API client calls
- **Verification:** database state read back via `th.App.GetOutgoingWebhook(id)` and checking
  `TeamId` field.

All tests live in `commands/webhook_test.go` following the existing convention for the file.

### Test categories

| Category   | Count | Notes |
|------------|-------|-------|
| Positive   |   3   | Valid move, multiple webhooks, team:id arg format |
| Negative   |   4   | 0 args, 1 arg, bad team, bad webhook ID |
| Edge case  |   1   | Webhook already in destination team |

**Negative tests represent 44 % of the total (≥ 40 % requirement met).**

---

## Prerequisites / Config

All `TestMoveOutgoingWebhook*` tests must set:

```go
th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableOutgoingWebhooks = true })
```

Permission to manage webhooks is granted to `TEAM_ADMIN_ROLE_ID` and removed from
`TEAM_USER_ROLE_ID` so that `th.SystemAdminClient` can create webhooks in the setup phase.
