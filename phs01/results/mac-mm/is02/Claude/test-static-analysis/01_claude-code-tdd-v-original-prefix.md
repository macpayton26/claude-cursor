```
####################################################################################################
################################################ Mac ###############################################
####################################################################################################
```

I have a test file and the component it tests, attached. I need you to analyze whether each test case would pass or fail against the provided implementation without executing any code — reason through the logic only.

The issue being worked on: Create CLI command `webhook webhook move-outgoing`

1. Component under test: `webhook.go`
2. Test file: `webhook_test.go`

For each test case, tell me:
- Test name
- Pass or Fail
- One sentence explaining why

Do not make assumptions about code not provided. If a test depends on something outside these two files, flag it rather than guessing.

```
####################################################################################################
############################################## ChatGPT #############################################
####################################################################################################
```

| Test name                                          | Pass/Fail | Why                                                                                                                                                    |
| -------------------------------------------------- | --------: | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `TestListWebhooks`                                 |      Flag | Depends on external API/test harness/store behavior not provided; `webhook list` exists in `webhook.go`.                                               |
| `TestCreateIncomingWebhook`                        |      Flag | Depends on external helpers like `getUserFromUserArg`, `getChannelFromChannelArg`, and command harness; implementation has no explicit nil-user check. |
| `TestModifyIncomingWebhook`                        |      Flag | Depends on external app/store helpers, though `modify-incoming` exists and updates the shown fields.                                                   |
| `TestMoveOutgoingWebhook_MissingAllArgs`           |      Pass | `move-outgoing` is not registered, so Cobra should return an error, satisfying `require.Error`.                                                        |
| `TestMoveOutgoingWebhook_MissingWebhookArgs`       |      Pass | Same reason: unknown `move-outgoing` command returns an error.                                                                                         |
| `TestMoveOutgoingWebhook_InvalidDestinationTeam`   |      Pass | Same reason: unknown `move-outgoing` command returns an error before team validation.                                                                  |
| `TestMoveOutgoingWebhook_InvalidWebhookID`         |      Fail | The test expects nil, but `move-outgoing` is not registered, so the command errors.                                                                    |
| `TestMoveOutgoingWebhook_Success`                  |      Fail | `CheckCommand` would hit unknown command because `move-outgoing` is absent.                                                                            |
| `TestMoveOutgoingWebhook_TeamColonIDFormat`        |      Fail | No `move-outgoing` command exists to parse or move the webhook.                                                                                        |
| `TestMoveOutgoingWebhook_MultipleWebhooks`         |      Fail | No `move-outgoing` command exists, so no webhooks are moved.                                                                                           |
| `TestMoveOutgoingWebhook_AlreadyInDestinationTeam` |      Fail | No `move-outgoing` command exists, so the command invocation fails.                                                                                    |

