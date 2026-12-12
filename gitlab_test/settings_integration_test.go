//go:build integration

package gitlab_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

func Test_Settings_AnonymousSearchesAllowed_Integration(t *testing.T) {
	client := SetupIntegrationClient(t)
	// get initial settings
	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err, "Failed to get initial settings")

	// get AnonymousSearchesAllowed value
	originalValue := settings.AnonymousSearchesAllowed

	t.Cleanup(func() {
		// restore original setting after test
		_, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
			AnonymousSearchesAllowed: &originalValue,
		})
		require.NoError(t, err, "Failed to restore settings")
	})

	// Toggle the AnonymousSearchesAllowed setting
	newValue := !originalValue
	// update setting with the new value for AnonymousSearchesAllowed
	updatedSettings, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
		AnonymousSearchesAllowed: &newValue,
	})
	require.NoError(t, err, "Failed to update settings")
	assert.Equal(t, newValue, updatedSettings.AnonymousSearchesAllowed)
}

// Run sequentially because this test changes an instance-wide setting.
func Test_Settings_EnableMemberPromotionManagement_Integration(t *testing.T) {
	// GIVEN member promotion management is disabled on an Ultimate instance
	client := setupMemberPromotionManagement(t, false)

	// WHEN member promotion management is enabled
	updatedSettings, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
		EnableMemberPromotionManagement: new(true),
	})
	require.NoError(t, err, "Failed to enable member promotion management")

	// THEN the update response and a fresh read both report it enabled
	assert.True(t, updatedSettings.EnableMemberPromotionManagement)
	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err, "Failed to retrieve settings after update")
	assert.True(t, settings.EnableMemberPromotionManagement)
}

// Run sequentially because this test changes an instance-wide setting.
func Test_Settings_DisableMemberPromotionManagement_Integration(t *testing.T) {
	// GIVEN member promotion management is enabled on an Ultimate instance
	client := setupMemberPromotionManagement(t, true)

	// WHEN member promotion management is disabled
	updatedSettings, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
		EnableMemberPromotionManagement: new(false),
	})
	require.NoError(t, err, "Failed to disable member promotion management")

	// THEN the update response and a fresh read both report it disabled
	assert.False(t, updatedSettings.EnableMemberPromotionManagement)
	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err, "Failed to retrieve settings after update")
	assert.False(t, settings.EnableMemberPromotionManagement)
}

func setupMemberPromotionManagement(t *testing.T, enabled bool) *gitlab.Client {
	t.Helper()

	client := SetupIntegrationClient(t)
	SkipIfNotUltimate(t, client)

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err, "Failed to get initial settings")
	originalValue := settings.EnableMemberPromotionManagement
	t.Cleanup(func() {
		_, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
			EnableMemberPromotionManagement: &originalValue,
		})
		require.NoError(t, err, "Failed to restore settings")
	})

	if originalValue != enabled {
		_, _, err := client.Settings.UpdateSettings(&gitlab.UpdateSettingsOptions{
			EnableMemberPromotionManagement: &enabled,
		})
		require.NoError(t, err, "Failed to set initial member promotion management value")
	}
	return client
}
