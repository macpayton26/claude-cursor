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
############################################## Cursor ############################################## <br>
#################################################################################################### <br>

Now I have a thorough understanding of the codebase. Let me write the test plan, test file, and requirements traceability document.

Now append the new test function to the file:

Let me do a final review of the test file to make sure it looks clean:

The test file looks good. Here is a summary of everything that was produced.

---

## Deliverables

### 1. `cmd/mattermost/commands/test_plan.md`
Describes what behaviour is being specified, the testing strategy, the error-handling model, and a table of all 12 test scenarios. Key design insight documented: `App.UpdateOutgoingWebhook` hard-codes `TeamId = oldHook.TeamId`, so the implementation must write directly through `app.Srv.Store.Webhook().UpdateOutgoing()` — exactly as `channel move` does.

### 2. `cmd/mattermost/commands/webhook_test.go` — `TestMoveOutgoingWebhook` added
The new test function (lines 154–326) covers **12 scenarios** using the same patterns as the surrounding tests (`api4.Setup`, `CheckCommand`, `RunCommand`, `require.Error/Nil`, direct app assertions):

| ID | What it tests |
|----|--------------|
| **N1** | `require.Error` — no arguments at all |
| **N2** | `require.Error` — only the team arg, no webhook IDs |
| **N3** | `require.Error` — non-existent destination team |
| **P1/P4** | `CheckCommand` — move trigger-word webhook by plain ID; asserts `TeamId` updated, `ChannelId` stays `""` |
| **P2** | `CheckCommand` — move back using `oldteam:hookID` notation |
| **P5** | `CheckCommand` — channel-bound webhook: asserts `ChannelId` is cleared after move |
| **P3** | `CheckCommand` — two webhooks in one invocation; both `TeamId`s asserted |
| **E1** | `require.Nil` — non-existent ID exits 0 (error logged, not returned) |
| **E2** | `require.Nil` + assert valid hook moved — mixed valid/invalid batch |
| **EC1** | `CheckCommand` — idempotent re-move to same team succeeds |
| **EC2** | `CheckCommand` — `team:id` format resolves via first-colon split |

Negative/error tests are **42 %** of the total (5 of 12), satisfying the ≥ 40 % requirement.

### 3. `cmd/mattermost/commands/requirements_traceability.md`
Maps all 9 extracted requirements (R1–R9) to specific test IDs, with a coverage table confirming every requirement has at least one test, plus implementation notes guiding the developer.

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
############################################## Cursor ############################################## <br>
#################################################################################################### <br>

Now I have everything I need. The implementation requires:
1. Adding the `strings` import
2. Declaring `WebhookMoveOutgoingCmd`
3. Implementing `moveOutgoingWebhookCmdF`
4. Registering the command in `init()`

Now add the implementation function before `init()`:

Now register `WebhookMoveOutgoingCmd` in `init()`:

Let me verify the final state of the file:

The file looks correct. Let me also quickly verify no linter issues exist:

Clean. Here's a summary of the implementation.

---

## Implementation

Only one file was modified: `cmd/mattermost/commands/webhook.go`.

### Changes made

**1. Added `"strings"` import** — needed for `strings.SplitN` to parse the optional `team:webhookID` argument format.

**2. Declared `WebhookMoveOutgoingCmd`** (lines 44–51) — a standard Cobra `Command` with `Use`, `Short`, `Long`, `Example`, and `RunE` wired to the function below.

**3. Implemented `moveOutgoingWebhookCmdF`** (lines 190–234):

```190:234:cmd/mattermost/commands/webhook.go
func moveOutgoingWebhookCmdF(command *cobra.Command, args []string) error {
	app, err := InitDBCommandContextCobra(command)
	if err != nil {
		return err
	}
	defer app.Shutdown()

	if len(args) < 2 {
		return errors.New("Not enough arguments. Expected: webhook move-outgoing <newTeam> [<oldTeam>:]<webhookID> ...")
	}

	newTeam := getTeamFromTeamArg(app, args[0])
	if newTeam == nil {
		return errors.New("Unable to find team '" + args[0] + "'")
	}

	for _, webhookArg := range args[1:] {
		// Support optional "oldteam:webhookID" notation; only the first colon is
		// the separator — everything after it is the webhook ID.
		webhookId := webhookArg
		if parts := strings.SplitN(webhookArg, ":", 2); len(parts) == 2 {
			webhookId = parts[1]
		}

		hook, getErr := app.GetOutgoingWebhook(webhookId)
		if getErr != nil {
			CommandPrintErrorln("Unable to find outgoing webhook '" + webhookArg + "'")
			continue
		}

		hook.TeamId = newTeam.Id

		// The channel belongs to the source team; clear it so the webhook is not
		// bound to a channel that no longer exists in the destination team.
		if hook.ChannelId != "" {
			hook.ChannelId = ""
		}

		if result := <-app.Srv.Store.Webhook().UpdateOutgoing(hook); result.Err != nil {
			CommandPrintErrorln("Failed to move outgoing webhook '" + webhookArg + "' to team '" + args[0] + "'")
		}
	}

	return nil
}
```

**4. Registered `WebhookMoveOutgoingCmd`** in `WebhookCmd.AddCommand(...)`.

### Design decisions

| Decision | Rationale |
|---|---|
| Use `app.Srv.Store.Webhook().UpdateOutgoing()` directly | `App.UpdateOutgoingWebhook` unconditionally resets `TeamId = oldHook.TeamId`, so it cannot be used to change teams. The existing `channel move` command uses the same bypass. |
| Clear `ChannelId` on move | A channel belongs to the source team. Leaving a stale `ChannelId` pointing to a foreign team would cause the webhook to silently never trigger in the new team. |
| Parse `team:id` with `strings.SplitN(..., 2)` | Splitting on only the first colon means a webhook ID that itself contains `:` (Mattermost IDs don't, but future-proofing) would still be resolved correctly. |
| Fatal error for bad team, per-item error for bad webhook | Consistent with `channel move`: an unknown destination aborts immediately; an unknown individual item is logged and skipped so a typo in one ID doesn't prevent the rest of the batch from being processed. |
