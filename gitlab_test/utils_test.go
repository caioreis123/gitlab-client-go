//go:build integration

package gitlab_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

// This file contains helper functions that are useful for
// writing tests. This includes a helper to create a client
// related to acceptance tests.
func SetupIntegrationClient(t *testing.T) *gitlab.Client {
	t.Helper()

	// Get the token from environment
	token := os.Getenv("GITLAB_TOKEN_TEST")
	if token == "" {
		t.Skip("GITLAB_TOKEN_TEST environment variable not set")
	}

	// Get the baseUrl from environment. If it's not set, default
	// to the local setup.
	baseURL := os.Getenv("GITLAB_BASE_URL")
	if baseURL == "" {
		baseURL = "https://localhost:8095/api/v4"
	}

	// Return a client with the base URL and the token.
	client, err := gitlab.NewClient(token, gitlab.WithBaseURL(baseURL))
	require.NoError(t, err, "failed to create GitLab Client for BaseURL "+baseURL)

	return client
}

// SkipIfNotLicensed skips the test if the GitLab instance doesn't have
// a Premium or Ultimate license. This is required to ensure that integration
// tests requiring licensed features don't fail on unlicensed instances.
func SkipIfNotLicensed(t *testing.T, client *gitlab.Client) {
	t.Helper()

	// Check if we have a valid license
	isLicensed, err := HasPremiumOrUltimateLicense(t, client)
	require.NoError(t, err, "Failed to determine GitLab license status")

	// Skip the test if not licensed
	if !isLicensed {
		t.Skip("Skipping test - requires GitLab Premium or Ultimate license")
	}
}

// SkipIfNotUltimate skips the test if the GitLab instance doesn't have an
// Ultimate license, for features that are not part of Premium. Like
// HasPremiumOrUltimateLicense, it treats a license it cannot read as none.
// It reads the license on every call rather than through the isLicensed
// cache, which records only whether the plan is Premium or Ultimate.
func SkipIfNotUltimate(t *testing.T, client *gitlab.Client) {
	t.Helper()

	license, _, err := client.License.GetLicense(gitlab.WithContext(t.Context()))
	if err != nil || license == nil || !strings.EqualFold(license.Plan, "ultimate") {
		t.Skip("Skipping test - requires GitLab Ultimate license")
	}
}

// Global state caching the license check result for all tests. licenseMu
// serializes the check so that tests calling the helper in parallel do not
// race on the cached pointer.
var (
	licenseMu  sync.Mutex
	isLicensed *bool
)

// HasPremiumOrUltimateLicense calls the GitLab License API once and caches
// the result to determine if the instance has a Premium or Ultimate plan.
func HasPremiumOrUltimateLicense(t *testing.T, client *gitlab.Client) (bool, error) {
	t.Helper()

	licenseMu.Lock()
	defer licenseMu.Unlock()

	if isLicensed != nil {
		return *isLicensed, nil
	}

	license, _, err := client.License.GetLicense()
	if err != nil || license == nil {
		// If we can't get the license, treat as unlicensed. An instance with
		// no license installed answers GET /license with null, which
		// GetLicense returns as a nil license and no error.
		isLicensed = new(false)
		return false, nil
	}

	// Check if the plan is Premium or Ultimate (case insensitive, though it should always be lowercase)
	plan := strings.ToLower(license.Plan)
	result := (plan == "premium" || plan == "ultimate")

	isLicensed = &result
	return result, nil
}

// CreateTestUser creates a test user with a random username and email.
// The user is automatically cleaned up when the test finishes.
func CreateTestUser(t *testing.T, client *gitlab.Client) (*gitlab.User, error) {
	t.Helper()

	// Generate random username and email
	suffix := time.Now().UnixNano()

	username := fmt.Sprintf("testuser%d", suffix)
	email := fmt.Sprintf("testuser%d@example.com", suffix)
	name := fmt.Sprintf("Test User %d", suffix)

	// Create the user
	user, _, err := client.Users.CreateUser(&gitlab.CreateUserOptions{
		Username: &username,
		Email:    &email,
		Name:     &name,
		// Required field - must be fairly random or GitLab won't allow it
		// nosemgrep - testing password
		Password:         new("f0hYXux#yy2CFypKq!aV"),
		SkipConfirmation: new(true), // Skip email confirmation
		// Explicitly public: some instances default new users to a private
		// profile (application setting "make_profile_private"), which hides
		// profile-scoped data such as achievements from other users.
		PrivateProfile: new(false),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Clean up the user when the test finishes
	t.Cleanup(func() {
		_, err := client.Users.DeleteUser(user.ID)
		require.NoError(t, err, "Failed to delete test user")
	})

	return user, nil
}

// SetTestUserCustomAttribute sets a custom attribute on the given user.
// Setting custom attributes requires an administrator token. The attribute is
// automatically cleaned up when the test finishes.
func SetTestUserCustomAttribute(t *testing.T, client *gitlab.Client, uid int64, key, value string) {
	t.Helper()

	_, _, err := client.CustomAttribute.SetCustomUserAttribute(uid, gitlab.CustomAttribute{
		Key:   key,
		Value: value,
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to set custom attribute on test user")

	t.Cleanup(func() {
		_, _ = client.CustomAttribute.DeleteCustomUserAttribute(uid, key, gitlab.WithContext(context.Background()))
	})
}

// ImpersonateTestUser returns a client authenticated as userID via an impersonation
// token. Some GitLab actions (e.g. toggling an achievement's showOnProfile flag) are
// only permitted for the resource's owning user, not an admin acting on their behalf.
func ImpersonateTestUser(t *testing.T, client *gitlab.Client, userID int64) *gitlab.Client {
	t.Helper()

	token, _, err := client.Users.CreateImpersonationToken(userID, &gitlab.CreateImpersonationTokenOptions{
		Name:      new(fmt.Sprintf("integration-test-impersonation-%d", time.Now().UnixNano())),
		Scopes:    &[]string{"api"},
		ExpiresAt: new(time.Now().Add(24 * time.Hour)),
	})
	require.NoError(t, err, "failed to create impersonation token")

	t.Cleanup(func() {
		_, err := client.Users.RevokeImpersonationToken(userID, token.ID)
		if err != nil {
			t.Logf("failed to revoke impersonation token: %v", err)
		}
	})

	impersonatedClient, err := gitlab.NewClient(token.Token, gitlab.WithBaseURL(client.BaseURL().String()))
	require.NoError(t, err, "failed to create impersonated client")

	return impersonatedClient
}

// CreateTestProject creates a test Project with a random name. It'll be set to `public` to
// help with other testing pieces.
//
// The user is automatically cleaned up when the test finishes.
func CreateTestProject(t *testing.T, client *gitlab.Client) *gitlab.Project {
	t.Helper()

	suffix := time.Now().UnixNano()
	return CreateTestProjectWithOptions(t, client, &gitlab.CreateProjectOptions{
		Name:       new(fmt.Sprintf("project%d", suffix)),
		Visibility: new(gitlab.PublicVisibility),
	})
}

// CreateTestProjectWithOptions creates a test Project with the provided options.
//
// The user is automatically cleaned up when the test finishes.
func CreateTestProjectWithOptions(t *testing.T, client *gitlab.Client, opts *gitlab.CreateProjectOptions) *gitlab.Project {
	t.Helper()

	project, _, err := client.Projects.CreateProject(opts, gitlab.WithContext(t.Context()))
	require.NoError(t, err)

	// Add a cleanup function
	t.Cleanup(func() {
		_, _ = client.Projects.DeleteProject(project.ID, nil, gitlab.WithContext(context.Background()))
	})

	return project
}

// SetTestProjectCustomAttribute sets a custom attribute on the given project.
// Setting custom attributes requires an administrator token. The attribute is
// automatically cleaned up when the test finishes.
func SetTestProjectCustomAttribute(t *testing.T, client *gitlab.Client, pid int64, key, value string) {
	t.Helper()

	_, _, err := client.CustomAttribute.SetCustomProjectAttribute(pid, gitlab.CustomAttribute{
		Key:   key,
		Value: value,
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to set custom attribute on test project")

	// Ignoring the error on cleanup because depending on where the attributes are created (I.e., on a testing project)
	// the project may be cleaned up before the custom attribute cleanup runs, which would cause an error.
	t.Cleanup(func() {
		_, _ = client.CustomAttribute.DeleteCustomProjectAttribute(pid, key, gitlab.WithContext(context.Background()))
	})
}

// CreateTestProjectHook creates a test project hook with a random url.
// The project hook is automatically cleaned up when the test finishes.
func CreateTestProjectHook(t *testing.T, pid any, client *gitlab.Client) (*gitlab.ProjectHook, error) {
	t.Helper()

	// Generate random name
	suffix := time.Now().UnixNano()
	url := fmt.Sprintf("https://example.com/%d", suffix)

	// Create the project hook
	hook, _, err := client.Projects.AddProjectHook(pid, &gitlab.AddProjectHookOptions{
		URL:        &url,
		PushEvents: new(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create project hook: %w", err)
	}

	// Clean up the project hook when the test finishes
	t.Cleanup(func() {
		_, err := client.Projects.DeleteProjectHook(pid, hook.ID)
		if err != nil && err.Error() == "404 Not Found" {
			t.Logf("Project hook %d already deleted", hook.ID)
			return
		}
		require.NoError(t, err, "Failed to delete test project hook")
	})

	return hook, nil
}

// CreateTestGroupHook creates a test group hook with a random url.
// The group hook is automatically cleaned up when the test finishes.
func CreateTestGroupHook(t *testing.T, gid any, client *gitlab.Client) (*gitlab.GroupHook, error) {
	t.Helper()

	// Generate random name
	suffix := time.Now().UnixNano()
	url := fmt.Sprintf("https://example.com/%d", suffix)

	// Create the group hook
	hook, _, err := client.Groups.AddGroupHook(gid, &gitlab.AddGroupHookOptions{
		URL:        &url,
		PushEvents: new(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create group hook: %w", err)
	}

	// Clean up the group hook when the test finishes
	t.Cleanup(func() {
		_, err := client.Groups.DeleteGroupHook(gid, hook.ID)
		if err != nil && err.Error() == "404 Not Found" {
			t.Logf("Group hook %d already deleted", hook.ID)
			return
		}
		require.NoError(t, err, "Failed to delete test group hook")
	})

	return hook, nil
}

// CreateTestGroup creates a test group with a random name and path.
// The group is automatically cleaned up when the test finishes.
func CreateTestGroup(t *testing.T, client *gitlab.Client) *gitlab.Group {
	t.Helper()

	suffix := time.Now().UnixNano()
	return CreateTestGroupWithOptions(t, client, &gitlab.CreateGroupOptions{
		Name:       new(fmt.Sprintf("testgroup%d", suffix)),
		Path:       new(fmt.Sprintf("testgroup%d", suffix)),
		Visibility: new(gitlab.PublicVisibility),
	})
}

// CreateTestGroupWithOptions creates a test group with the provided options.
// The group is automatically cleaned up when the test finishes.
func CreateTestGroupWithOptions(t *testing.T, client *gitlab.Client, opts *gitlab.CreateGroupOptions) *gitlab.Group {
	t.Helper()

	group, _, err := client.Groups.CreateGroup(opts, gitlab.WithContext(t.Context()))
	require.NoError(t, err)

	// Add a cleanup function
	t.Cleanup(func() {
		_, err := client.Groups.DeleteGroup(group.ID, nil, gitlab.WithContext(context.Background()))
		require.NoError(t, err, "Failed to delete test group")
	})

	return group
}

// CreateTestSubGroup creates a test subgroup of the given parent group with a
// random name and path. The subgroup is automatically cleaned up when the test
// finishes.
func CreateTestSubGroup(t *testing.T, client *gitlab.Client, parentID int64) *gitlab.Group {
	t.Helper()

	suffix := time.Now().UnixNano()
	return CreateTestGroupWithOptions(t, client, &gitlab.CreateGroupOptions{
		Name:       new(fmt.Sprintf("testsubgroup%d", suffix)),
		Path:       new(fmt.Sprintf("testsubgroup%d", suffix)),
		Visibility: new(gitlab.PublicVisibility),
		ParentID:   new(parentID),
	})
}

// SetTestGroupCustomAttribute sets a custom attribute on the given group.
// Setting custom attributes requires an administrator token. The attribute is
// automatically cleaned up when the test finishes.
func SetTestGroupCustomAttribute(t *testing.T, client *gitlab.Client, gid int64, key, value string) {
	t.Helper()

	_, _, err := client.CustomAttribute.SetCustomGroupAttribute(gid, gitlab.CustomAttribute{
		Key:   key,
		Value: value,
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to set custom attribute on test group")

	t.Cleanup(func() {
		_, _ = client.CustomAttribute.DeleteCustomGroupAttribute(gid, key, gitlab.WithContext(context.Background()))
	})
}

// CreateTestEpic creates a test epic with a random title in the specified
// group. The epic is automatically cleaned up when the test finishes.
func CreateTestEpic(t *testing.T, client *gitlab.Client, gid any) (*gitlab.Epic, error) {
	t.Helper()

	suffix := time.Now().UnixNano()
	return CreateTestEpicWithOptions(t, client, gid, &gitlab.CreateEpicOptions{
		Title:       new(fmt.Sprintf("Test Epic %d", suffix)),
		Description: new(fmt.Sprintf("Test epic created at %d", suffix)),
	})
}

// CreateTestEpicWithOptions creates a test epic with the provided options.
// The epic is automatically cleaned up when the test finishes.
func CreateTestEpicWithOptions(t *testing.T, client *gitlab.Client, gid any, opts *gitlab.CreateEpicOptions) (*gitlab.Epic, error) {
	t.Helper()

	epic, _, err := client.Epics.CreateEpic(gid, opts, gitlab.WithContext(t.Context()))
	if err != nil {
		return nil, fmt.Errorf("failed to create epic: %w", err)
	}

	// Add a cleanup function
	t.Cleanup(func() {
		_, err := client.Epics.DeleteEpic(gid, epic.IID, gitlab.WithContext(context.Background()))
		require.NoError(t, err, "Failed to delete test epic")
	})

	return epic, nil
}

// CreateTestSecurityCategory creates a test security category with a random
// name in the given root group, allowing a project to carry more than one of
// its attributes. The category, and every attribute in it, is automatically
// cleaned up when the test finishes.
func CreateTestSecurityCategory(t *testing.T, client *gitlab.Client, namespaceID int64) *gitlab.SecurityCategory {
	t.Helper()

	suffix := time.Now().UnixNano()
	category, _, err := client.SecurityCategories.CreateSecurityCategory(namespaceID, &gitlab.CreateSecurityCategoryOptions{
		Name:              fmt.Sprintf("Test Category %d", suffix),
		Description:       new(fmt.Sprintf("Test security category created at %d", suffix)),
		MultipleSelection: new(true),
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to create test security category")

	t.Cleanup(func() {
		_, err := client.SecurityCategories.DestroySecurityCategory(category.ID, gitlab.WithContext(context.Background()))
		require.NoError(t, err, "Failed to delete test security category")
	})

	return category
}
