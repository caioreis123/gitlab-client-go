//go:build integration

package gitlab_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

// Integration tests for the Features API. Setting a feature flag requires an
// administrator token.

// testFeatureFlagName returns the name of a feature flag that only the calling
// test sets, and deletes the flag when the test finishes.
func testFeatureFlagName(t *testing.T, client *gitlab.Client) string {
	t.Helper()

	name := fmt.Sprintf("client_go_integration_%d", time.Now().UnixNano())

	t.Cleanup(func() {
		_, err := client.Features.DeleteFeatureFlag(name)
		require.NoError(t, err, "Failed to delete test feature flag")
	})

	return name
}

func Test_FeaturesSetFeatureFlag_Boolean_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN a feature flag no other test sets
	name := testFeatureFlagName(t, client)

	// WHEN the flag is enabled for the whole instance, with no other option
	feature, _, err := client.Features.SetFeatureFlag(name, &gitlab.SetFeatureFlagOptions{Value: true})

	// THEN GitLab accepts the request and the flag is on
	require.NoError(t, err, "Failed to enable the feature flag")
	assert.Equal(t, name, feature.Name)
	assert.Equal(t, "on", feature.State)
	assert.Contains(t, feature.Gates, gitlab.Gate{Key: "boolean", Value: true})

	// AND WHEN it is disabled the same way
	feature, _, err = client.Features.SetFeatureFlag(name, &gitlab.SetFeatureFlagOptions{Value: false})

	// THEN the flag is off
	require.NoError(t, err, "Failed to disable the feature flag")
	assert.Equal(t, "off", feature.State)
	assert.Contains(t, feature.Gates, gitlab.Gate{Key: "boolean", Value: false})
}

func Test_FeaturesSetFeatureFlag_PercentageOfActors_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN a feature flag no other test sets
	name := testFeatureFlagName(t, client)

	// WHEN it is enabled for a percentage of actors, which sets key and no gate
	feature, _, err := client.Features.SetFeatureFlag(name, &gitlab.SetFeatureFlagOptions{
		Value: 30,
		Key:   "percentage_of_actors",
	})

	// THEN GitLab accepts the request and records the percentage
	require.NoError(t, err, "Failed to set the percentage of actors")
	assert.Equal(t, "conditional", feature.State)
	assert.Contains(t, feature.Gates, gitlab.Gate{Key: "percentage_of_actors", Value: float64(30)})
}

func Test_FeaturesSetFeatureFlag_User_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN a feature flag no other test sets, and a user
	name := testFeatureFlagName(t, client)
	user, err := CreateTestUser(t, client)
	require.NoError(t, err)

	// WHEN it is enabled for that user, which sets a gate and no key
	feature, _, err := client.Features.SetFeatureFlag(name, &gitlab.SetFeatureFlagOptions{
		Value: true,
		User:  user.Username,
	})

	// THEN GitLab accepts the request and enables the flag for the user
	require.NoError(t, err, "Failed to enable the feature flag for a user")
	assert.Equal(t, "conditional", feature.State)
	assert.Contains(t, feature.Gates, gitlab.Gate{Key: "actors", Value: []any{fmt.Sprintf("User:%d", user.ID)}})
}
