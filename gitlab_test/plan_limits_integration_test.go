//go:build integration

package gitlab_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

// Integration tests for the Plan limits API, which needs an administrator
// token. Each test changes a different limit of the default plan, which every
// edition has, and restores it when it finishes.

// defaultPlanLimits returns the current limits of the default plan.
func defaultPlanLimits(t *testing.T, client *gitlab.Client) *gitlab.PlanLimit {
	t.Helper()

	limits, _, err := client.PlanLimits.GetCurrentPlanLimits(&gitlab.GetCurrentPlanLimitsOptions{
		PlanName: new("default"),
	})
	require.NoError(t, err, "Failed to get the limits of the default plan")

	return limits
}

func Test_PlanLimitsChangePlanLimits_PipelineSchedules_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN the pipeline schedules limit of the default plan
	original := defaultPlanLimits(t, client).CIPipelineSchedules
	t.Cleanup(func() {
		_, _, err := client.PlanLimits.ChangePlanLimits(&gitlab.ChangePlanLimitOptions{
			PlanName:            new("default"),
			CIPipelineSchedules: new(original),
		})
		require.NoError(t, err, "Failed to restore the pipeline schedules limit")
	})

	// WHEN that limit alone is raised by one
	changed, _, err := client.PlanLimits.ChangePlanLimits(&gitlab.ChangePlanLimitOptions{
		PlanName:            new("default"),
		CIPipelineSchedules: new(original + 1),
	})

	// THEN GitLab answers with the new limit, and reads it back
	require.NoError(t, err, "Failed to change the pipeline schedules limit")
	assert.Equal(t, original+1, changed.CIPipelineSchedules)
	assert.Equal(t, original+1, defaultPlanLimits(t, client).CIPipelineSchedules)
}

func Test_PlanLimitsChangePlanLimits_LimitsHistory_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)
	user, _, err := client.Users.CurrentUser()
	require.NoError(t, err, "Failed to get the current user")

	// GIVEN the default plan with no storage limit set, so GitLab accepts any
	// notification limit, and the changes to it recorded so far
	current := defaultPlanLimits(t, client)
	if current.EnforcementLimit != 0 || current.StorageSizeLimit != 0 {
		t.Skip("Skipping test - the default plan sets a storage limit, which bounds the notification limit")
	}
	original := current.NotificationLimit
	recorded := len(current.LimitsHistory.NotificationLimit)
	t.Cleanup(func() {
		_, _, err := client.PlanLimits.ChangePlanLimits(&gitlab.ChangePlanLimitOptions{
			PlanName:          new("default"),
			NotificationLimit: new(original),
		})
		require.NoError(t, err, "Failed to restore the notification limit")
	})

	// WHEN the notification limit changes
	changed, _, err := client.PlanLimits.ChangePlanLimits(&gitlab.ChangePlanLimitOptions{
		PlanName:          new("default"),
		NotificationLimit: new(original + 1),
	})

	// THEN GitLab answers with the new limit, and the history of that limit
	// ends with the change, made by the user of the token
	require.NoError(t, err, "Failed to change the notification limit")
	assert.Equal(t, original+1, changed.NotificationLimit)
	require.Len(t, changed.LimitsHistory.NotificationLimit, recorded+1)
	last := changed.LimitsHistory.NotificationLimit[recorded]
	assert.Equal(t, user.ID, last.UserID)
	assert.Equal(t, user.Username, last.Username)
	assert.Equal(t, original+1, last.Value)
	assert.Positive(t, last.Timestamp)
}
