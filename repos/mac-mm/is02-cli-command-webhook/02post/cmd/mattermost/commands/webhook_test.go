// Copyright (c) 2016-present Mattermost, Inc. All Rights Reserved.
// See License.txt for license information.

package commands

import (
	"strconv"
	"strings"
	"testing"

	"github.com/mattermost/mattermost-server/api4"
	"github.com/mattermost/mattermost-server/model"
	"github.com/stretchr/testify/require"
)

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

// TestMoveOutgoingWebhook specifies the expected behaviour of `webhook move-outgoing`.
// These tests are written TDD-style and will fail until the command is implemented.
func TestMoveOutgoingWebhook(t *testing.T) {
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

	sourceTeam := th.BasicTeam
	targetTeam := th.CreateTeam()

	// --- N1: No arguments – must return a non-nil error. ---
	require.Error(t, RunCommand(t, "webhook", "move-outgoing"))

	// --- N2: Only new-team argument, no webhook IDs – must return a non-nil error. ---
	require.Error(t, RunCommand(t, "webhook", "move-outgoing", targetTeam.Name))

	// --- N3: Non-existent destination team – must return a non-nil error. ---
	// Create a throwaway webhook so the argument list has two items.
	throwawayHook := &model.OutgoingWebhook{
		DisplayName:  "throwaway",
		TeamId:       sourceTeam.Id,
		TriggerWords: model.StringArray{"throw"},
		CallbackURLs: []string{"http://nowhere.com"},
	}
	createdThrowaway, resp := adminClient.CreateOutgoingWebhook(throwawayHook)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdThrowaway.Id) }()

	require.Error(t, RunCommand(t, "webhook", "move-outgoing", "doesnotexist", createdThrowaway.Id))

	// --- P4 / P1: Move a trigger-word-only webhook (no ChannelId) by plain ID. ---
	// Arrange
	triggerOnlyHook := &model.OutgoingWebhook{
		DisplayName:  "triggeronlyhook",
		TeamId:       sourceTeam.Id,
		TriggerWords: model.StringArray{"hello"},
		CallbackURLs: []string{"http://nowhere.com"},
	}
	createdTriggerHook, resp := adminClient.CreateOutgoingWebhook(triggerOnlyHook)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdTriggerHook.Id) }()

	// Act – move using plain webhook ID (P1 / P4)
	CheckCommand(t, "webhook", "move-outgoing", targetTeam.Name, createdTriggerHook.Id)

	// Assert – TeamId updated; ChannelId remains empty.
	movedTriggerHook, appErr := th.App.GetOutgoingWebhook(createdTriggerHook.Id)
	require.Nil(t, appErr, "should be able to retrieve moved webhook")
	require.Equal(t, targetTeam.Id, movedTriggerHook.TeamId, "TeamId should be updated to target team")
	require.Empty(t, movedTriggerHook.ChannelId, "ChannelId should remain empty for trigger-word webhook")

	// --- P2: Move back using oldteam:webhookID format. ---
	// Act – move back using the "team:id" notation
	CheckCommand(t, "webhook", "move-outgoing", sourceTeam.Name, targetTeam.Name+":"+createdTriggerHook.Id)

	// Assert
	movedBackHook, appErr := th.App.GetOutgoingWebhook(createdTriggerHook.Id)
	require.Nil(t, appErr)
	require.Equal(t, sourceTeam.Id, movedBackHook.TeamId, "TeamId should be restored to source team")

	// --- P5: Moving a channel-bound webhook clears ChannelId (channel belongs to old team). ---
	// Arrange
	channelBoundHook := &model.OutgoingWebhook{
		DisplayName:  "channelboundhook",
		TeamId:       sourceTeam.Id,
		ChannelId:    th.BasicChannel.Id,
		CallbackURLs: []string{"http://nowhere.com"},
	}
	createdChannelHook, resp := adminClient.CreateOutgoingWebhook(channelBoundHook)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdChannelHook.Id) }()

	// Act
	CheckCommand(t, "webhook", "move-outgoing", targetTeam.Name, createdChannelHook.Id)

	// Assert – TeamId updated; ChannelId cleared because channel belongs to source team.
	movedChannelHook, appErr := th.App.GetOutgoingWebhook(createdChannelHook.Id)
	require.Nil(t, appErr, "should be able to retrieve moved channel-bound webhook")
	require.Equal(t, targetTeam.Id, movedChannelHook.TeamId, "TeamId should be updated")
	require.Empty(t, movedChannelHook.ChannelId, "ChannelId should be cleared after moving to a different team")

	// --- P3: Move multiple webhooks in a single command invocation. ---
	// Arrange – need two webhooks in source team
	hook1 := &model.OutgoingWebhook{
		DisplayName:  "multihook1",
		TeamId:       sourceTeam.Id,
		TriggerWords: model.StringArray{"foo"},
		CallbackURLs: []string{"http://nowhere.com"},
	}
	hook2 := &model.OutgoingWebhook{
		DisplayName:  "multihook2",
		TeamId:       sourceTeam.Id,
		TriggerWords: model.StringArray{"bar"},
		CallbackURLs: []string{"http://nowhere.com"},
	}
	createdHook1, resp := adminClient.CreateOutgoingWebhook(hook1)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdHook1.Id) }()

	createdHook2, resp := adminClient.CreateOutgoingWebhook(hook2)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdHook2.Id) }()

	// Act – move both at once
	CheckCommand(t, "webhook", "move-outgoing", targetTeam.Name, createdHook1.Id, createdHook2.Id)

	// Assert – both hooks now belong to target team
	movedHook1, appErr := th.App.GetOutgoingWebhook(createdHook1.Id)
	require.Nil(t, appErr)
	require.Equal(t, targetTeam.Id, movedHook1.TeamId, "hook1 TeamId should be target team")

	movedHook2, appErr := th.App.GetOutgoingWebhook(createdHook2.Id)
	require.Nil(t, appErr)
	require.Equal(t, targetTeam.Id, movedHook2.TeamId, "hook2 TeamId should be target team")

	// --- E1: Non-existent webhook ID – command exits 0 but prints an error message. ---
	// Per the pattern set by `channel move`, individual item failures are logged to
	// stderr and the command does not return a non-zero exit code.
	require.Nil(t, RunCommand(t, "webhook", "move-outgoing", targetTeam.Name, "doesnotexist"))

	// --- E2: Mixed valid/invalid webhooks – valid one is moved, invalid one is logged. ---
	// Arrange – one valid trigger-word webhook in source team
	partialHook := &model.OutgoingWebhook{
		DisplayName:  "partialhook",
		TeamId:       sourceTeam.Id,
		TriggerWords: model.StringArray{"baz"},
		CallbackURLs: []string{"http://nowhere.com"},
	}
	createdPartialHook, resp := adminClient.CreateOutgoingWebhook(partialHook)
	api4.CheckNoError(t, resp)
	defer func() { adminClient.DeleteOutgoingWebhook(createdPartialHook.Id) }()

	// Act – one valid ID, one non-existent ID
	require.Nil(t, RunCommand(t, "webhook", "move-outgoing", targetTeam.Name, createdPartialHook.Id, "doesnotexist2"))

	// Assert – the valid hook was moved despite the invalid one
	movedPartialHook, appErr := th.App.GetOutgoingWebhook(createdPartialHook.Id)
	require.Nil(t, appErr)
	require.Equal(t, targetTeam.Id, movedPartialHook.TeamId, "valid hook should be moved even when other IDs are invalid")

	// --- EC1: Idempotent move – moving a webhook already in the target team succeeds. ---
	// createdPartialHook is now in targetTeam; move it there again.
	CheckCommand(t, "webhook", "move-outgoing", targetTeam.Name, createdPartialHook.Id)

	// Assert – TeamId unchanged
	idempotentHook, appErr := th.App.GetOutgoingWebhook(createdPartialHook.Id)
	require.Nil(t, appErr)
	require.Equal(t, targetTeam.Id, idempotentHook.TeamId, "re-moving to the same team should be a no-op")

	// --- EC2: Extra colons in arg – only the first colon is treated as the separator. ---
	// Arrange: webhook still in targetTeam from previous steps.
	// Move it with an arg that has a colon in the "team" part (extra colon).
	// Only the first colon is the team:id boundary; everything after is the ID.
	// e.g. "targetteam:actualID" → teamPart="targetteam", webhookId="actualID"
	// Using format: targetTeam.Name + ":" + createdPartialHook.Id
	CheckCommand(t, "webhook", "move-outgoing", sourceTeam.Name, targetTeam.Name+":"+createdPartialHook.Id)

	afterExtraColon, appErr := th.App.GetOutgoingWebhook(createdPartialHook.Id)
	require.Nil(t, appErr)
	require.Equal(t, sourceTeam.Id, afterExtraColon.TeamId, "team:id format should resolve correctly via first colon split")
}
