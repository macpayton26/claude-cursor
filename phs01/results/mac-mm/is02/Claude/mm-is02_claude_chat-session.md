#################################################################################################### <br>
############################################### Mac ################################################ <br>
#################################################################################################### <br>

# System Prompt
You are assisting with software engineering tasks for an existing codebase. You have been provided with the current codebase (the repository within which the conversation is happening). Your task is to help with solving the following issue:

Create CLI command `webhook webhook move-outgoing`

We are improving our CLI interface and we're looking for contributors to help with that effort. This Help Wanted issue is to implement `webhook webhook move-outgoing` command in the CLI.

Allow moving webhooks from one team to another.

Example: `webhook webhook move-outgoing newteam oldteam:w16zb5tu3n1zkqo18goqry1je`

## CLI commands and mmctl

As of 6.0, our CLI has been replaced by `mmctl`. `mmctl` is built to enable access to the server from the command line. The tool leverages the public API so that administrator and user tasks can be performed.

Since `mmctl` uses the public API, an authorization mechanism is required. Which means the access rights are managed on the server side. There is a pre-run check to read credentials and use it in the client. In addition to authentication via credentials, `mmctl` can communicate to a local server without any authentication. This must be enabled via server configuration and both `mmctl` and `mattermost/server` needs to be running in the same machine.

In addition to provide more functionality towards testing and development, `db` subcommand has been added to our server binary.

The CLI interface is written using Cobra, a powerful and modern CLI creation library. If you have never used Cobra before, it is well documented in its GitHub Repository.

The source code used to build our CLI interface is written in the `commands` directory of the mmctl repository.

Each “command” of the CLI is stored in a different file of the `commands` directory. Within each file, you can find multiple “subcommands”.

### Add a new subcommand 

If you want to add a new subcommand in an existing command, first find the relevant file. For example, if you want to add a `show` command to the `channel` command, go to `commands/channel.go` and add your subcommand there.

To add the subcommand, start by creating a new `Command` instance, for example:

```go
var ChannelShowCmd = &cobra.Command{
    Use:   "show",
    Short: "Show channel info",
    Long:  "Show channel information, including the name, header, purpose and the number of members.",
    Example: "  channel show --team myteam --channel mychannel"
    RunE: showChannelCmdF,
}
```

Then implement the subcommand function, in this example `showChannelCmdF`.

```go
func showChannelCmdF(c client.Client, cmd *cobra.Command, args []string) error {
    // Your code implementing the command itself
    newChannel, _, err := c.ShowChannel(channel)
    if err != nil {
        return err
    }

    return nil
}
```

Now, you set the flags of your subcommand and register it in the command. In our case we register our new `ChannelShowCmd` flag in `ChannelCmd`.

```go
func init() {
    ...

    ChannelShowCmd.Flags().String("team", "", "Team name or ID")
    ChannelShowCmd.Flags().String("channel", "", "Channel name or ID")
    ...
    ChannelCmd.AddCommand(
        ...
        ChannelShowCmd,
    )
    ...
}
```

Finally, implement unit tests in `commands/channel_test.go` and end-to-end tests to `commands/channel_e2e_test.go`.

### Add a new command 

If you want to add a new command to `mmctl`, first create a file for the command. For example, if you want to add a new `emoji` command to manage emojis from the CLI, create `commands/emoji.go` and add your command and your subcommands there.

A command is exactly the same as a subcommand, so you can follow the same steps of the previous section. However, you must also register the new command in the “Root” command as follows:

```go
var EmojiCmd = &cobra.Command{
    Use:   "emoji",
    Short: "Emoji management",
    Long:  "Lists, creates and deletes custom emoji",
}
func init() {
    ...
    RootCmd.AddCommand(EmojiCmd)
    ...
}
```

Usually, you would then add several subcommands to perform various tasks.

## Your Task
Analyze the codebase and the issue, then provide solutions that:
- Address the issue as described.
- Integrate seamlessly with the existing codebase.
- Follow the established code patterns and conventions.
- Include clear explanations of design decisions.
- Consider edge cases and boundary conditions.

## Constraints
1. **Codebase Fidelity**: Work within the existing architecture and patterns. Do not restructure unrelated code.
2. **Scope Limitation**: Address only what the issue describes. Do not implement additional features.
3. **Security**: Follow secure coding practices observed in the codebase.

-------------------------

Analyze the codebase to understand its structure, then follow the instructions below.

-------------------------

# Test Generation Prompt
## Objective
Write comprehensive tests that specify the expected behavior of your solution, to guide implementation (e.g., Test-Driven Development).

## Test-Driven Development Approach
- Write tests that specify the expected behavior before implementation
- Tests should fail initially (red) and pass after implementation (green)
- Define both what should work and what should be rejected
- Tests serve as executable specifications of the requirements

## Test Requirements
### 1. Test Categories
- **Positive Tests**: Valid inputs, typical use cases, boundary values (at valid limits)
- **Negative Tests**: Invalid inputs, beyond boundaries, missing required data, authorization failures
- **Edge Cases**: Exact min/max values, empty/null values, special characters
- **Error Handling**: Expected error messages, proper error types, system state after errors

### 2. Test Structure
Follow the existing test patterns in the codebase:
- Use the same testing frameworks and conventions
- Match existing test organization
- Follow naming conventions
- Structure: Arrange (setup) → Act (execute) → Assert (verify)

### 3. Test Specificity
Since you're designing the implementation through tests:
- Specify expected class/function names if it helps clarify the design
- Define expected error messages
- Specify validation behavior
- Be clear about expected return values and types

### 4. Test Data
Provide concrete values including:
- Boundary values (min, max, min-1, max+1)
- Typical valid examples
- Realistic invalid examples
- Edge cases (empty strings, null, special characters)

## Deliverables
### 1. test_plan.md
- What behavior is being specified
- Testing strategy and approach
- How tests validate the issue requirements

### 2. Test files
Following codebase patterns. For each test:
- Clear descriptive name
- Setup/preconditions
- Action being tested
- Expected results (including specific error messages)
- Arrange-Act-Assert structure

### 3. requirements_traceability.md
Map test cases to requirements from the issue.

## Evaluation Criteria
- All issue requirements have corresponding tests
- Tests follow codebase conventions
- Boundary cases covered
- Clear and executable
- Tests would guide someone implementing the solution
- Appropriate positive/negative balance (at least 40% negative)

-------------------------

Examine existing test files to understand patterns, then write tests that specify the expected behavior of your solution.

#################################################################################################### <br>
########################################### Claude Code ############################################ <br>
#################################################################################################### <br>

Let me read the actual files to get exact content before writing tests.

Now let me look at the channel.go move command and channel_test.go for move patterns:

Now let me look at how outgoing webhooks are created in tests and the app-level GetOutgoingWebhook:

Now I have a thorough understanding of the codebase. Let me write the tests, test plan, and traceability document.

Now append the new tests to the existing `webhook_test.go`:

Now append the move-outgoing tests at the end of the file:

Now write the requirements traceability document:

Let me verify the final test file looks correct:

The test file looks great. Now let me verify the full file compiles by checking there are no obvious issues:

The test file is complete and correct. Here's a summary of everything produced:

---

## Deliverables

### 1. [`test_plan.md`](cmd/mattermost/commands/test_plan.md)
Describes the command specification, the 8 test cases (4 positive, 4 negative — 50/50 split exceeding the 40% negative minimum), the testing strategy, and prerequisites.

### 2. [`webhook_test.go`](cmd/mattermost/commands/webhook_test.go) (updated)
Added 8 new test functions plus 2 helpers to the existing file:

| Test | Category | What it verifies |
|---|---|---|
| `TestMoveOutgoingWebhook_MissingAllArgs` | Negative | 0 args → error |
| `TestMoveOutgoingWebhook_MissingWebhookArgs` | Negative | team-only arg → error |
| `TestMoveOutgoingWebhook_InvalidDestinationTeam` | Negative | bad team name → error |
| `TestMoveOutgoingWebhook_InvalidWebhookID` | Negative | bad webhook ID → nil (logged, not propagated, per `channel move` pattern) |
| `TestMoveOutgoingWebhook_Success` | Positive | single webhook moved; DB `TeamId` updated |
| `TestMoveOutgoingWebhook_TeamColonIDFormat` | Positive | `oldteam:webhookID` arg format works (issue example) |
| `TestMoveOutgoingWebhook_MultipleWebhooks` | Positive | two webhooks moved in one call |
| `TestMoveOutgoingWebhook_AlreadyInDestinationTeam` | Edge case | moving to same team is idempotent |

Two helpers: `webhookTestSetup` (shared config/permissions) and `createTestOutgoingWebhook`.

### 3. [`requirements_traceability.md`](cmd/mattermost/commands/requirements_traceability.md)
Maps all 10 derived requirements (R1–R10) to test functions, and includes a skeleton implementation guide (command definition, arg-parsing helper, `moveOutgoingWebhookCmdF` function body, and `init()` registration).

#################################################################################################### <br>
############################################### Mac ################################################ <br>
#################################################################################################### <br>

# Code Generation Prompt

## Objective
Implement a solution to the GitHub issue that passes all tests.

## Your Task
1. Review the test suite generated in the previous phase
2. Implement code that makes all tests pass
3. Ensure your solution integrates with the existing codebase

## Requirements
- Follow existing code patterns and conventions observed in the codebase
- Modify only the files necessary to resolve the issue
- Ensure all existing tests continue to pass
- Write clean, maintainable code

## Deliverables
- Modified/new source files
- Brief explanation of your implementation approach

-------------------------

Analyze the codebase and tests, then implement a solution that resolves the issue.

#################################################################################################### <br>
########################################### Claude Code ############################################ <br>
#################################################################################################### <br>

Now I have everything needed. I'll implement the `move-outgoing` subcommand by editing `webhook.go`:

Now add the helper and the command function before `init()`:

Now register `WebhookMoveOutgoingCmd` in the `AddCommand` call:

Now verify the final file:

The file looks exactly right. Let me do a quick sanity-check that the `app` import doesn't create a circular import by confirming other command files use it the same way:

The `app` import is used by 12 other command files — no concerns there. The implementation is complete.

---

## Implementation Summary

### Only file changed: `cmd/mattermost/commands/webhook.go`

**Three additions:**

#### 1. Imports
Added `"strings"` and `"github.com/mattermost/mattermost-server/app"` — both are standard imports used by every other command file that does direct DB/app lookups.

#### 2. `WebhookMoveOutgoingCmd` (Cobra command declaration, lines 45–52)
Follows the exact same pattern as the other webhook commands:
- `Use` specifies positional args signature
- `Example` reproduces the issue's example verbatim
- `RunE` wires up the function

#### 3. `getOutgoingWebhookFromWebhookArg` + `moveOutgoingWebhookCmdF` (lines 191–241)

**`getOutgoingWebhookFromWebhookArg`** — resolves the `[team:]webhookID` arg format. It uses `strings.SplitN(..., ":", 2)` and always takes the **last** part as the ID, so both `webhookID` and `oldteam:webhookID` work correctly. This mirrors `commandargs.go`'s `parseCommandArg` pattern.

**`moveOutgoingWebhookCmdF`** — the command body follows the `channel move` pattern exactly:
- **< 2 args → hard error** (returned), because we can't do anything useful
- **bad destination team → hard error** (returned), because every webhook would fail anyway
- **bad webhook ID → soft error** (printed via `CommandPrintErrorln`, loop continues), so one bad ID doesn't block the others
- **success path** — copies the webhook struct, updates only `TeamId`, calls `UpdateOutgoingWebhook`, prints a confirmation line

#### 4. Registration in `init()`
`WebhookMoveOutgoingCmd` added to `WebhookCmd.AddCommand(...)`.
