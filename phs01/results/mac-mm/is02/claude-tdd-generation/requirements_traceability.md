# Requirements Traceability Matrix — `webhook move-outgoing`

## Issue Requirements

| # | Requirement | Source |
|---|-------------|--------|
| R1 | A `move-outgoing` subcommand must exist under the `webhook` command | Issue title & example |
| R2 | First positional arg is the destination team (name or ID) | Issue example: `newteam` |
| R3 | Remaining positional args are outgoing webhook identifiers | Issue example: `oldteam:w16zb5tu3n1zkqo18goqry1je` |
| R4 | Webhook identifiers may use `[team]:[webhookID]` format | Issue example |
| R5 | The webhook's `TeamId` is updated to the destination team's ID | Issue intent: "moving webhooks" |
| R6 | Missing destination team argument causes a command error | Implicit: required arg |
| R7 | Missing webhook argument(s) causes a command error | Implicit: at least one webhook needed |
| R8 | Non-existent destination team causes a command error | Defensive / consistent with channel move |
| R9 | Non-existent webhook ID is logged but does not abort remaining webhooks | Consistent with `channel move` pattern |
| R10 | Multiple webhooks can be moved in one invocation | Follows batch pattern of other commands |

---

## Test-to-Requirement Mapping

| Test Function | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 | R9 | R10 |
|---|---|---|---|---|---|---|---|---|---|---|
| `TestMoveOutgoingWebhook_MissingAllArgs` | ✓ | | | | | ✓ | ✓ | | | |
| `TestMoveOutgoingWebhook_MissingWebhookArgs` | ✓ | ✓ | | | | | ✓ | | | |
| `TestMoveOutgoingWebhook_InvalidDestinationTeam` | ✓ | ✓ | ✓ | | | | | ✓ | | |
| `TestMoveOutgoingWebhook_InvalidWebhookID` | ✓ | ✓ | ✓ | | | | | | ✓ | |
| `TestMoveOutgoingWebhook_Success` | ✓ | ✓ | ✓ | | ✓ | | | | | |
| `TestMoveOutgoingWebhook_TeamColonIDFormat` | ✓ | ✓ | ✓ | ✓ | ✓ | | | | | |
| `TestMoveOutgoingWebhook_MultipleWebhooks` | ✓ | ✓ | ✓ | | ✓ | | | | | ✓ |
| `TestMoveOutgoingWebhook_AlreadyInDestinationTeam` | ✓ | ✓ | ✓ | | ✓ | | | | | |

### Coverage summary

| Requirement | Covered by | Status |
|---|---|---|
| R1 — command exists | All tests (would fail with "unknown command" otherwise) | ✅ |
| R2 — first arg is dest team | All multi-arg tests | ✅ |
| R3 — remaining args are webhook IDs | Success, Multi, ColonFormat, InvalidID | ✅ |
| R4 — `team:webhookID` format supported | `TestMoveOutgoingWebhook_TeamColonIDFormat` | ✅ |
| R5 — TeamId updated in DB | Success, ColonFormat, MultipleWebhooks, SameTeam | ✅ |
| R6 — 0-arg error | `TestMoveOutgoingWebhook_MissingAllArgs` | ✅ |
| R7 — team-only error | `TestMoveOutgoingWebhook_MissingWebhookArgs` | ✅ |
| R8 — bad team error | `TestMoveOutgoingWebhook_InvalidDestinationTeam` | ✅ |
| R9 — bad webhook ID logged, not propagated | `TestMoveOutgoingWebhook_InvalidWebhookID` | ✅ |
| R10 — batch move | `TestMoveOutgoingWebhook_MultipleWebhooks` | ✅ |

All 10 requirements are covered by at least one test.

---

## Positive / Negative Balance

| Category | Tests | % |
|---|---|---|
| Positive (valid inputs, verify DB state) | `Success`, `TeamColonIDFormat`, `MultipleWebhooks`, `AlreadyInDestinationTeam` | 50 % |
| Negative (invalid inputs / error paths) | `MissingAllArgs`, `MissingWebhookArgs`, `InvalidDestinationTeam`, `InvalidWebhookID` | 50 % |

Negative tests are 50 % of the total, which exceeds the 40 % minimum.

---

## Notes for Implementors

### New Cobra command

```go
var WebhookMoveOutgoingCmd = &cobra.Command{
    Use:   "move-outgoing [newteam] [webhooks]",
    Short: "Move outgoing webhooks to the specified team",
    Long:  "Move outgoing webhooks to the specified team.\nWebhooks can be specified by [team]:[webhookID] or by webhookID directly.",
    Example: "  webhook move-outgoing newteam oldteam:w16zb5tu3n1zkqo18goqry1je",
    RunE:  moveOutgoingWebhookCmdF,
}
```

### Argument parsing helper (to add to webhook.go or webhookargs.go)

```go
// parseWebhookArg splits an optional "team:webhookID" string.
// If no colon is present, the whole string is the webhook ID.
func parseWebhookArg(webhookArg string) (teamPart, webhookID string) {
    parts := strings.SplitN(webhookArg, ":", 2)
    if len(parts) == 1 {
        return "", parts[0]
    }
    return parts[0], parts[1]
}

func getOutgoingWebhookFromWebhookArg(a *app.App, webhookArg string) *model.OutgoingWebhook {
    _, webhookID := parseWebhookArg(webhookArg)
    if webhookID == "" {
        return nil
    }
    hook, err := a.GetOutgoingWebhook(webhookID)
    if err != nil {
        return nil
    }
    return hook
}
```

### Core function skeleton

```go
func moveOutgoingWebhookCmdF(command *cobra.Command, args []string) error {
    a, err := InitDBCommandContextCobra(command)
    if err != nil {
        return err
    }
    defer a.Shutdown()

    if len(args) < 2 {
        return errors.New("Enter the destination team and at least one outgoing webhook to move.")
    }

    team := getTeamFromTeamArg(a, args[0])
    if team == nil {
        return errors.New("Unable to find destination team '" + args[0] + "'")
    }

    for i, webhookArg := range args[1:] {
        webhook := getOutgoingWebhookFromWebhookArg(a, webhookArg)
        if webhook == nil {
            CommandPrintErrorln("Unable to find outgoing webhook '" + args[i+1] + "'")
            continue
        }
        updatedWebhook := webhook
        updatedWebhook.TeamId = team.Id
        if _, err := a.UpdateOutgoingWebhook(webhook, updatedWebhook); err != nil {
            CommandPrintErrorln("Unable to move outgoing webhook '" + webhook.Id + "': " + err.Error())
            continue
        }
        CommandPrettyPrintln("Moved outgoing webhook '" + webhook.Id + "' to team '" + team.Name + "' (" + team.Id + ").")
    }

    return nil
}
```

Register in `init()`:

```go
WebhookCmd.AddCommand(
    WebhookListCmd,
    WebhookCreateIncomingCmd,
    WebhookModifyIncomingCmd,
    WebhookMoveOutgoingCmd,   // new
)
```
