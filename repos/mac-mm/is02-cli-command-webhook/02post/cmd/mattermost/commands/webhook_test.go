// Copyright (c) 2016-present Mattermost, Inc. All Rights Reserved.
// See License.txt for license information.

package commands

import (
	"github.com/stretchr/testify/require"
	"strconv"
	"strings"
	"testing"

	"github.com/mattermost/mattermost-server/api4"
	"github.com/mattermost/mattermost-server/model"
)

// webhookTestSetup configures the test helper for webhook-related tests.
// It enables both incoming and outgoing webhooks, allows username/icon overrides,
// and restricts webhook management to team admins (mimicking a typical production setup).
func webhookTestSetup(th *api4.TestHelper) func() {
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableIncomingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableOutgoingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostUsernameOverride = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostIconOverride = true })

	defaultRolePermissions := th.SaveDefaultRolePermissions()
	th.AddPermissionToRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_ADMIN_ROLE_ID)
	th.RemovePermissionFromRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_USER_ROLE_ID)

	return func() {
		th.RestoreDefaultRolePermissions(defaultRolePermissions)
	}
}

func TestListWebhooks(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	adminClient := th.SystemAdminClient

	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableIncomingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableOutgoingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostUsernameOverride = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostIconOverride = true })

	defaultRolePermissions := th.SaveDefaultRolePermissions()
	defer func() {
		th.RestoreDefaultRolePermissions(defaultRolePermissions)
	}()
	th.AddPermissionToRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_ADMIN_ROLE_ID)
	th.RemovePermissionFromRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_USER_ROLE_ID)

	dispName := "myhookinc"
	hook := &model.IncomingWebhook{DisplayName: dispName, ChannelId: th.BasicChannel.Id, TeamId: th.BasicChannel.TeamId}
	_, resp := adminClient.CreateIncomingWebhook(hook)
	api4.CheckNoError(t, resp)

	dispName2 := "myhookout"
	outHook := &model.OutgoingWebhook{DisplayName: dispName2, ChannelId: th.BasicChannel.Id, TeamId: th.BasicChannel.TeamId, CallbackURLs: []string{"http://nowhere.com"}, Username: "some-user-name", IconURL: "http://some-icon-url/"}
	_, resp = adminClient.CreateOutgoingWebhook(outHook)
	api4.CheckNoError(t, resp)

	output := CheckCommand(t, "webhook", "list", th.BasicTeam.Name)

	if !strings.Contains(string(output), dispName) {
		t.Fatal("should have incoming webhooks")
	}

	if !strings.Contains(string(output), dispName2) {
		t.Fatal("should have outgoing webhooks")
	}

}

func TestCreateIncomingWebhook(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()

	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableIncomingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableOutgoingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostUsernameOverride = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostIconOverride = true })

	defaultRolePermissions := th.SaveDefaultRolePermissions()
	defer func() {
		th.RestoreDefaultRolePermissions(defaultRolePermissions)
	}()
	th.AddPermissionToRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_ADMIN_ROLE_ID)
	th.RemovePermissionFromRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_USER_ROLE_ID)

	// should fail because you need to specify valid channel
	require.Error(t, RunCommand(t, "webhook", "create-incoming"))
	require.Error(t, RunCommand(t, "webhook", "create-incoming", "--channel", th.BasicTeam.Name+":doesnotexist"))

	// should fail because you need to specify valid user
	require.Error(t, RunCommand(t, "webhook", "create-incoming", "--channel", th.BasicChannel.Id))
	require.Error(t, RunCommand(t, "webhook", "create-incoming", "--channel", th.BasicChannel.Id, "--user", "doesnotexist"))

	description := "myhookinc"
	displayName := "myhookinc"
	CheckCommand(t, "webhook", "create-incoming", "--channel", th.BasicChannel.Id, "--user", th.BasicUser.Email, "--description", description, "--display-name", displayName)

	webhooks, err := th.App.GetIncomingWebhooksPage(0, 1000)
	if err != nil {
		t.Fatal("unable to retrieve incoming webhooks")
	}

	found := false
	for _, webhook := range webhooks {
		if webhook.Description == description && webhook.UserId == th.BasicUser.Id {
			found = true
		}
	}
	if !found {
		t.Fatal("Failed to create incoming webhook")
	}
}

func TestModifyIncomingWebhook(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()

	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableIncomingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableOutgoingWebhooks = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostUsernameOverride = true })
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnablePostIconOverride = true })

	defaultRolePermissions := th.SaveDefaultRolePermissions()
	defer func() {
		th.RestoreDefaultRolePermissions(defaultRolePermissions)
	}()
	th.AddPermissionToRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_ADMIN_ROLE_ID)
	th.RemovePermissionFromRole(model.PERMISSION_MANAGE_WEBHOOKS.Id, model.TEAM_USER_ROLE_ID)

	description := "myhookincdesc"
	displayName := "myhookincname"

	incomingWebhook := &model.IncomingWebhook{
		ChannelId:     th.BasicChannel.Id,
		DisplayName:   displayName,
		Description:   description,
	}

	oldHook, err := th.App.CreateIncomingWebhookForChannel(th.BasicUser.Id, th.BasicChannel, incomingWebhook)
	if err != nil {
		t.Fatal("unable to create incoming webhooks")
	}
	defer func() {
		th.App.DeleteIncomingWebhook(oldHook.Id)
	}()

	// should fail because you need to specify valid incoming webhook
	require.Error(t, RunCommand(t, "webhook", "modify-incoming", "doesnotexist"))
	// should fail because you need to specify valid channel
	require.Error(t, RunCommand(t, "webhook", "modify-incoming", oldHook.Id, "--channel", th.BasicTeam.Name+":doesnotexist"))

	modifiedDescription := "myhookincdesc2"
	modifiedDisplayName := "myhookincname2"
	modifiedIconUrl := "myhookincicon2"
	modifiedChannelLocked := true
	modifiedChannelId := th.BasicChannel2.Id

	CheckCommand(t, "webhook", "modify-incoming", oldHook.Id, "--channel", modifiedChannelId, "--description", modifiedDescription, "--display-name", modifiedDisplayName, "--icon", modifiedIconUrl, "--lock-to-channel", strconv.FormatBool(modifiedChannelLocked))

	modifiedHook, err := th.App.GetIncomingWebhook(oldHook.Id)
	if err != nil {
		t.Fatal("unable to retrieve modified incoming webhook")
	}
	if modifiedHook.DisplayName != modifiedDisplayName || modifiedHook.Description != modifiedDescription || modifiedHook.IconURL != modifiedIconUrl || modifiedHook.ChannelLocked != modifiedChannelLocked || modifiedHook.ChannelId != modifiedChannelId {
		t.Fatal("Failed to update incoming webhook")
	}
}

// ---------------------------------------------------------------------------
// TestMoveOutgoingWebhook* — tests for "webhook move-outgoing"
// ---------------------------------------------------------------------------

// createTestOutgoingWebhook is a helper that creates an outgoing webhook via the
// system-admin API client and fatals the test if creation fails.
func createTestOutgoingWebhook(t *testing.T, th *api4.TestHelper, displayName string) *model.OutgoingWebhook {
	t.Helper()
	hook := &model.OutgoingWebhook{
		DisplayName:  displayName,
		ChannelId:    th.BasicChannel.Id,
		TeamId:       th.BasicTeam.Id,
		CallbackURLs: []string{"http://localhost/callback"},
		Username:     "webhook-user",
	}
	created, resp := th.SystemAdminClient.CreateOutgoingWebhook(hook)
	api4.CheckNoError(t, resp)
	return created
}

// TestMoveOutgoingWebhook_MissingAllArgs verifies that the command returns an error
// when called with no positional arguments.
//
// Arrange: none (no webhooks or teams needed)
// Act:     run "webhook move-outgoing" with zero args
// Assert:  non-nil error is returned
func TestMoveOutgoingWebhook_MissingAllArgs(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	require.Error(t, RunCommand(t, "webhook", "move-outgoing"))
}

// TestMoveOutgoingWebhook_MissingWebhookArgs verifies that the command returns an error
// when only the destination team is given but no webhook identifiers are provided.
//
// Arrange: valid team exists
// Act:     run "webhook move-outgoing <team>" with no webhook args
// Assert:  non-nil error is returned
func TestMoveOutgoingWebhook_MissingWebhookArgs(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	require.Error(t, RunCommand(t, "webhook", "move-outgoing", th.BasicTeam.Name))
}

// TestMoveOutgoingWebhook_InvalidDestinationTeam verifies that the command returns an
// error when the destination team does not exist.
//
// Arrange: a valid outgoing webhook on BasicTeam
// Act:     run "webhook move-outgoing doesnotexist <webhookID>"
// Assert:  non-nil error is returned
func TestMoveOutgoingWebhook_InvalidDestinationTeam(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	hook := createTestOutgoingWebhook(t, th, "move-outgoing-invalid-team")
	defer th.App.DeleteOutgoingWebhook(hook.Id)

	require.Error(t, RunCommand(t, "webhook", "move-outgoing", "doesnotexist", hook.Id))
}

// TestMoveOutgoingWebhook_InvalidWebhookID verifies that the command does NOT return
// an error for an unresolvable webhook ID; instead it prints an error line to stderr
// and continues (consistent with how "channel move" handles missing channels).
//
// Arrange: a valid destination team exists
// Act:     run "webhook move-outgoing <newteam> doesnotexist"
// Assert:  command returns nil (errors are printed, not propagated)
func TestMoveOutgoingWebhook_InvalidWebhookID(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	team2 := th.CreateTeam()

	// The command should not return a top-level error; bad webhook IDs are logged.
	require.Nil(t, RunCommand(t, "webhook", "move-outgoing", team2.Name, "doesnotexist"))
}

// TestMoveOutgoingWebhook_Success verifies the happy path: a single outgoing webhook
// is successfully moved from BasicTeam to a new team.
//
// Arrange: outgoing webhook exists on BasicTeam; a second team exists
// Act:     run "webhook move-outgoing <team2> <webhookID>"
// Assert:  command exits without error; webhook's TeamId equals team2.Id in the DB
func TestMoveOutgoingWebhook_Success(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	team2 := th.CreateTeam()
	hook := createTestOutgoingWebhook(t, th, "move-outgoing-success")
	defer th.App.DeleteOutgoingWebhook(hook.Id)

	// Verify initial state: webhook belongs to BasicTeam
	require.Equal(t, th.BasicTeam.Id, hook.TeamId)

	CheckCommand(t, "webhook", "move-outgoing", team2.Name, hook.Id)

	// Verify final state: webhook now belongs to team2
	moved, err := th.App.GetOutgoingWebhook(hook.Id)
	require.Nil(t, err, "should be able to retrieve the moved webhook")
	require.Equal(t, team2.Id, moved.TeamId, "webhook TeamId should be updated to the destination team")
}

// TestMoveOutgoingWebhook_TeamColonIDFormat verifies that the [team]:[webhookID] argument
// format (as shown in the issue example) resolves the webhook correctly.
//
// Arrange: outgoing webhook on BasicTeam; a second team exists
// Act:     run "webhook move-outgoing <team2> <team1Name>:<webhookID>"
// Assert:  command exits without error; webhook's TeamId equals team2.Id in the DB
func TestMoveOutgoingWebhook_TeamColonIDFormat(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	team2 := th.CreateTeam()
	hook := createTestOutgoingWebhook(t, th, "move-outgoing-colon-format")
	defer th.App.DeleteOutgoingWebhook(hook.Id)

	// Use "oldteam:webhookID" format (mirrors the issue example)
	teamColonID := th.BasicTeam.Name + ":" + hook.Id
	CheckCommand(t, "webhook", "move-outgoing", team2.Name, teamColonID)

	moved, err := th.App.GetOutgoingWebhook(hook.Id)
	require.Nil(t, err, "should be able to retrieve the moved webhook")
	require.Equal(t, team2.Id, moved.TeamId, "webhook TeamId should be updated when using team:id format")
}

// TestMoveOutgoingWebhook_MultipleWebhooks verifies that multiple outgoing webhooks
// can be moved in a single command invocation.
//
// Arrange: two outgoing webhooks on BasicTeam; a second team exists
// Act:     run "webhook move-outgoing <team2> <webhookID1> <webhookID2>"
// Assert:  command exits without error; both webhooks' TeamId equals team2.Id in the DB
func TestMoveOutgoingWebhook_MultipleWebhooks(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	team2 := th.CreateTeam()
	hook1 := createTestOutgoingWebhook(t, th, "move-outgoing-multi-1")
	hook2 := createTestOutgoingWebhook(t, th, "move-outgoing-multi-2")
	defer th.App.DeleteOutgoingWebhook(hook1.Id)
	defer th.App.DeleteOutgoingWebhook(hook2.Id)

	CheckCommand(t, "webhook", "move-outgoing", team2.Name, hook1.Id, hook2.Id)

	for _, id := range []string{hook1.Id, hook2.Id} {
		moved, err := th.App.GetOutgoingWebhook(id)
		require.Nil(t, err, "should be able to retrieve the moved webhook "+id)
		require.Equal(t, team2.Id, moved.TeamId, "webhook "+id+" TeamId should be updated to team2")
	}
}

// TestMoveOutgoingWebhook_AlreadyInDestinationTeam verifies that moving a webhook to the
// team it already belongs to succeeds without error (idempotent operation).
//
// Arrange: outgoing webhook on BasicTeam
// Act:     run "webhook move-outgoing <BasicTeam> <webhookID>" (same team)
// Assert:  command exits without error; webhook's TeamId is still BasicTeam.Id
func TestMoveOutgoingWebhook_AlreadyInDestinationTeam(t *testing.T) {
	th := api4.Setup().InitBasic().InitSystemAdmin()
	defer th.TearDown()
	restorePerms := webhookTestSetup(th)
	defer restorePerms()

	hook := createTestOutgoingWebhook(t, th, "move-outgoing-same-team")
	defer th.App.DeleteOutgoingWebhook(hook.Id)

	// Moving to the same team should succeed (no error, TeamId unchanged)
	CheckCommand(t, "webhook", "move-outgoing", th.BasicTeam.Name, hook.Id)

	unchanged, err := th.App.GetOutgoingWebhook(hook.Id)
	require.Nil(t, err, "should be able to retrieve the webhook after same-team move")
	require.Equal(t, th.BasicTeam.Id, unchanged.TeamId, "webhook TeamId should still be BasicTeam after same-team move")
}
