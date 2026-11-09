//go:build integration

package gitlab_test

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v3"
)

func TestSecurityCategoryLifeCycle(t *testing.T) {
	t.Parallel()

	client := SetupIntegrationClient(t)
	SkipIfNotUltimate(t, client)

	// GIVEN a test group, which is a root group as security categories
	// require
	group := CreateTestGroup(t, client)

	// STEP 1: Create a security category
	// WHEN creating a new security category in the group
	category, _, err := client.SecurityCategories.CreateSecurityCategory(group.ID, &gitlab.CreateSecurityCategoryOptions{
		Name:              "Integration Test Category",
		Description:       new("Initial description"),
		MultipleSelection: new(true),
	})
	require.NoError(t, err, "CreateSecurityCategory failed")
	require.NotNil(t, category)

	// clean up in case test fails too early
	t.Cleanup(func() {
		_, err := client.SecurityCategories.DestroySecurityCategory(category.ID, gitlab.WithContext(context.Background()))
		if err != nil {
			t.Logf("failed to delete test security category in cleanup: %v", err)
		}
	})

	// THEN the category should have the provided fields set correctly
	assert.NotZero(t, category.ID, "Field: ID")
	assert.Equal(t, "Integration Test Category", category.Name, "Field: Name")
	assert.Equal(t, "Initial description", deref(t, category.Description), "Field: Description")
	assert.True(t, category.MultipleSelection, "Field: MultipleSelection")
	assert.Equal(t, gitlab.SecurityCategoryEditableStateEditable, category.EditableState, "Field: EditableState")
	assert.Nil(t, category.TemplateType, "Field: TemplateType")

	// STEP 2: Update the security category
	// WHEN updating the category with new values
	updatedCategory, _, err := client.SecurityCategories.UpdateSecurityCategory(category.ID, group.ID, &gitlab.UpdateSecurityCategoryOptions{
		Name:        new("Updated Category Name"),
		Description: new("Updated description"),
	})
	require.NoError(t, err, "UpdateSecurityCategory failed")
	require.NotNil(t, updatedCategory)

	// THEN the category should have the updated fields set correctly
	assert.Equal(t, category.ID, updatedCategory.ID, "Field: ID")
	assert.Equal(t, "Updated Category Name", updatedCategory.Name, "Field: Name")
	assert.Equal(t, "Updated description", deref(t, updatedCategory.Description), "Field: Description")

	// STEP 3: Destroy the security category
	// WHEN destroying the category
	_, err = client.SecurityCategories.DestroySecurityCategory(category.ID)

	// THEN GitLab should accept it
	require.NoError(t, err, "DestroySecurityCategory failed")
}

func TestDestroySecurityCategoryThatDoesNotExist(t *testing.T) {
	t.Parallel()

	// GitLab refuses an ID that resolves to no category before it checks
	// anything a license decides, so this runs on an unlicensed instance too.
	client := SetupIntegrationClient(t)

	// GIVEN the ID of a security category that does not exist
	var id int64 = math.MaxInt32

	// WHEN destroying it
	resp, err := client.SecurityCategories.DestroySecurityCategory(id)

	// THEN GitLab's refusal is returned as an error rather than as a success
	requireResourceNotAvailable(t, resp, err)
}

func TestSecurityCategoryMutationsOnNamespaceThatDoesNotExist(t *testing.T) {
	t.Parallel()

	// GitLab refuses a namespace ID that resolves to no namespace before it
	// checks anything a license decides, so this runs on an unlicensed
	// instance too.
	client := SetupIntegrationClient(t)

	// GIVEN an ID that no namespace and no security category has
	var id int64 = math.MaxInt32

	t.Run("CreateSecurityCategory", func(t *testing.T) {
		t.Parallel()

		// WHEN creating a security category in that namespace
		category, resp, err := client.SecurityCategories.CreateSecurityCategory(id, &gitlab.CreateSecurityCategoryOptions{
			Name: "Integration Test Category",
		})

		// THEN GitLab's refusal is returned with its message, and still
		// matches ErrNotFound
		requireResourceNotAvailable(t, resp, err)
		assert.ErrorIs(t, err, gitlab.ErrNotFound)
		assert.Nil(t, category)
	})

	t.Run("UpdateSecurityCategory", func(t *testing.T) {
		t.Parallel()

		// WHEN updating a security category in that namespace
		category, resp, err := client.SecurityCategories.UpdateSecurityCategory(id, id, &gitlab.UpdateSecurityCategoryOptions{
			Name: new("Renamed"),
		})

		// THEN GitLab's refusal is returned with its message, and still
		// matches ErrNotFound
		requireResourceNotAvailable(t, resp, err)
		assert.ErrorIs(t, err, gitlab.ErrNotFound)
		assert.Nil(t, category)
	})
}
