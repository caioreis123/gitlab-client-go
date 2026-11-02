//go:build integration

package gitlab_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

// Test_CommitsListCommits_ExtendedTrailers_Integration ensures that a commit
// list asked for trailers decodes when its commits carry trailers. GitLab
// sends extended_trailers as a map of each trailer to the list of its
// values, even for a trailer given once, so any commit with a trailer used
// to fail the whole page.
func Test_CommitsListCommits_ExtendedTrailers_Integration(t *testing.T) {
	t.Parallel()

	// GIVEN a test project whose only commit carries one trailer twice and
	// another once
	client := SetupIntegrationClient(t)
	project := CreateTestProject(t, client)

	message := "Add a file with trailers\n\n" +
		"Signed-off-by: Alice Example <alice@example.com>\n" +
		"Signed-off-by: Bob Example <bob@example.com>\n" +
		"Changelog: fixed"
	commit, _, err := client.Commits.CreateCommit(project.ID, &gitlab.CreateCommitOptions{
		Branch:        new("main"),
		CommitMessage: new(message),
		Actions: []*gitlab.CommitActionOptions{
			{
				Action:   new(gitlab.FileCreate),
				FilePath: new("README.md"),
				Content:  new("Commit trailers\n"),
			},
		},
	}, gitlab.WithContext(t.Context()))
	require.NoError(t, err, "Failed to create commit")

	// WHEN listing the commits of the branch with their trailers
	commits, _, err := client.Commits.ListCommits(project.ID, &gitlab.ListCommitsOptions{
		RefName:  new("main"),
		Trailers: new(true),
	}, gitlab.WithContext(t.Context()))

	// THEN the page decodes, and ExtendedTrailers holds every value of each
	// trailer
	require.NoError(t, err, "Failed to list commits")
	require.Len(t, commits, 1)
	assert.Equal(t, commit.ID, commits[0].ID)
	assert.Equal(t, map[string][]string{
		"Signed-off-by": {"Alice Example <alice@example.com>", "Bob Example <bob@example.com>"},
		"Changelog":     {"fixed"},
	}, commits[0].ExtendedTrailers)

	// AND Trailers holds the last value of each
	assert.Equal(t, map[string]string{
		"Signed-off-by": "Bob Example <bob@example.com>",
		"Changelog":     "fixed",
	}, commits[0].Trailers)
}
