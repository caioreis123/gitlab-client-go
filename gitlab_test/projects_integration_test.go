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

// Integration tests for the Projects API.
// These tests require a GitLab instance running on localhost:8095.
// They also require a valid admin token in GITLAB_TOKEN environment variable.

// Test_ProjectPullMirror_Integration tests the ConfigureProjectPullMirror function to validate
// that the mirror configuration attributes come back properly
func Test_ProjectPullMirror_Integration(t *testing.T) {
	// GIVEN a GitLab instance running on localhost:8095
	client := SetupIntegrationClient(t)

	// Requires Premium/Ultimate EE
	SkipIfNotLicensed(t, client)

	// Create a test project for the pull mirror,
	// And a project that will be mirrored
	project := CreateTestProject(t, client)
	projectToMirror := CreateTestProject(t, client)

	// When you create a pull mirror for the project
	mirror, _, err := client.Projects.ConfigureProjectPullMirror(project.ID, &gitlab.ConfigureProjectPullMirrorOptions{
		Enabled:                          new(true),
		URL:                              &projectToMirror.HTTPURLToRepo,
		MirrorTriggerBuilds:              new(true),
		OnlyMirrorProtectedBranches:      new(true),
		MirrorOverwritesDivergedBranches: new(true),
	})
	require.NoError(t, err)

	// Then the attributes are populated
	assert.Equal(t, true, mirror.MirrorTriggerBuilds)
	assert.Equal(t, true, mirror.OnlyMirrorProtectedBranches)
	assert.Equal(t, true, mirror.MirrorOverwritesDivergedBranches)
	assert.Equal(t, projectToMirror.HTTPURLToRepo, mirror.URL)
}

func Test_ProjectListProjectHooks_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	project := CreateTestProject(t, client)
	hook, err := CreateTestProjectHook(t, project.ID, client)
	require.NoError(t, err, "Failed to create test hook")

	hooks, _, err := client.Projects.ListProjectHooks(project.ID, &gitlab.ListProjectHooksOptions{})
	require.NoError(t, err, "Failed to list project hooks")

	assert.NotNil(t, hooks)
	assert.GreaterOrEqual(t, len(hooks), 1)
	assert.Equal(t, hook.ID, hooks[0].ID)
}

func Test_ProjectGetProjectHook_Integration(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	project := CreateTestProject(t, client)
	hook, err := CreateTestProjectHook(t, project.ID, client)
	require.NoError(t, err, "Failed to create test hook")

	retrievedHook, _, err := client.Projects.GetProjectHook(project.ID, hook.ID)
	require.NoError(t, err, "Failed to get project hook")

	assert.Equal(t, hook.ID, retrievedHook.ID)
	assert.Equal(t, hook.URL, retrievedHook.URL)
	assert.True(t, retrievedHook.PushEvents)
}

func Test_ProjectAddProjectHook(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	project := CreateTestProject(t, client)
	suffix := time.Now().UnixNano()
	name := fmt.Sprintf("testhook%d", suffix)
	description := fmt.Sprintf("Test Hook %d", suffix)
	hookURL := fmt.Sprintf("https://example.com/%d", suffix)

	hook, _, err := client.Projects.AddProjectHook(project.ID, &gitlab.AddProjectHookOptions{
		URL:                  &hookURL,
		Name:                 &name,
		Description:          &description,
		VulnerabilityEvents:  new(true),
		BranchFilterStrategy: new("all_branches"),
	})
	require.NoError(t, err, "Failed to add project hook")

	assert.NotZero(t, hook.ID)
	assert.Equal(t, hookURL, hook.URL)
	assert.Equal(t, name, hook.Name)
	assert.Equal(t, description, hook.Description)
	assert.True(t, hook.VulnerabilityEvents)
	assert.Equal(t, "all_branches", hook.BranchFilterStrategy)
}

func Test_ProjectEditProjectHook(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)

	project := CreateTestProject(t, client)
	hook, err := CreateTestProjectHook(t, project.ID, client)
	require.NoError(t, err, "Failed to create test hook")
	suffix := time.Now().UnixNano()
	name := fmt.Sprintf("testhook%d", suffix)
	description := fmt.Sprintf("Test Hook %d", suffix)
	hookURL := fmt.Sprintf("https://example.com/%d", suffix)

	updatedHook, _, err := client.Projects.EditProjectHook(project.ID, hook.ID, &gitlab.EditProjectHookOptions{
		URL:                  &hookURL,
		Name:                 &name,
		Description:          &description,
		VulnerabilityEvents:  new(true),
		BranchFilterStrategy: new("all_branches"),
	})
	require.NoError(t, err, "Failed to edit project hook")

	assert.NotZero(t, updatedHook.ID)
	assert.Equal(t, hookURL, updatedHook.URL)
	assert.Equal(t, name, updatedHook.Name)
	assert.Equal(t, description, updatedHook.Description)
	assert.True(t, updatedHook.VulnerabilityEvents)
	assert.Equal(t, "all_branches", updatedHook.BranchFilterStrategy)
}

func Test_ProjectsMaxArtifactsSize_Integration(t *testing.T) {
	// GIVEN a GitLab client and a test project
	client := SetupIntegrationClient(t)
	project := CreateTestProject(t, client)

	// WHEN editing the project to set MaxArtifactsSize to 150 MB
	updatedProject, _, err := client.Projects.EditProject(project.ID, &gitlab.EditProjectOptions{
		MaxArtifactsSize: new(int64(150)), // 150 MB
	})
	require.NoError(t, err, "Failed to update project MaxArtifactsSize")

	// THEN the setting should be reflected in the update response
	assert.Equal(t, int64(150), updatedProject.MaxArtifactsSize)

	// AND WHEN retrieving the project again
	retrievedProject, _, err := client.Projects.GetProject(project.ID, nil)
	require.NoError(t, err, "Failed to retrieve project after update")

	// THEN MaxArtifactsSize should persist
	assert.Equal(t, int64(150), retrievedProject.MaxArtifactsSize)
}

func TestCreateProjectWithMergeRequestTitleRegex_Integration(t *testing.T) {
	t.Parallel()

	// GIVEN a licensed GitLab instance (an unlicensed instance ignores the
	// merge request title regex)
	client := SetupIntegrationClient(t)
	SkipIfNotLicensed(t, client)

	suffix := time.Now().UnixNano()
	projectName := fmt.Sprintf("test-project-%d", suffix)
	mergeTitle := fmt.Sprintf("^ABC-.*%d", suffix)
	mergeTitleDescription := fmt.Sprintf("Title must start with ABC- %d", suffix)

	// WHEN creating the project
	project, _, err := client.Projects.CreateProject(&gitlab.CreateProjectOptions{
		Name:                              new(projectName),
		MergeRequestTitleRegex:            new(mergeTitle),
		MergeRequestTitleRegexDescription: new(mergeTitleDescription),
	})
	require.NoError(t, err, "Failed to create project")

	// THEN verify values returned from create API
	assert.Equal(t, mergeTitle, project.MergeRequestTitleRegex)
	assert.Equal(t, mergeTitleDescription, project.MergeRequestTitleRegexDescription)

	// AND verify by retrieving the project again
	retrievedProject, _, err := client.Projects.GetProject(project.ID, nil)
	require.NoError(t, err, "Failed to retrieve project")

	assert.Equal(t, mergeTitle, retrievedProject.MergeRequestTitleRegex)
	assert.Equal(t, mergeTitleDescription, retrievedProject.MergeRequestTitleRegexDescription)
}

func TestEditMergeRequestTitleRegex_Integration(t *testing.T) {
	t.Parallel()

	// GIVEN a licensed GitLab instance and a test project (an unlicensed
	// instance ignores the merge request title regex)
	client := SetupIntegrationClient(t)
	SkipIfNotLicensed(t, client)
	project := CreateTestProject(t, client)

	suffix := time.Now().UnixNano()
	mergeTitle := fmt.Sprintf("^ABC-.*%d", suffix)
	mergeTitleDescription := fmt.Sprintf("Title must start with ABC- %d", suffix)

	// WHEN editing the project
	editProj, _, err := client.Projects.EditProject(project.ID, &gitlab.EditProjectOptions{
		MergeRequestTitleRegex:            new(mergeTitle),
		MergeRequestTitleRegexDescription: new(mergeTitleDescription),
	})
	require.NoError(t, err, "Failed to edit MergeRequestTitleRegex")

	// THEN verify values returned from edit API
	assert.Equal(t, mergeTitle, editProj.MergeRequestTitleRegex)
	assert.Equal(t, mergeTitleDescription, editProj.MergeRequestTitleRegexDescription)

	// AND verify by retrieving the project again
	retrievedProject, _, err := client.Projects.GetProject(project.ID, nil)
	require.NoError(t, err, "Failed to retrieve project after edit")

	assert.Equal(t, mergeTitle, retrievedProject.MergeRequestTitleRegex)
	assert.Equal(t, mergeTitleDescription, retrievedProject.MergeRequestTitleRegexDescription)
}

func TestEditMRDefaultTitleTemplate_Integration(t *testing.T) {
	t.Parallel()

	// GIVEN a GitLab client and a test project
	client := SetupIntegrationClient(t)
	project := CreateTestProject(t, client)

	titleTemplate := fmt.Sprintf("Default MR title %d", time.Now().UnixNano())

	// WHEN editing the project to set the MR default title template
	editProj, _, err := client.Projects.EditProject(project.ID, &gitlab.EditProjectOptions{
		MRDefaultTitleTemplate: new(titleTemplate),
	})
	require.NoError(t, err, "Failed to edit MRDefaultTitleTemplate")

	// THEN verify the value returned from the edit API
	assert.Equal(t, titleTemplate, editProj.MRDefaultTitleTemplate)

	// AND verify by retrieving the project again
	retrievedProject, _, err := client.Projects.GetProject(project.ID, nil)
	require.NoError(t, err, "Failed to retrieve project after edit")

	assert.Equal(t, titleTemplate, retrievedProject.MRDefaultTitleTemplate)
}

// Test_ProjectsListProjects_CustomAttributesFiltering_Integration verifies that
// ListProjectsOptions.CustomAttributes is filtered server-side, and that
// multiple keys are combined with AND. Filtering by custom attributes requires
// an administrator token.
func Test_ProjectsListProjects_CustomAttributesFiltering_Integration(t *testing.T) {
	t.Parallel()

	// GIVEN a GitLab client and two test projects, only one of which carries
	// the attributes under test. The location value is unique per run so
	// projects left behind by an earlier run can't match the filter.
	client := SetupIntegrationClient(t)

	matching := CreateTestProject(t, client)
	other := CreateTestProject(t, client)

	location := fmt.Sprintf("antarctica-%d", time.Now().UnixNano())
	SetTestProjectCustomAttribute(t, client, matching.ID, "location", location)
	SetTestProjectCustomAttribute(t, client, matching.ID, "role", "developer")
	SetTestProjectCustomAttribute(t, client, other.ID, "location", "arctic")

	// WHEN listing projects filtered by both custom attributes
	projects, _, err := client.Projects.ListProjects(&gitlab.ListProjectsOptions{
		WithCustomAttributes: new(true),
		CustomAttributes: gitlab.CustomAttributesFilter{
			"location": location,
			"role":     "developer",
		},
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to list projects")

	// THEN only the project carrying both attributes is returned, with its
	// custom attributes included in the response
	require.Len(t, projects, 1)
	assert.Equal(t, matching.ID, projects[0].ID)
	assert.ElementsMatch(t, []*gitlab.CustomAttribute{
		{Key: "location", Value: location},
		{Key: "role", Value: "developer"},
	}, projects[0].CustomAttributes)

	// AND WHEN one of the two attribute values doesn't match
	projects, _, err = client.Projects.ListProjects(&gitlab.ListProjectsOptions{
		CustomAttributes: gitlab.CustomAttributesFilter{
			"location": location,
			"role":     "maintainer",
		},
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to list projects")

	// THEN no projects are returned, i.e. the keys are combined with AND
	assert.Empty(t, projects)
}
