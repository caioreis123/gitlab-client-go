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

// Integration tests for the project package protection rules API. Managing
// the rules of a project requires the Maintainer role on it at least.

// testNPMPackageNamePattern returns an npm package name pattern no other test
// uses.
func testNPMPackageNamePattern() string {
	return fmt.Sprintf("@client-go/package-%d-*", time.Now().UnixNano())
}

// createTestPackageProtectionRule creates a protection rule for npm packages
// on the given project that lets maintainers push. The rule is deleted when
// the test finishes.
func createTestPackageProtectionRule(t *testing.T, client *gitlab.Client, pid int64) *gitlab.PackageProtectionRule {
	t.Helper()

	rule, _, err := client.ProtectedPackages.CreatePackageProtectionRules(pid, &gitlab.CreatePackageProtectionRulesOptions{
		PackageNamePattern:        new(testNPMPackageNamePattern()),
		PackageType:               new("npm"),
		MinimumAccessLevelForPush: gitlab.NewNullableWithValue(gitlab.ProtectionRuleAccessLevelMaintainer),
	})
	require.NoError(t, err, "Failed to create the package protection rule")

	t.Cleanup(func() {
		_, err := client.ProtectedPackages.DeletePackageProtectionRules(pid, rule.ID)
		require.NoError(t, err, "Failed to delete the package protection rule")
	})

	return rule
}

func Test_ProtectedPackagesUpdatePackageProtectionRules_AccessLevelOnly_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN a project with a rule that lets maintainers push npm packages
	project := CreateTestProject(t, client)
	rule := createTestPackageProtectionRule(t, client, project.ID)

	// WHEN only the minimum access level for push is updated
	updated, _, err := client.ProtectedPackages.UpdatePackageProtectionRules(project.ID, rule.ID, &gitlab.UpdatePackageProtectionRulesOptions{
		MinimumAccessLevelForPush: gitlab.NewNullableWithValue(gitlab.ProtectionRuleAccessLevelOwner),
	})

	// THEN GitLab accepts the update, which changes that level and keeps the
	// name pattern and the package type
	require.NoError(t, err, "Failed to update the minimum access level for push")
	assert.Equal(t, rule.ID, updated.ID)
	assert.Equal(t, string(gitlab.ProtectionRuleAccessLevelOwner), updated.MinimumAccessLevelForPush)
	assert.Equal(t, rule.PackageNamePattern, updated.PackageNamePattern)
	assert.Equal(t, "npm", updated.PackageType)
}

func Test_ProtectedPackagesUpdatePackageProtectionRules_NamePatternOnly_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	// GIVEN a project with a rule that lets maintainers push npm packages
	project := CreateTestProject(t, client)
	rule := createTestPackageProtectionRule(t, client, project.ID)

	// WHEN only the package name pattern is updated
	pattern := testNPMPackageNamePattern()
	updated, _, err := client.ProtectedPackages.UpdatePackageProtectionRules(project.ID, rule.ID, &gitlab.UpdatePackageProtectionRulesOptions{
		PackageNamePattern: new(pattern),
	})

	// THEN GitLab accepts the update, which changes the pattern and keeps the
	// package type and the access level
	require.NoError(t, err, "Failed to update the package name pattern")
	assert.Equal(t, rule.ID, updated.ID)
	assert.Equal(t, pattern, updated.PackageNamePattern)
	assert.Equal(t, "npm", updated.PackageType)
	assert.Equal(t, string(gitlab.ProtectionRuleAccessLevelMaintainer), updated.MinimumAccessLevelForPush)
}
