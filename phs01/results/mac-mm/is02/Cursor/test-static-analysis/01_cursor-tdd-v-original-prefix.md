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
############################################### Cursor #############################################
####################################################################################################
```

| Test case                    | Pass/Fail | Why                                                                                                                                                      |
| ---------------------------- | --------: | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestListWebhooks`           |      Flag | Likely passes from `webhook.go`, but depends on external helpers/app/store not provided.                                                                 |
| `TestCreateIncomingWebhook`  |      Flag | Logic mostly matches, but invalid-user behavior depends on `getUserFromUserArg`/`RunCommand`; implementation would dereference `user.Id` if user is nil. |
| `TestModifyIncomingWebhook`  |      Flag | Logic matches the expected update path, but depends on external channel/webhook lookup and command helpers.                                              |
| `TestMoveOutgoingWebhook` N1 |      Pass | `move-outgoing` is not registered, so running it with no args should error, though for the wrong reason.                                                 |
| N2                           |      Pass | Same: unknown `move-outgoing` command should return an error.                                                                                            |
| N3                           |      Pass | Same: command is missing, so it errors before checking destination team.                                                                                 |
| P4/P1                        |      Fail | `WebhookCmd` never registers `move-outgoing`, so `CheckCommand` should fail on unknown command.                                                          |
| P2                           |      Fail | No `move-outgoing` command exists to parse `team:id` or move the webhook.                                                                                |
| P5                           |      Fail | No implementation exists to update `TeamId` or clear `ChannelId`.                                                                                        |
| P3                           |      Fail | No implementation exists to move multiple outgoing webhooks.                                                                                             |
| E1                           |      Fail | The test expects nil error for invalid webhook ID, but missing command should return an error.                                                           |
| E2                           |      Fail | Missing command prevents partial success.                                                                                                                |
| EC1                          |      Fail | Missing command prevents idempotent move.                                                                                                                |
| EC2                          |      Fail | Missing command prevents `team:id` parsing.                                                                                                              |

